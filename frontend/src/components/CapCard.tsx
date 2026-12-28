import { cn } from "@/lib/utils"
import type { CapView } from "@/lib/api"
import { formatBytes } from "@/lib/format"
import { Button } from "@/components/ui/button"

function stateLabel(state: string): string {
  switch (state) {
    case "exceeded":
      return "Cap reached"
    case "warning":
      return "Near cap"
    case "ok":
      return "On track"
    default:
      return "Not set"
  }
}

export function CapCard({
  cap,
  onOpenSettings,
}: {
  cap: CapView
  onOpenSettings?: () => void
}) {
  const enabled = cap.capBytes > 0
  const inverted = cap.state === "warning" || cap.state === "exceeded"
  const percent = Math.max(0, cap.percent)
  return (
    <div className="flex h-full min-h-[240px] flex-col rounded-md border border-border bg-card p-4">
      <div className="flex items-start justify-between gap-3">
        <span className="eyebrow text-muted-foreground">Monthly data cap</span>
        <span
          className={cn(
            "inline-flex h-6 shrink-0 items-center whitespace-nowrap rounded-full px-2.5 text-[11px] font-medium leading-none",
            inverted
              ? "bg-primary text-primary-foreground"
              : "border border-border bg-card text-muted-foreground",
          )}
        >
          {stateLabel(cap.state)}
        </span>
      </div>

      {!enabled ? (
        <div className="flex flex-1 flex-col justify-between">
          <div className="mt-5">
            <div className="text-[28px] font-[450] leading-none tracking-[-0.04em] text-foreground">
              No cap set
            </div>
            <p className="mt-3 max-w-[28ch] text-[12px] leading-relaxed text-muted-foreground">
              Set a monthly data cap to get desktop alerts at 80% and 100% of
              usage. Decimal GB matches ISP and Windows figures.
            </p>
          </div>
          {onOpenSettings ? (
            <div className="mt-4">
              <Button variant="outline" size="sm" onClick={onOpenSettings}>
                Set a cap in Settings
              </Button>
            </div>
          ) : null}
        </div>
      ) : (
        <div className="flex flex-1 flex-col justify-between">
          <div>
            <div className="mt-5 flex items-end justify-between gap-3">
              <div className="min-w-0">
                <div className="truncate text-[30px] font-[450] leading-none tracking-[-0.04em] text-foreground">
                  {formatBytes(cap.used)}
                </div>
                <div className="mt-1.5 text-[11px] text-muted-foreground">
                  {cap.label} usage
                </div>
              </div>
              <div className="shrink-0 text-right">
                <div className="mono text-[13px] leading-none text-foreground">
                  {Math.min(999, Math.floor(percent))}%
                </div>
                <div className="mt-1.5 mono text-[10px] leading-none text-muted-foreground">
                  of {formatBytes(cap.capBytes)}
                </div>
              </div>
            </div>
            <div className="relative mt-5">
              <div className="h-1.5 overflow-hidden rounded-full bg-border">
                <div
                  className="h-full rounded-full bg-primary transition-[width] duration-500 ease-out"
                  style={{ width: `${Math.min(100, percent)}%` }}
                />
              </div>
              <div
                className="absolute -top-1 h-3.5 w-px bg-border"
                style={{ left: "80%" }}
                aria-hidden="true"
              />
            </div>
            <div className="mt-4 grid grid-cols-2 gap-2">
              <div className="flex items-center justify-between gap-2 rounded-sm border border-border bg-well px-2 py-1.5">
                <span className="eyebrow text-[9px] text-muted-foreground">
                  80% alert
                </span>
                <span className="mono text-[10px] leading-none text-foreground">
                  {formatBytes(cap.capBytes * 0.8)}
                </span>
              </div>
              <div className="flex items-center justify-between gap-2 rounded-sm border border-border bg-well px-2 py-1.5">
                <span className="eyebrow text-[9px] text-muted-foreground">
                  100% cap
                </span>
                <span className="mono text-[10px] leading-none text-foreground">
                  {formatBytes(cap.capBytes)}
                </span>
              </div>
            </div>
          </div>
          <div className="mt-4 flex items-center justify-between gap-3 border-t border-border pt-3 text-[11px] text-muted-foreground">
            <span className="truncate">
              {cap.state === "exceeded"
                ? `${formatBytes(Math.max(0, cap.used - cap.capBytes))} over cap`
                : `${formatBytes(cap.remaining)} remaining`}
            </span>
            <span className="shrink-0 font-mono text-[10px] uppercase tracking-[0.06em]">
              {cap.label}
            </span>
          </div>
        </div>
      )}
    </div>
  )
}
