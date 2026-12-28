import { useCallback, useEffect, useState } from "react"
import { Loader2, RefreshCw, TriangleAlert } from "lucide-react"
import { Toaster, toast } from "sonner"

import { Button } from "@/components/ui/button"
import { BrandMark } from "@/components/brand"
import { PageHeader } from "@/components/PageHeader"
import { Sidebar } from "@/components/Sidebar"
import { DailyPage } from "@/pages/DailyPage"
import { MonthlyPage } from "@/pages/MonthlyPage"
import { OverviewPage } from "@/pages/OverviewPage"
import { RemotesPage } from "@/pages/RemotesPage"
import { SettingsPage } from "@/pages/SettingsPage"
import {
  backend,
  EventsOn,
  type AlertView,
  type Bootstrap,
  type ConfigView,
  type TickView,
} from "@/lib/api"
import {
  PAGE_META,
  type DailyUiState,
  type MonthlyUiState,
  type PageID,
  type RemotesUiState,
} from "@/lib/nav"
import { errorMessage } from "@/lib/utils"

export default function App() {
  const [bootstrap, setBootstrap] = useState<Bootstrap | null>(null)
  const [error, setError] = useState<string | null>(null)

  const load = useCallback(async () => {
    setError(null)
    try {
      const data = await backend.GetBootstrap()
      setBootstrap(data)
    } catch (err) {
      setError(errorMessage(err))
    }
  }, [])

  useEffect(() => {
    void load()
  }, [load])

  if (error) {
    return <BootError message={error} onRetry={() => void load()} />
  }
  if (!bootstrap) {
    return <BootScreen />
  }
  return <Workspace initial={bootstrap} />
}

function BootScreen() {
  return (
    <div className="flex h-full w-full items-center justify-center bg-background">
      <div className="flex flex-col items-center gap-4">
        <BrandMark className="size-12" />
        <div className="flex items-center gap-2 text-[12px] text-muted-foreground">
          <Loader2 className="size-3.5 animate-spin" />
          Starting monnet…
        </div>
      </div>
    </div>
  )
}

function BootError({
  message,
  onRetry,
}: {
  message: string
  onRetry: () => void
}) {
  return (
    <div className="flex h-full w-full items-center justify-center bg-background p-8">
      <div className="w-full max-w-[420px] rounded-md border border-border bg-card p-6 text-center">
        <div className="mx-auto flex size-10 items-center justify-center rounded-md border border-border bg-well">
          <TriangleAlert className="size-4" strokeWidth={1.75} />
        </div>
        <div className="mt-3 text-[14px] font-medium tracking-[-0.015em]">
          Could not start the monnet interface
        </div>
        <p className="mt-1.5 break-words text-[12px] leading-relaxed text-muted-foreground">
          {message}
        </p>
        <Button variant="outline" size="sm" className="mt-4" onClick={onRetry}>
          <RefreshCw className="size-3.5" />
          Try again
        </Button>
      </div>
    </div>
  )
}

function Workspace({ initial }: { initial: Bootstrap }) {
  const [page, setPage] = useState<PageID>("overview")
  const [config, setConfig] = useState<ConfigView>(initial.config)
  const [tick, setTick] = useState<TickView>({
    live: initial.live,
    status: initial.status,
    paused: initial.live.paused,
    capture: initial.capture,
  })
  const [dailyUi, setDailyUi] = useState<DailyUiState>({
    day: initial.today,
    query: "",
    order: 0,
  })
  const [monthlyUi, setMonthlyUi] = useState<MonthlyUiState>({
    month: initial.month,
    query: "",
    order: 0,
  })
  const [remotesUi, setRemotesUi] = useState<RemotesUiState>({
    period: "today",
    query: "",
    mostFirst: true,
  })
  const [systemDark, setSystemDark] = useState(
    () => window.matchMedia("(prefers-color-scheme: dark)").matches,
  )

  useEffect(() => {
    const media = window.matchMedia("(prefers-color-scheme: dark)")
    const listener = (event: MediaQueryListEvent) => setSystemDark(event.matches)
    media.addEventListener("change", listener)
    return () => media.removeEventListener("change", listener)
  }, [])

  const isDark =
    config.theme === "dark" || (config.theme === "system" && systemDark)

  useEffect(() => {
    document.documentElement.classList.toggle("dark", isDark)
  }, [isDark])

  useEffect(() => {
    const offTick = EventsOn("monnet:tick", (payload: TickView) => {
      // Hidden-to-tray windows keep recording in Go without waking the
      // webview every second. The next tick after reopening refreshes the UI.
      if (!payload || document.visibilityState === "hidden") return
      setTick(payload)
    })
    const offAlert = EventsOn("monnet:alert", (alert: AlertView) => {
      if (!alert) return
      toast(alert.title, { description: alert.message })
    })
    return () => {
      offTick()
      offAlert()
    }
  }, [])

  async function togglePause() {
    try {
      const next = await backend.SetPaused(!tick.paused)
      setTick(next)
    } catch (err) {
      toast.error("Could not update monitoring", {
        description: errorMessage(err),
      })
    }
  }

  const handleConfigChange = useCallback((next: ConfigView) => {
    setConfig(next)
  }, [])

  const openRemotes = useCallback((period: "today" | "month") => {
    setRemotesUi((prev) => ({ ...prev, period }))
    setPage("remotes")
  }, [])

  const meta = PAGE_META[page]

  return (
    <div className="flex h-full w-full overflow-hidden bg-background text-foreground">
      <Sidebar
        version={initial.version}
        status={tick.status}
        page={page}
        onNavigate={setPage}
      />
      <div className="relative flex min-w-0 flex-1 flex-col overflow-hidden">
        <div
          className="spectrum-strip pointer-events-none absolute inset-x-0 top-0 z-40 h-[2px]"
          aria-hidden="true"
        />
        <PageHeader
          title={meta.title}
          subtitle={meta.subtitle}
          status={tick.status}
          paused={tick.paused}
          onTogglePause={() => void togglePause()}
        />
        <main className="min-h-0 flex-1 overflow-y-auto">
          <div className="mx-auto w-full max-w-[1320px] px-8 pb-10 pt-6">
            {page === "overview" ? (
              <OverviewPage tick={tick} onNavigate={setPage} />
            ) : null}
            {page === "daily" ? (
              <DailyPage
                tick={tick}
                state={dailyUi}
                setState={setDailyUi}
                orders={initial.sortOrders}
              />
            ) : null}
            {page === "monthly" ? (
              <MonthlyPage
                tick={tick}
                state={monthlyUi}
                setState={setMonthlyUi}
                orders={initial.sortOrders}
                onOpenRemotes={openRemotes}
                onOpenSettings={() => setPage("settings")}
              />
            ) : null}
            {page === "remotes" ? (
              <RemotesPage tick={tick} state={remotesUi} setState={setRemotesUi} />
            ) : null}
            {page === "settings" ? (
              <SettingsPage
                config={config}
                status={tick.status}
                version={initial.version}
                platform={initial.platform}
                dataPath={initial.dataPath}
                configPath={initial.configPath}
                autostartPath={initial.autostartPath}
                capture={tick.capture}
                onConfigChange={handleConfigChange}
              />
            ) : null}
          </div>
        </main>
      </div>
      <Toaster position="bottom-right" theme={isDark ? "dark" : "light"} />
    </div>
  )
}
