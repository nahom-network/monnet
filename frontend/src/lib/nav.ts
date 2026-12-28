export type PageID = "overview" | "daily" | "monthly" | "remotes" | "settings"

export interface DailyUiState {
  day: string
  query: string
  order: number
}

export interface MonthlyUiState {
  month: string
  query: string
  order: number
}

export interface RemotesUiState {
  period: "today" | "month"
  query: string
  mostFirst: boolean
}

export const PAGE_META: Record<PageID, { title: string; subtitle: string }> = {
  overview: {
    title: "Overview",
    subtitle: "Live network activity and today's usage at a glance",
  },
  daily: {
    title: "Daily report",
    subtitle: "Which applications used the most data on a selected day",
  },
  monthly: {
    title: "Monthly usage",
    subtitle: "Filter usage by calendar month and compare daily and per-app totals",
  },
  remotes: {
    title: "Remote IPs",
    subtitle: "See which remote IP addresses your apps communicated with the most",
  },
  settings: {
    title: "Settings",
    subtitle: "Tray, startup, alerts, retention, privacy and collector diagnostics",
  },
}
