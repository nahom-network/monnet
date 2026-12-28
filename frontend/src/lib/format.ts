// Human-readable formatting and local calendar helpers shared by all pages.

export function formatBytes(n: number): string {
  if (!Number.isFinite(n)) return "0 B"
  if (n < 0) return "-" + formatBytes(-n)
  if (n < 1000) return `${Math.round(n)} B`
  const units = ["KB", "MB", "GB", "TB", "PB"]
  let v = n
  let i = -1
  while (v >= 1000 && i < units.length - 1) {
    v /= 1000
    i++
  }
  let s: string
  if (v >= 100) s = v.toFixed(0)
  else if (v >= 10) s = v.toFixed(1)
  else s = parseFloat(v.toFixed(2)).toString()
  return `${s} ${units[i]}`
}

export function formatRate(bytesPerSecond: number): string {
  let v = bytesPerSecond
  if (!Number.isFinite(v) || v < 0) v = 0
  return `${formatBytes(Math.round(v))}/s`
}

export function formatPercent(p: number): string {
  if (!Number.isFinite(p) || p <= 0) return "0%"
  if (p < 0.1) return "<0.1%"
  return `${p < 10 ? p.toFixed(1) : p.toFixed(0)}%`
}

export function plural(n: number, one: string, many: string): string {
  return n === 1 ? one : many
}

const pad = (n: number) => String(n).padStart(2, "0")

export function parseDay(day: string): Date {
  const [y, m, d] = day.split("-").map(Number)
  return new Date(y, m - 1, d)
}

export function addDays(day: string, delta: number): string {
  const d = parseDay(day)
  d.setDate(d.getDate() + delta)
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

export function todayStr(): string {
  const d = new Date()
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

export function addMonths(month: string, delta: number): string {
  const [y, m] = month.split("-").map(Number)
  const d = new Date(y, m - 1 + delta, 1)
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}`
}

export function monthOfToday(): string {
  const d = new Date()
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}`
}

export function domainSummary(domains?: string[] | null): string {
  if (!domains || domains.length === 0) return ""
  return domains.length > 1 ? `${domains[0]} +${domains.length - 1}` : domains[0]
}

export function monogram(name: string): string {
  const clean = name.replace(/[^A-Za-z0-9]/g, "")
  return (clean[0] ?? "?").toUpperCase()
}

export function monthShort(dateStr: string): string {
  const [y, m, d] = dateStr.split("-").map(Number)
  return new Date(y, m - 1, d).toLocaleDateString("en-US", {
    month: "short",
    day: "numeric",
  })
}

const WEEKDAYS = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"]
const MONTHS = [
  "Jan",
  "Feb",
  "Mar",
  "Apr",
  "May",
  "Jun",
  "Jul",
  "Aug",
  "Sep",
  "Oct",
  "Nov",
  "Dec",
]

export function dayLabel(day: string): string {
  const d = parseDay(day)
  const base = `${WEEKDAYS[d.getDay()]}, ${pad(d.getDate())} ${MONTHS[d.getMonth()]} ${d.getFullYear()}`
  const today = todayStr()
  if (day === today) return `Today · ${base}`
  if (day === addDays(today, -1)) return `Yesterday · ${base}`
  return base
}
