import { cn } from "@/lib/utils"
import type { StatusView } from "@/lib/api"

export function BrandMark({ className }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 256 256"
      className={cn("shrink-0", className)}
      aria-hidden="true"
    >
      <rect width="256" height="256" rx="56" fill="var(--foreground)" />
      <path
        d="M36 146 H80 L100 94 L128 184 L151 120 L168 146 H220"
        fill="none"
        stroke="var(--background)"
        strokeWidth="15"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
      <circle cx="220" cy="146" r="9" fill="var(--terminal)" />
    </svg>
  )
}

export function StatusPill({
  status,
  compact = false,
  className,
}: {
  status: StatusView
  compact?: boolean
  className?: string
}) {
  const inverted = status.state === "paused" || status.state === "limited"
  const label = compact ? status.sidebarText : status.stateLabel
  return (
    <span
      className={cn(
        "inline-flex h-6 items-center gap-1.5 whitespace-nowrap rounded-full px-2.5 text-[11px] font-medium leading-none",
        inverted
          ? "bg-primary text-primary-foreground"
          : "border border-border bg-card text-foreground",
        className,
      )}
    >
      <span
        className={cn(
          "size-1.5 rounded-full",
          inverted
            ? "bg-primary-foreground"
            : status.state === "live"
              ? "bg-terminal"
              : "bg-smoke",
        )}
      />
      {label}
    </span>
  )
}
