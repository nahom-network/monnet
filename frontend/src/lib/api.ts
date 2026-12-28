import * as backend from "../../wailsjs/go/desktop/App"
import type { desktop } from "../../wailsjs/go/models"
import { EventsOn } from "../../wailsjs/runtime/runtime"

export { backend, EventsOn }

export type Bootstrap = desktop.Bootstrap
export type ConfigView = desktop.ConfigView
export type StatusView = desktop.StatusView
export type LiveView = desktop.LiveView
export type SortOrderView = desktop.SortOrderView
export type OverviewData = desktop.OverviewData
export type DailyData = desktop.DailyData
export type MonthlyData = desktop.MonthlyData
export type DailyPointView = desktop.DailyPointView
export type RemotesData = desktop.RemotesData
export type SettingsData = desktop.SettingsData
export type AppRowView = desktop.AppRowView
export type RemoteRowView = desktop.RemoteRowView
export type ActionResult = desktop.ActionResult
export type ExportResult = desktop.ExportResult
export type CapView = desktop.CapView
export type RatePointView = desktop.RatePointView
export type DomainCaptureView = desktop.DomainCaptureView

// Event payloads are emitted by the backend without being part of a bound
// method signature, so they are declared structurally here.
export interface TickView {
  live: LiveView
  status: StatusView
  paused: boolean
  capture: DomainCaptureView
}

export interface AlertView {
  month: string
  level: number
  used: number
  cap: number
  title: string
  message: string
}
