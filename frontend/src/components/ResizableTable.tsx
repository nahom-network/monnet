import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type PointerEvent as ReactPointerEvent,
  type ReactNode,
} from "react"

import { cn } from "@/lib/utils"

export type ResizableColumn = {
  key: string
  label: string
  /** Relative width used when no saved width exists. */
  defaultWeight: number
  /** Minimum pixel width enforced while dragging. */
  minWidth?: number
  /** Hide the column (and remove its grid track) at or below this viewport width. */
  hiddenAtOrBelow?: number
  align?: "left" | "right"
}

type ResizableTableContextValue = {
  columns: ResizableColumn[]
  gridTemplateColumns: string
  startResize: (key: string, event: ReactPointerEvent<HTMLElement>) => void
  resetColumn: (key: string) => void
}

const ResizableTableContext = createContext<ResizableTableContextValue | null>(
  null,
)

function storageKey(tableKey: string) {
  return `monnet.table.${tableKey}.columns.v1`
}

function loadWeights(
  tableKey: string,
  columns: ResizableColumn[],
): Record<string, number> {
  const defaults: Record<string, number> = {}
  for (const column of columns) {
    defaults[column.key] = column.defaultWeight
  }
  try {
    const raw = window.localStorage.getItem(storageKey(tableKey))
    if (!raw) return defaults
    const parsed: unknown = JSON.parse(raw)
    if (!parsed || typeof parsed !== "object") return defaults
    for (const column of columns) {
      const value = (parsed as Record<string, unknown>)[column.key]
      if (typeof value === "number" && Number.isFinite(value) && value > 0.05) {
        defaults[column.key] = value
      }
    }
  } catch {
    // Storage unavailable or corrupt: fall back to defaults.
  }
  return defaults
}

function persistWeights(tableKey: string, weights: Record<string, number>) {
  try {
    window.localStorage.setItem(storageKey(tableKey), JSON.stringify(weights))
  } catch {
    // Ignore storage failures; resizing still works for this session.
  }
}

function useViewportWidth() {
  const [width, setWidth] = useState(() =>
    typeof window === "undefined" ? 1280 : window.innerWidth,
  )
  useEffect(() => {
    const onResize = () => setWidth(window.innerWidth)
    window.addEventListener("resize", onResize)
    return () => window.removeEventListener("resize", onResize)
  }, [])
  return width
}

