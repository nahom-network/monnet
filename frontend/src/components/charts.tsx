import { useMemo, useRef, useState } from "react"

import type { DailyPointView, RatePointView } from "@/lib/api"
import { formatBytes, formatRate, monthShort } from "@/lib/format"

const W = 1000
const H = 220
const TOP = 10
const BOTTOM = H - 10
const PLOT_H = BOTTOM - TOP

function topRoundedBar(x: number, y: number, w: number, h: number, radius = 1.5) {
  const r = Math.max(0, Math.min(radius, h, w / 2))
  return `M${x} ${y + h} V${y + r} Q${x} ${y} ${x + r} ${y} H${x + w - r} Q${x + w} ${y} ${x + w} ${y + r} V${y + h} Z`
}

function GridLines() {
  return (
    <>
      {[0, 1 / 3, 2 / 3, 1].map((fraction) => {
        const y = TOP + PLOT_H * fraction
        return (
          <line
            key={fraction}
            x1={0}
            x2={W}
            y1={y}
            y2={y}
            stroke="var(--border)"
            strokeWidth={1}
            vectorEffect="non-scaling-stroke"
          />
        )
      })}
    </>
  )
}

export function LiveChart({
  history,
  peak,
  paused,
}: {
  history: RatePointView[]
  peak: number
  paused: boolean
}) {
  const [hover, setHover] = useState<number | null>(null)
  const wrapRef = useRef<HTMLDivElement>(null)
  const len = history.length
  const max = Math.max(peak, 1)

  const points = useMemo(() => {
    const yFor = (value: number) =>
      BOTTOM - Math.min(1, Math.max(0, value / max)) * PLOT_H
    return history.map((point, index) => {
      const slot = 90 - len + index
      return {
        x: ((slot + 0.5) / 90) * W,
        yRx: yFor(point.rx),
        yTx: yFor(point.tx),
        rx: point.rx,
        tx: point.tx,
      }
    })
  }, [history, len, max])

  const rxPath = useMemo(() => {
    if (points.length < 2) return ""
    return points
      .map(
        (point, index) =>
          `${index === 0 ? "M" : "L"}${point.x.toFixed(2)} ${point.yRx.toFixed(2)}`,
      )
      .join(" ")
  }, [points])

  const txPath = useMemo(() => {
    if (points.length < 2) return ""
    return points
      .map(
        (point, index) =>
          `${index === 0 ? "M" : "L"}${point.x.toFixed(2)} ${point.yTx.toFixed(2)}`,
      )
      .join(" ")
  }, [points])

  const areaPath = useMemo(() => {
    if (points.length < 2) return ""
    const first = points[0]
    const last = points[points.length - 1]
    return `${rxPath} L${last.x.toFixed(2)} ${BOTTOM} L${first.x.toFixed(2)} ${BOTTOM} Z`
  }, [points, rxPath])

  const hoverPoint = hover !== null ? points[hover] : undefined

  function handlePointerMove(event: React.PointerEvent<SVGSVGElement>) {
    if (len === 0 || !wrapRef.current) {
      setHover(null)
      return
    }
    const rect = wrapRef.current.getBoundingClientRect()
    const ratio = Math.min(1, Math.max(0, (event.clientX - rect.left) / rect.width))
    const slot = Math.min(89, Math.max(0, Math.floor(ratio * 90)))
    const index = slot - (90 - len)
    setHover(index >= 0 && index < len ? index : null)
  }

  const emptyText = paused
    ? "Monitoring is paused — resume to add new samples"
    : "Waiting for traffic — the chart fills as data arrives"

  return (
    <div>
      <div
        ref={wrapRef}
        className="relative h-[230px] w-full overflow-hidden rounded-md border border-border bg-well"
      >
        <svg
          className="absolute inset-0 h-full w-full"
          viewBox={`0 0 ${W} ${H}`}
          preserveAspectRatio="none"
          onPointerMove={handlePointerMove}
          onPointerLeave={() => setHover(null)}
          role="img"
          aria-label="Download and upload throughput over the last 90 seconds"
        >
          <GridLines />
          {areaPath ? (
            <path d={areaPath} fill="var(--foreground)" fillOpacity={0.045} />
          ) : null}
          {rxPath ? (
            <path
              d={rxPath}
              fill="none"
              stroke="var(--foreground)"
              strokeWidth={1.75}
              strokeLinejoin="round"
              strokeLinecap="round"
              vectorEffect="non-scaling-stroke"
            />
          ) : null}
          {txPath ? (
            <path
              d={txPath}
              fill="none"
              stroke="var(--terminal)"
              strokeWidth={1.75}
              strokeLinejoin="round"
              strokeLinecap="round"
              vectorEffect="non-scaling-stroke"
            />
          ) : null}
          {hoverPoint ? (
            <line
              x1={hoverPoint.x}
              x2={hoverPoint.x}
              y1={TOP}
              y2={BOTTOM}
              stroke="var(--line-strong)"
              strokeWidth={1}
              vectorEffect="non-scaling-stroke"
            />
          ) : null}
        </svg>

        {len === 0 ? (
          <div className="pointer-events-none absolute inset-0 flex items-center justify-center px-6 text-center text-[12px] text-muted-foreground">
            {emptyText}
          </div>
        ) : null}

        {hoverPoint ? (
          <>
            <div
              className="pointer-events-none absolute size-2 -translate-x-1/2 -translate-y-1/2 rounded-full border-2 border-[var(--background)] bg-[var(--foreground)]"
              style={{
                left: `${(hoverPoint.x / W) * 100}%`,
                top: `${(hoverPoint.yRx / H) * 100}%`,
              }}
            />
            <div
              className="pointer-events-none absolute size-2 -translate-x-1/2 -translate-y-1/2 rounded-full border-2 border-[var(--background)] bg-[var(--terminal)]"
              style={{
                left: `${(hoverPoint.x / W) * 100}%`,
                top: `${(hoverPoint.yTx / H) * 100}%`,
              }}
            />
            <div
              className="pointer-events-none absolute top-2 z-10 -translate-x-1/2 whitespace-nowrap rounded-md border border-border bg-popover px-2.5 py-2 text-popover-foreground"
              style={{
                left: `${Math.min(86, Math.max(14, (hoverPoint.x / W) * 100))}%`,
              }}
            >
              <div className="flex items-center gap-2 text-[10px] leading-none">
                <span className="size-1.5 rounded-full bg-foreground" />
                <span className="mono">↓ {formatRate(hoverPoint.rx)}</span>
              </div>
              <div className="mt-1.5 flex items-center gap-2 text-[10px] leading-none">
                <span className="size-1.5 rounded-full bg-terminal" />
                <span className="mono">↑ {formatRate(hoverPoint.tx)}</span>
              </div>
            </div>
          </>
        ) : null}
      </div>
      <div className="mt-2 flex items-center justify-between font-mono text-[10px] leading-none text-muted-foreground">
        <span>90 seconds ago</span>
        <span>now</span>
      </div>
    </div>
  )
}

