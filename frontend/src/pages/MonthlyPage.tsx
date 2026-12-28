import {
  useRef,
  useState,
  type Dispatch,
  type SetStateAction,
} from "react"
import {
  ArrowDownToLine,
  ArrowUpFromLine,
  ArrowUpRight,
  ChevronLeft,
  ChevronRight,
  Download,
  Globe2,
  Inbox,
  Search,
} from "lucide-react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Card } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { CapCard } from "@/components/CapCard"
import { EmptyState } from "@/components/EmptyState"
import { MonthChart } from "@/components/charts"
import { PageError } from "@/components/PageError"
import { ResizableTableProvider } from "@/components/ResizableTable"
import {
  APP_COLUMNS,
  AppColumnsHeader,
  AppRow,
  RemoteMiniRow,
} from "@/components/rows"
import { Skeleton, StatsSkeleton } from "@/components/Skeleton"
import { StatCard } from "@/components/StatCard"
import { useBackendData } from "@/hooks/useBackendData"
import {
  backend,
  type MonthlyData,
  type SortOrderView,
  type TickView,
} from "@/lib/api"
import {
  addMonths,
  formatBytes,
  monthOfToday,
  plural,
} from "@/lib/format"
import type { MonthlyUiState } from "@/lib/nav"
import { remoteEmptyBody } from "@/lib/status"
import { errorMessage } from "@/lib/utils"

