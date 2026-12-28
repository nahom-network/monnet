import type { ReactNode } from "react"
import type { LucideIcon } from "lucide-react"

import { cn } from "@/lib/utils"

export function StatCard({
  label,
  value,
  caption,
  mono = false,
  icon: Icon,
  valueClassName,
}: {
  label: string
  value: ReactNode
  caption?: ReactNode
  mono?: boolean
  icon?: LucideIcon
  valueClassName?: string
}) {
  return (
    <div className="flex min-h-[108px] min-w-0 flex-col justify-between rounded-md border border-border bg-card p-4">
      <div className="flex items-center justify-between gap-2">
        <span className="eyebrow truncate text-muted-foreground">{label}</span>
        {Icon ? (
          <Icon className="size-3.5 shrink-0 text-smoke" strokeWidth={1.75} />
        ) : null}
      </div>
      <div className="mt-4 min-w-0">
        <div
          className={cn(
            "truncate text-[28px] leading-none tracking-[-0.04em] text-foreground",
            mono ? "mono text-[20px] tracking-[-0.03em]" : "font-[450]",
            valueClassName,
          )}
        >
          {value}
        </div>
        {caption ? (
          <div className="mt-2.5 truncate text-[12px] leading-none text-muted-foreground">
            {caption}
          </div>
        ) : null}
      </div>
    </div>
  )
}