export function MonthChart({ daily }: { daily: DailyPointView[] }) {
  const [hover, setHover] = useState<number | null>(null)
  const wrapRef = useRef<HTMLDivElement>(null)
  const n = daily.length || 1
  const maxTotal = useMemo(
    () => Math.max(1, ...daily.map((day) => day.total)),
    [daily],
  )
  const hasData = daily.some((day) => day.total > 0)
  const slotWidth = W / n
  const barWidth = Math.min(slotWidth * 0.56, 16)
  const hoveredDay = hover !== null ? daily[hover] : undefined

  const labels = useMemo(() => {
    if (n <= 0) return []
    const candidates = [1, 8, 15, 22, n]
    const seen = new Set<number>()
    return candidates
      .filter((day) => day >= 1 && day <= n && !seen.has(day) && seen.add(day))
      .map((day, index, list) => ({ day, first: index === 0, last: index === list.length - 1 }))
  }, [n])

  function handlePointerMove(event: React.PointerEvent<HTMLDivElement>) {
    if (!hasData || !wrapRef.current) {
      setHover(null)
      return
    }
    const rect = wrapRef.current.getBoundingClientRect()
    const ratio = Math.min(0.9999, Math.max(0, (event.clientX - rect.left) / rect.width))
    setHover(Math.min(n - 1, Math.floor(ratio * n)))
  }

  return (
    <div>
      <div
        ref={wrapRef}
        className="relative h-[230px] w-full overflow-hidden rounded-md border border-border bg-well"
        onPointerMove={handlePointerMove}
        onPointerLeave={() => setHover(null)}
      >
        <svg
          className="absolute inset-0 h-full w-full"
          viewBox={`0 0 ${W} ${H}`}
          preserveAspectRatio="none"
          role="img"
          aria-label="Daily download and upload traffic for the selected month"
        >
          <GridLines />
          {daily.map((day, index) => {
            const rxH = (day.rx / maxTotal) * PLOT_H
            const txH = (day.tx / maxTotal) * PLOT_H
            const x = index * slotWidth + (slotWidth - barWidth) / 2
            const rxTop = BOTTOM - rxH
            const txTop = rxTop - txH
            return (
              <g key={day.date}>
                {hover === index ? (
                  <rect
                    x={index * slotWidth}
                    y={0}
                    width={slotWidth}
                    height={H}
                    fill="var(--foreground)"
                    fillOpacity={0.035}
                  />
                ) : null}
                {txH > 0.2 ? (
                  <path
                    d={topRoundedBar(
                      x,
                      txTop,
                      barWidth,
                      Math.max(0.5, Math.min(txH, rxTop - TOP)),
                    )}
                    fill="var(--terminal)"
                  />
                ) : null}
                {rxH > 0.2 ? (
                  txH > 0.2 ? (
                    <rect
                      x={x}
                      y={rxTop}
                      width={barWidth}
                      height={Math.max(0.5, rxH)}
                      fill="var(--foreground)"
                    />
                  ) : (
                    <path
                      d={topRoundedBar(x, rxTop, barWidth, Math.max(0.5, rxH))}
                      fill="var(--foreground)"
                    />
                  )
                ) : null}
              </g>
            )
          })}
        </svg>

        {!hasData ? (
          <div className="pointer-events-none absolute inset-0 flex items-center justify-center px-6 text-center text-[12px] text-muted-foreground">
            No traffic recorded in this month
          </div>
        ) : null}

        {hoveredDay && hoveredDay.total > 0 ? (
          <div
            className="pointer-events-none absolute top-2 z-10 -translate-x-1/2 whitespace-nowrap rounded-md border border-border bg-popover px-2.5 py-2 text-popover-foreground"
            style={{
              left: `${Math.min(84, Math.max(16, ((hover! + 0.5) / n) * 100))}%`,
            }}
          >
            <div className="eyebrow text-muted-foreground">
              {monthShort(hoveredDay.date)}
            </div>
            <div className="mt-1.5 flex items-center gap-2 text-[10px] leading-none">
              <span className="size-1.5 rounded-full bg-foreground" />
              <span className="mono">↓ {formatBytes(hoveredDay.rx)}</span>
            </div>
            <div className="mt-1.5 flex items-center gap-2 text-[10px] leading-none">
              <span className="size-1.5 rounded-full bg-terminal" />
              <span className="mono">↑ {formatBytes(hoveredDay.tx)}</span>
            </div>
            <div className="mono mt-1.5 border-t border-border pt-1.5 text-[10px] leading-none text-foreground">
              Total {formatBytes(hoveredDay.total)}
            </div>
          </div>
        ) : null}
      </div>
      <div className="relative mt-2 h-3.5 w-full">
        {labels.map(({ day, first, last }) => (
          <span
            key={day}
            className={`absolute font-mono text-[10px] leading-none text-muted-foreground ${
              first ? "" : last ? "-translate-x-full" : "-translate-x-1/2"
            }`}
            style={{ left: `${((day - 0.5) / n) * 100}%` }}
          >
            {day}
          </span>
        ))}
      </div>
    </div>
  )
}