export function MonthlyPage({
  tick,
  state,
  setState,
  orders,
  onOpenRemotes,
  onOpenSettings,
}: {
  tick: TickView
  state: MonthlyUiState
  setState: Dispatch<SetStateAction<MonthlyUiState>>
  orders: SortOrderView[]
  onOpenRemotes: (period: "today" | "month") => void
  onOpenSettings: () => void
}) {
  const [exporting, setExporting] = useState(false)
  const exportLock = useRef(false)
  const { data, error, reload } = useBackendData<MonthlyData>(
    () => backend.GetMonthly(state.month, state.query, state.order),
    [tick, state.month, state.query, state.order],
  )

  const orderLabel = orders.find((item) => item.value === state.order)?.label ??
    "Most data first"
  const sortedLabel = orderLabel.charAt(0).toLowerCase() + orderLabel.slice(1)

  async function exportCsv() {
    if (!data || exportLock.current) return
    exportLock.current = true
    setExporting(true)
    try {
      const result = await backend.ExportMonthlyCSV(data.month, state.order)
      if (result.canceled) return
      if (result.ok) {
        toast.success("Export complete", { description: result.message })
      } else {
        toast.error("Export failed", {
          description: result.message || "Could not save the CSV file.",
        })
      }
    } catch (err) {
      toast.error("Export failed", { description: errorMessage(err) })
    } finally {
      exportLock.current = false
      setExporting(false)
    }
  }

  const fallbackLabel =
    state.month === monthOfToday() ? "This month" : state.month
  const label = data?.label ?? fallbackLabel
  const hasApps = Boolean(data && data.appCount > 0)

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h2 className="text-[22px] font-[450] leading-none tracking-[-0.04em] text-foreground">
            {label}
          </h2>
          <p className="mt-2 text-[12px] leading-none text-muted-foreground">
            Monthly filter · daily chart and per-app totals
          </p>
        </div>
        <div className="flex items-center gap-1.5">
          <Button
            variant="outline"
            size="sm"
            onClick={() =>
              setState((prev) => ({
                ...prev,
                month: addMonths(prev.month, -1),
              }))
            }
          >
            <ChevronLeft className="size-3.5" />
            Previous
          </Button>
          <Button
            variant="outline"
            size="sm"
            onClick={() =>
              setState((prev) => ({ ...prev, month: monthOfToday() }))
            }
          >
            This month
          </Button>
          <Button
            variant="outline"
            size="sm"
            disabled={!data?.canGoNext}
            onClick={() =>
              setState((prev) => ({
                ...prev,
                month: addMonths(prev.month, 1),
              }))
            }
          >
            Next
            <ChevronRight className="size-3.5" />
          </Button>
        </div>
      </div>

      {error && !data ? (
        <PageError message={error} onRetry={reload} />
      ) : !data ? (
        <>
          <StatsSkeleton />
          <div className="grid grid-cols-1 gap-4 xl:grid-cols-3">
            <Skeleton className="h-[320px] xl:col-span-2" />
            <Skeleton className="h-[320px]" />
          </div>
          <Skeleton className="h-[280px]" />
          <Skeleton className="h-[420px]" />
        </>
      ) : (
        <>
          <div className="grid grid-cols-2 gap-4 xl:grid-cols-4">
            <StatCard
              label="Combined usage"
              value={formatBytes(data.summary.total)}
              caption={`${data.appCount} ${plural(data.appCount, "app", "apps")}`}
            />
            <StatCard
              label="Downloaded"
              value={formatBytes(data.summary.rxBytes)}
              caption="Received"
              icon={ArrowDownToLine}
            />
            <StatCard
              label="Uploaded"
              value={formatBytes(data.summary.txBytes)}
              caption="Sent"
              icon={ArrowUpFromLine}
            />
            <StatCard
              label="Daily average"
              value={formatBytes(data.average)}
              caption={`over ${data.elapsedDays} ${plural(data.elapsedDays, "day", "days")}`}
            />
          </div>

          <div className="grid grid-cols-1 gap-4 xl:grid-cols-3">
            <Card className="p-4 xl:col-span-2">
              <div className="flex items-start justify-between gap-4">
                <div className="min-w-0">
                  <div className="eyebrow text-muted-foreground">
                    Daily traffic
                  </div>
                  <div className="mt-1.5 truncate text-[15px] font-medium tracking-[-0.015em] text-foreground">
                    {data.label} ·{" "}
                    {data.peakDayBytes > 0
                      ? `peak day ${formatBytes(data.peakDayBytes)}`
                      : "no traffic recorded yet"}
                  </div>
                </div>
                <div className="flex shrink-0 items-center gap-4 pt-0.5 font-mono text-[10px] uppercase leading-none tracking-[0.06em] text-muted-foreground">
                  <span className="flex items-center gap-1.5">
                    <span className="size-1.5 rounded-full bg-foreground" />
                    Download
                  </span>
                  <span className="flex items-center gap-1.5">
                    <span className="size-1.5 rounded-full bg-terminal" />
                    Upload
                  </span>
                </div>
              </div>
              <div className="mt-4">
                <MonthChart daily={data.daily} />
              </div>
            </Card>
            <CapCard cap={data.cap} onOpenSettings={onOpenSettings} />
          </div>

          <Card className="overflow-hidden">
            <div className="flex items-start justify-between gap-3 p-4 pb-3">
              <div>
                <div className="eyebrow text-muted-foreground">
                  Top remote IPs
                </div>
                <div className="mt-1.5 text-[15px] font-medium tracking-[-0.015em] text-foreground">
                  Remote destinations for the selected month
                </div>
              </div>
              <Button
                variant="ghost"
                size="sm"
                className="-mr-2 h-7 shrink-0"
                onClick={() => onOpenRemotes("month")}
              >
                All remote IPs
                <ArrowUpRight className="size-3.5" />
              </Button>
            </div>
            <div className="border-t border-border">
              {data.topRemotes.length > 0 ? (
                data.topRemotes.map((remote, index) => (
                  <RemoteMiniRow
                    key={remote.ip}
                    remote={remote}
                    rank={index + 1}
                  />
                ))
              ) : (
                <EmptyState
                  icon={Globe2}
                  title="No remote IP data for this month"
                  body={remoteEmptyBody(tick.status, "monthly")}
                />
              )}
            </div>
          </Card>

          <Card className="overflow-hidden">
            <div className="flex flex-wrap items-start justify-between gap-3 p-4">
              <div className="min-w-0">
                <div className="text-[15px] font-medium leading-tight tracking-[-0.015em] text-foreground">
                  Applications
                </div>
                <div className="mt-1.5 text-[12px] leading-none text-muted-foreground">
                  {data.appCount === 0
                    ? "No applications recorded"
                    : data.apps.length === 0
                      ? `No matches among ${data.appCount} ${plural(data.appCount, "application", "applications")}`
                      : `${data.filteredCount} ${plural(data.filteredCount, "application", "applications")} · sorted ${sortedLabel}`}
                </div>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                <div className="relative w-[204px]">
                  <Search className="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-smoke" />
                  <Input
                    value={state.query}
                    onChange={(event) =>
                      setState((prev) => ({ ...prev, query: event.target.value }))
                    }
                    placeholder="Search apps or paths…"
                    aria-label="Search applications"
                    className="pl-8"
                  />
                </div>
                <Select
                  value={String(state.order)}
                  onValueChange={(value) =>
                    setState((prev) => ({ ...prev, order: Number(value) }))
                  }
                >
                  <SelectTrigger
                    className="w-[172px]"
                    aria-label="Sort applications"
                  >
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {orders.map((item) => (
                      <SelectItem key={item.value} value={String(item.value)}>
                        {item.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <Button
                  variant="outline"
                  onClick={exportCsv}
                  disabled={exporting || !hasApps}
                >
                  <Download className="size-3.5" />
                  {exporting ? "Saving…" : "Export CSV"}
                </Button>
              </div>
            </div>

            {data.apps.length === 0 ? (
              <div className="border-t border-border">
                {data.appCount === 0 ? (
                  <EmptyState
                    icon={Inbox}
                    title="No traffic recorded this month"
                    body="Choose another month with Previous/Next or This month. Data appears once monnet records traffic while running."
                  />
                ) : (
                  <EmptyState
                    icon={Search}
                    title="No applications match your search"
                    body={`Try a different name or clear the search field to see all applications for ${data.label}.`}
                  />
                )}
              </div>
            ) : (
              <ResizableTableProvider tableKey="app-usage" columns={APP_COLUMNS}>
                <div className="border-t border-border">
                  <AppColumnsHeader />
                </div>
                {data.apps.map((app, index) => (
                  <AppRow key={app.appKey} app={app} rank={index + 1} />
                ))}
              </ResizableTableProvider>
            )}
          </Card>
        </>
      )}
    </div>
  )
}