export function ResizableTableProvider({
  tableKey,
  columns,
  children,
}: {
  tableKey: string
  columns: ResizableColumn[]
  children: ReactNode
}) {
  const wrapRef = useRef<HTMLDivElement>(null)
  const viewportWidth = useViewportWidth()
  const [weights, setWeights] = useState<Record<string, number>>(() =>
    loadWeights(tableKey, columns),
  )
  const weightsRef = useRef(weights)
  weightsRef.current = weights

  const visibleColumns = useMemo(
    () =>
      columns.filter(
        (column) =>
          !column.hiddenAtOrBelow || viewportWidth > column.hiddenAtOrBelow,
      ),
    [columns, viewportWidth],
  )
  const visibleRef = useRef(visibleColumns)
  visibleRef.current = visibleColumns

  const gridTemplateColumns = useMemo(
    () =>
      `2rem ${visibleColumns
        .map(
          (column) =>
            `minmax(0, ${weights[column.key] ?? column.defaultWeight}fr)`,
        )
        .join(" ")}`,
    [visibleColumns, weights],
  )

  const startResize = useCallback(
    (key: string, event: ReactPointerEvent<HTMLElement>) => {
      if (event.button !== 0) return
      event.preventDefault()
      event.stopPropagation()

      const grid = wrapRef.current?.querySelector<HTMLElement>(
        "[data-resizable-grid]",
      )
      if (!grid) return

      const style = window.getComputedStyle(grid)
      const contentWidth =
        grid.clientWidth -
        (parseFloat(style.paddingLeft) || 0) -
        (parseFloat(style.paddingRight) || 0)
      if (contentWidth <= 0) return

      const currentColumns = visibleRef.current
      const column = currentColumns.find((item) => item.key === key)
      if (!column) return

      const currentWeights = weightsRef.current
      const totalWeight = currentColumns.reduce(
        (sum, item) =>
          sum + (currentWeights[item.key] ?? item.defaultWeight),
        0,
      )
      const startWeight =
        currentWeights[key] ?? column.defaultWeight
      const startPx = (contentWidth * startWeight) / totalWeight
      const othersWeight = totalWeight - startWeight
      if (othersWeight <= 0.001) return

      const minPx = column.minWidth ?? 56
      const otherCount = Math.max(0, currentColumns.length - 1)
      const maxPx = Math.max(minPx, contentWidth - 32 * otherCount)
      const startX = event.clientX
      const body = document.body
      const previousCursor = body.style.cursor
      const previousUserSelect = body.style.userSelect
      body.style.cursor = "col-resize"
      body.style.userSelect = "none"

      const onMove = (moveEvent: PointerEvent) => {
        const nextPx = Math.min(
          maxPx,
          Math.max(minPx, startPx + moveEvent.clientX - startX),
        )
        const denominator = Math.max(1, contentWidth - nextPx)
        const nextWeight = Math.max(
          0.05,
          (nextPx * othersWeight) / denominator,
        )
        const next = { ...weightsRef.current, [key]: nextWeight }
        weightsRef.current = next
        setWeights(next)
      }

      const finish = () => {
        window.removeEventListener("pointermove", onMove)
        window.removeEventListener("pointerup", finish)
        window.removeEventListener("pointercancel", finish)
        body.style.cursor = previousCursor
        body.style.userSelect = previousUserSelect
        persistWeights(tableKey, weightsRef.current)
      }

      window.addEventListener("pointermove", onMove)
      window.addEventListener("pointerup", finish)
      window.addEventListener("pointercancel", finish)
    },
    [tableKey],
  )

  const resetColumn = useCallback(
    (key: string) => {
      const column = columns.find((item) => item.key === key)
      if (!column) return
      const next = { ...weightsRef.current, [key]: column.defaultWeight }
      weightsRef.current = next
      setWeights(next)
      persistWeights(tableKey, next)
    },
    [columns, tableKey],
  )

  const value = useMemo<ResizableTableContextValue>(
    () => ({
      columns,
      gridTemplateColumns,
      startResize,
      resetColumn,
    }),
    [columns, gridTemplateColumns, startResize, resetColumn],
  )

  return (
    <ResizableTableContext.Provider value={value}>
      <div ref={wrapRef}>{children}</div>
    </ResizableTableContext.Provider>
  )
}

export function useResizableTable(): ResizableTableContextValue {
  const context = useContext(ResizableTableContext)
  if (!context) {
    throw new Error(
      "useResizableTable must be used inside ResizableTableProvider",
    )
  }
  return context
}

export function ResizableHeaderCell({
  columnKey,
  className,
  children,
}: {
  columnKey: string
  className?: string
  children: ReactNode
}) {
  const { columns, startResize, resetColumn } = useResizableTable()
  const column = columns.find((item) => item.key === columnKey)
  const alignRight = column?.align === "right"
  return (
    <div
      className={cn(
        "relative flex min-w-0 items-center",
        alignRight ? "justify-end text-right" : "justify-start",
        className,
      )}
    >
      <span className="truncate">{children}</span>
      <div
        role="separator"
        aria-orientation="vertical"
        aria-label={`Resize ${column?.label ?? columnKey} column`}
        title="Drag to resize · double-click to reset"
        onPointerDown={(event) => startResize(columnKey, event)}
        onDoubleClick={() => resetColumn(columnKey)}
        className="group absolute -right-2 top-1/2 z-10 flex h-7 w-2 -translate-y-1/2 cursor-col-resize touch-none items-center justify-center"
      >
        <span className="h-3.5 w-px rounded-full bg-transparent transition-colors group-hover:bg-line-strong group-active:bg-foreground" />
      </div>
    </div>
  )
}
