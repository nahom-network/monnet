import {
  useRef,
  useState,
  type Dispatch,
  type SetStateAction,
} from "react"
import {
  ArrowDownToLine,
  ArrowUpFromLine,
  ChevronLeft,
  ChevronRight,
  Download,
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
import { EmptyState } from "@/components/EmptyState"
import { PageError } from "@/components/PageError"
import { ResizableTableProvider } from "@/components/ResizableTable"
import { APP_COLUMNS, AppColumnsHeader, AppRow } from "@/components/rows"
import { StatsSkeleton } from "@/components/Skeleton"
import { StatCard } from "@/components/StatCard"
import { useBackendData } from "@/hooks/useBackendData"
import {
  backend,
  type DailyData,
  type SortOrderView,
  type TickView,
} from "@/lib/api"
import {
  addDays,
  dayLabel,
  domainSummary,
  formatBytes,
  plural,
  todayStr,
} from "@/lib/format"
import type { DailyUiState } from "@/lib/nav"
import { errorMessage } from "@/lib/utils"

export function DailyPage({
  tick,
  state,
  setState,
  orders,
}: {
  tick: TickView
  state: DailyUiState
  setState: Dispatch<SetStateAction<DailyUiState>>
  orders: SortOrderView[]
}) {
  const [exporting, setExporting] = useState(false)
  const exportLock = useRef(false)
  const { data, error, reload } = useBackendData<DailyData>(
    () => backend.GetDaily(state.day, state.query, state.order),
    [tick, state.day, state.query, state.order],
  )

  const orderLabel = orders.find((item) => item.value === state.order)?.label ??
    "Most data first"
  const sortedLabel = orderLabel.charAt(0).toLowerCase() + orderLabel.slice(1)

  async function exportCsv() {
    if (!data || exportLock.current) return
    exportLock.current = true
    setExporting(true)
    try {
      const result = await backend.ExportDailyCSV(data.day, state.order)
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

  const label = data?.label ?? dayLabel(state.day)
  const stats = data?.summary
  const hasApps = Boolean(data && data.appCount > 0)

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h2 className="text-[22px] font-[450] leading-none tracking-[-0.04em] text-foreground">
            {label}
          </h2>
          <p className="mt-2 text-[12px] leading-none text-muted-foreground">
            Apps ranked most-used to least-used
          </p>
        </div>
        <div className="flex items-center gap-1.5">
          <Button
            variant="outline"
            size="sm"
            onClick={() =>
              setState((prev) => ({ ...prev, day: addDays(prev.day, -1) }))
            }
          >
            <ChevronLeft className="size-3.5" />
            Previous
          </Button>
          <Button
            variant="outline"
            size="sm"
            onClick={() => setState((prev) => ({ ...prev, day: todayStr() }))}
          >
            Today
          </Button>
          <Button
            variant="outline"
            size="sm"
            disabled={!data?.canGoNext}
            onClick={() =>
              setState((prev) => ({ ...prev, day: addDays(prev.day, 1) }))
            }
          >
            Next
            <ChevronRight className="size-3.5" />
          </Button>
        </div>
      </div>

      {error && !data ? (
        <PageError message={error} onRetry={reload} />
      ) : !data || !stats ? (
        <>
          <StatsSkeleton />
          <div className="h-[480px] animate-pulse rounded-md bg-muted" />
        </>
      ) : (
        <>
          <div className="grid grid-cols-2 gap-4 xl:grid-cols-4">
            <StatCard
              label="Downloaded"
              value={formatBytes(stats.rxBytes)}
              caption="Received"
              icon={ArrowDownToLine}
            />
            <StatCard
              label="Uploaded"
              value={formatBytes(stats.txBytes)}
              caption="Sent"
              icon={ArrowUpFromLine}
            />
            <StatCard
              label="Combined total"
              value={formatBytes(stats.total)}
              caption={`${data.appCount} ${plural(data.appCount, "app", "apps")}`}
            />
            <StatCard
              label="Top remote IP"
              value={data.topIp || "—"}
              mono
              caption={
                data.topIp ? (
                  <div className="space-y-0.5">
                    <div
                      className="truncate"
                      title={
                        data.topIpDomains?.length
                          ? data.topIpDomains.join(" · ")
                          : undefined
                      }
                    >
                      Domain{" "}
                      {data.topIpDomains?.length ? (
                        <span className="mono text-foreground">
                          {domainSummary(data.topIpDomains)}
                        </span>
                      ) : (
                        <span className="mono text-smoke">—</span>
                      )}
                    </div>
                    <div className="truncate">
                      {data.topIpApp || "Unknown app"} ·{" "}
                      {formatBytes(data.topIpBytes)}
                    </div>
                  </div>
                ) : (
                  "No endpoint attribution"
                )
              }
            />
          </div>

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
                    title="No traffic recorded on this day"
                    body="Pick another day with Previous/Next or Today. monnet only records traffic while it is running on this computer."
                  />
                ) : (
                  <EmptyState
                    icon={Search}
                    title="No applications match your search"
                    body={`Try a different name or clear the search field to see all applications for ${data.day}.`}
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
