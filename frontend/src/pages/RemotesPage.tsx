import {
  useRef,
  useState,
  type Dispatch,
  type SetStateAction,
} from "react"
import { Download, Globe2, Search } from "lucide-react"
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
import { Segmented } from "@/components/Segmented"
import { REMOTE_COLUMNS, RemoteColumnsHeader, RemoteRow } from "@/components/rows"
import { Skeleton, StatsSkeleton } from "@/components/Skeleton"
import { StatCard } from "@/components/StatCard"
import { useBackendData } from "@/hooks/useBackendData"
import { backend, type RemotesData, type TickView } from "@/lib/api"
import { domainSummary, formatBytes, formatPercent, plural } from "@/lib/format"
import type { RemotesUiState } from "@/lib/nav"
import { remoteEmptyBody } from "@/lib/status"
import { errorMessage } from "@/lib/utils"

export function RemotesPage({
  tick,
  state,
  setState,
}: {
  tick: TickView
  state: RemotesUiState
  setState: Dispatch<SetStateAction<RemotesUiState>>
}) {
  const [exporting, setExporting] = useState(false)
  const exportLock = useRef(false)
  const { data, error, reload } = useBackendData<RemotesData>(
    () => backend.GetRemotes(state.period, state.query, state.mostFirst),
    [tick, state.period, state.query, state.mostFirst],
  )

  async function exportCsv() {
    if (exportLock.current) return
    exportLock.current = true
    setExporting(true)
    try {
      const result = await backend.ExportRemotesCSV(
        state.period,
        state.mostFirst,
      )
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

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <Segmented
          ariaLabel="Remote IP period"
          value={state.period}
          onChange={(period) => setState((prev) => ({ ...prev, period }))}
          options={[
            { value: "today", label: "Today" },
            { value: "month", label: "This month" },
          ]}
        />
        <span className="font-mono text-[10px] uppercase leading-none tracking-[0.08em] text-muted-foreground">
          {data?.label ?? (state.period === "today" ? "Today" : "This month")}
        </span>
      </div>

      {error && !data ? (
        <PageError message={error} onRetry={reload} />
      ) : !data ? (
        <>
          <StatsSkeleton count={3} />
          <Skeleton className="h-[480px]" />
        </>
      ) : (
        <>
          <div className="grid grid-cols-1 gap-4 md:grid-cols-3">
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
            <StatCard
              label="Remote IPs contacted"
              value={String(data.uniqueCount)}
              caption="Unique remote addresses"
            />
            <StatCard
              label="Attributed traffic"
              value={formatBytes(data.attributed)}
              caption={`${formatPercent(data.attributedShare)} of period's total traffic`}
            />
          </div>

          <Card className="overflow-hidden">
            <div className="flex flex-wrap items-start justify-between gap-3 p-4">
              <div className="min-w-0">
                <div className="text-[15px] font-medium leading-tight tracking-[-0.015em] text-foreground">
                  Remote IP leaderboard
                </div>
                <div className="mt-1.5 text-[12px] leading-none text-muted-foreground">
                  {data.filteredCount} {plural(data.filteredCount, "remote IP", "remote IPs")} ·{" "}
                  {state.mostFirst ? "most data first" : "least data first"}
                </div>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                <div className="relative w-[220px]">
                  <Search className="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-smoke" />
                  <Input
                    value={state.query}
                    onChange={(event) =>
                      setState((prev) => ({ ...prev, query: event.target.value }))
                    }
                    placeholder="Search IP, domain, app…"
                    aria-label="Search remote IPs"
                    className="pl-8"
                  />
                </div>
                <Select
                  value={state.mostFirst ? "most" : "least"}
                  onValueChange={(value) =>
                    setState((prev) => ({
                      ...prev,
                      mostFirst: value === "most",
                    }))
                  }
                >
                  <SelectTrigger className="w-[160px]" aria-label="Sort remote IPs">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="most">Most data first</SelectItem>
                    <SelectItem value="least">Least data first</SelectItem>
                  </SelectContent>
                </Select>
                <Button
                  variant="outline"
                  onClick={exportCsv}
                  disabled={exporting || data.uniqueCount === 0}
                >
                  <Download className="size-3.5" />
                  {exporting ? "Saving…" : "Export CSV"}
                </Button>
              </div>
            </div>

            {data.remotes.length === 0 ? (
              <div className="border-t border-border">
                {data.uniqueCount === 0 ? (
                  <EmptyState
                    icon={state.query ? Search : Globe2}
                    title={
                      state.query
                        ? "No remote IPs match your search"
                        : "No remote IPs attributed yet"
                    }
                    body={
                      state.query
                        ? "Try a different IP address, application name, port or protocol, or clear the search field."
                        : remoteEmptyBody(data.status, "remotes")
                    }
                  />
                ) : (
                  <EmptyState
                    icon={Search}
                    title="No remote IPs match your search"
                    body="Try a different IP address, application name, port or protocol, or clear the search field."
                  />
                )}
              </div>
            ) : (
              <ResizableTableProvider tableKey="remote-ips" columns={REMOTE_COLUMNS}>
                <div className="border-t border-border">
                  <RemoteColumnsHeader />
                </div>
                {data.remotes.map((remote, index) => (
                  <RemoteRow key={remote.ip} remote={remote} rank={index + 1} />
                ))}
              </ResizableTableProvider>
            )}
          </Card>
        </>
      )}
    </div>
  )
}
