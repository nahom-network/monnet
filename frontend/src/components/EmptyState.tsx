import type { LucideIcon } from "lucide-react"

export function EmptyState({
  icon: Icon,
  title,
  body,
}: {
  icon: LucideIcon
  title: string
  body: string
}) {
  return (
    <div className="flex flex-col items-center justify-center px-6 py-12 text-center">
      <div className="flex size-9 items-center justify-center rounded-md border border-border bg-well text-muted-foreground">
        <Icon className="size-4" strokeWidth={1.75} />
      </div>
      <div className="mt-3 text-[13px] font-medium text-foreground">{title}</div>
      <p className="mt-1.5 max-w-md text-[12px] leading-relaxed text-muted-foreground">
        {body}
      </p>
    </div>
  )
}
