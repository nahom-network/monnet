import { TriangleAlert } from "lucide-react"

import { Button } from "@/components/ui/button"

export function PageError({
  message,
  onRetry,
}: {
  message: string
  onRetry: () => void
}) {
  return (
    <div className="flex flex-col items-center justify-center rounded-md border border-border bg-card px-6 py-16 text-center">
      <div className="flex size-9 items-center justify-center rounded-md border border-border bg-well text-foreground">
        <TriangleAlert className="size-4" strokeWidth={1.75} />
      </div>
      <div className="mt-3 text-[13px] font-medium text-foreground">
        Could not load this view
      </div>
      <p className="mt-1.5 max-w-md break-words text-[12px] leading-relaxed text-muted-foreground">
        {message}
      </p>
      <Button variant="outline" size="sm" className="mt-4" onClick={onRetry}>
        Try again
      </Button>
    </div>
  )
}
