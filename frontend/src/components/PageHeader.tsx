import { Pause, Play } from "lucide-react"

import { Button } from "@/components/ui/button"
import { StatusPill } from "@/components/brand"
import type { StatusView } from "@/lib/api"

export function PageHeader({
  title,
  subtitle,
  status,
  paused,
  onTogglePause,
}: {
  title: string
  subtitle: string
  status: StatusView
  paused: boolean
  onTogglePause: () => void
}) {
  return (
    <header className="relative z-30 flex h-[68px] shrink-0 items-center justify-between gap-4 border-b border-border bg-background/85 px-8 backdrop-blur-xl">
      <div className="min-w-0">
        <h1 className="truncate text-[25px] font-[450] leading-none tracking-[-0.045em] text-foreground">
          {title}
        </h1>
        <p className="mt-2 truncate text-[12px] leading-none text-muted-foreground">
          {subtitle}
        </p>
      </div>
      <div className="flex shrink-0 items-center gap-2">
        <StatusPill status={status} />
        <Button
          variant={paused ? "default" : "outline"}
          size="sm"
          onClick={onTogglePause}
          aria-label={paused ? "Resume monitoring" : "Pause monitoring"}
        >
          {paused ? (
            <Play className="size-3.5" />
          ) : (
            <Pause className="size-3.5" />
          )}
          {paused ? "Resume" : "Pause"}
        </Button>
      </div>
    </header>
  )
}
