import {
  ArrowDownToLine,
  ArrowUpFromLine,
  ArrowUpRight,
  Globe2,
  Inbox,
  TriangleAlert,
} from "lucide-react"

import { Button } from "@/components/ui/button"
import { CapCard } from "@/components/CapCard"
import { EmptyState } from "@/components/EmptyState"
import { LiveChart } from "@/components/charts"
import { PageError } from "@/components/PageError"
import { AppMiniRow, RemoteMiniRow } from "@/components/rows"
import { Skeleton, StatsSkeleton } from "@/components/Skeleton"
import { StatCard } from "@/components/StatCard"
import { useBackendData } from "@/hooks/useBackendData"
import { backend, type TickView, type OverviewData } from "@/lib/api"
import { formatBytes, formatRate, plural } from "@/lib/format"
import type { PageID } from "@/lib/nav"
import { remoteEmptyBody } from "@/lib/status"

export function OverviewPage({
  tick,
  onNavigate,
}: {
  tick: TickView
  onNavigate: (page: PageID) => void
}) {
  const { data, error, reload } = useBackendData<OverviewData>(
    () => backend.GetOverview(),
    [tick],
  )

  if (error && !data) {
    return <PageError message={error} onRetry={reload} />
  }
  if (!data) {
    return (
      <div className="space-y-4">
        <StatsSkeleton />
        <div className="grid grid-cols-1 gap-4 xl:grid-cols-3">
          <Skeleton className="h-[300px] xl:col-span-2" />
          <Skeleton className="h-[300px]" />
        </div>
        <div className="grid grid-cols-1 gap-4 xl:grid-cols-2">
          <Skeleton className="h-[320px]" />
          <Skeleton className="h-[320px]" />
        </div>
      </div>
    )
  }

  const live = tick.live
  const status = tick.status
  const showLimited = status.limited || Boolean(status.error)

  return (
    <div className="space-y-4">
      {showLimited ? (
        <div className="flex items-start gap-3 rounded-md border border-border bg-card px-4 py-3">
          <TriangleAlert
            className="mt-0.5 size-4 shrink-0 text-foreground"
            strokeWidth={1.75}
          />
          <div className="min-w-0 flex-1">
            <div className="eyebrow text-[10px] text-foreground">
              Limited collector mode
            </div>
            <div className="mt-1 text-[13px] font-medium leading-tight text-foreground">
              Per-app attribution may be incomplete
            </div>
            <p className="mt-1 text-[12px] leading-relaxed text-muted-foreground">
              {status.detail ||
                "monnet is using system-wide interface counters instead of per-process attribution."}
            </p>
          </div>
          <Button
            variant="outline"
            size="sm"
            className="shrink-0"
            onClick={() => onNavigate("settings")}
          >
            Diagnostics
          </Button>
        </div>
      ) : null}

      <div className="grid grid-cols-2 gap-4 xl:grid-cols-4">
        <StatCard
          label="Downloaded today"
          value={formatBytes(data.summary.rxBytes)}
          caption="Received bytes"
          icon={ArrowDownToLine}
        />
        <StatCard
          label="Uploaded today"
          value={formatBytes(data.summary.txBytes)}
          caption="Sent bytes"
          icon={ArrowUpFromLine}
        />
        <StatCard
          label="Combined usage today"
          value={formatBytes(data.summary.total)}
          caption={`${data.appCount} ${plural(data.appCount, "app", "apps")} today`}
        />
        <StatCard
          label="Live throughput"
          value={
            <div className="flex flex-col gap-1.5 leading-none">
              <span className="mono text-[15px] font-medium tracking-[-0.02em]">
                ↓ {formatRate(live.rxPerSec)}
              </span>
              <span className="mono text-[15px] font-[450] tracking-[-0.02em] text-muted-foreground">
                ↑ {formatRate(live.txPerSec)}
              </span>
            </div>
          }
          caption={live.paused ? "Monitoring paused" : "Updated every second"}
          valueClassName="text-[15px]"
        />
      </div>

      <div className="grid grid-cols-1 gap-4 xl:grid-cols-3">
        <div className="rounded-md border border-border bg-card p-4 xl:col-span-2">
          <div className="flex items-start justify-between gap-4">
            <div className="min-w-0">
              <div className="eyebrow text-muted-foreground">
                Live throughput
              </div>
              <div className="mt-1.5 truncate text-[15px] font-medium tracking-[-0.015em] text-foreground">
                {live.peak > 0
                  ? `Last 90 seconds · peak ${formatRate(live.peak)}`
                  : live.paused
                    ? "Monitoring is paused — resume to add new samples"
                    : "Waiting for traffic — the chart fills as data arrives"}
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
            <LiveChart
              history={live.history}
              peak={live.peak}
              paused={live.paused}
            />
          </div>
        </div>
        <CapCard cap={data.cap} onOpenSettings={() => onNavigate("settings")} />
      </div>

      <div className="grid grid-cols-1 gap-4 xl:grid-cols-2">
        <section className="overflow-hidden rounded-md border border-border bg-card">
          <div className="flex items-start justify-between gap-3 p-4 pb-3">
            <div>
              <div className="eyebrow text-muted-foreground">
                Top applications today
              </div>
              <div className="mt-1.5 text-[15px] font-medium tracking-[-0.015em] text-foreground">
                Most data used first
              </div>
            </div>
            <Button
              variant="ghost"
              size="sm"
              className="-mr-2 h-7 shrink-0"
              onClick={() => onNavigate("daily")}
            >
              Daily report
              <ArrowUpRight className="size-3.5" />
            </Button>
          </div>
          <div className="border-t border-border">
            {data.topApps.length > 0 ? (
              data.topApps.map((app, index) => (
                <AppMiniRow key={app.appKey} app={app} rank={index + 1} />
              ))
            ) : (
              <EmptyState
                icon={Inbox}
                title="No traffic recorded yet today"
                body="Browse, stream or download something and monnet will rank the applications that used the most data."
              />
            )}
          </div>
        </section>

        <section className="overflow-hidden rounded-md border border-border bg-card">
          <div className="flex items-start justify-between gap-3 p-4 pb-3">
            <div>
              <div className="eyebrow text-muted-foreground">
                Top remote IPs today
              </div>
              <div className="mt-1.5 text-[15px] font-medium tracking-[-0.015em] text-foreground">
                Where today's traffic went
              </div>
            </div>
            <Button
              variant="ghost"
              size="sm"
              className="-mr-2 h-7 shrink-0"
              onClick={() => onNavigate("remotes")}
            >
              Remote IPs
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
                title="No remote IPs attributed yet today"
                body={remoteEmptyBody(status, "overview")}
              />
            )}
          </div>
        </section>
      </div>
    </div>
  )
}
