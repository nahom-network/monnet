import { useState, type ReactNode } from "react"
import { Check, Trash2, TriangleAlert } from "lucide-react"
import { toast } from "sonner"

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Segmented } from "@/components/Segmented"
import { Separator } from "@/components/ui/separator"
import { StatusPill } from "@/components/brand"
import { Switch } from "@/components/ui/switch"
import { backend, type ConfigView, type StatusView } from "@/lib/api"
import { errorMessage, cn } from "@/lib/utils"

type Feedback = { ok: boolean; message: string }

function Panel({
  eyebrow,
  title,
  description,
  children,
}: {
  eyebrow: string
  title: string
  description?: string
  children: ReactNode
}) {
  return (
    <section className="overflow-hidden rounded-md border border-border bg-card">
      <div className="border-b border-border p-4">
        <div className="eyebrow text-muted-foreground">{eyebrow}</div>
        <h2 className="mt-1.5 text-[15px] font-medium leading-tight tracking-[-0.015em] text-foreground">
          {title}
        </h2>
        {description ? (
          <p className="mt-1.5 text-[12px] leading-relaxed text-muted-foreground">
            {description}
          </p>
        ) : null}
      </div>
      {children}
    </section>
  )
}

function Row({
  label,
  description,
  htmlFor,
  children,
}: {
  label: string
  description?: ReactNode
  htmlFor?: string
  children: ReactNode
}) {
  return (
    <div className="flex items-start justify-between gap-4 border-b border-border px-4 py-3.5 last:border-b-0">
      <div className="min-w-0">
        {htmlFor ? (
          <Label
            htmlFor={htmlFor}
            className="text-[13px] font-medium leading-tight text-foreground"
          >
            {label}
          </Label>
        ) : (
          <div className="text-[13px] font-medium leading-tight text-foreground">
            {label}
          </div>
        )}
        {description ? (
          <div className="mt-1 text-[11.5px] leading-relaxed text-muted-foreground">
            {description}
          </div>
        ) : null}
      </div>
      <div className="shrink-0 pt-0.5">{children}</div>
    </div>
  )
}

function Feedback({ feedback }: { feedback: Feedback | null }) {
  if (!feedback) return null
  return (
    <div
      className={cn(
        "mt-3 flex items-start gap-2 rounded-md border px-3 py-2 text-[11.5px] leading-relaxed",
        feedback.ok
          ? "border-border bg-well text-muted-foreground"
          : "border-foreground/25 bg-well text-foreground",
      )}
    >
      {feedback.ok ? (
        <Check className="mt-0.5 size-3.5 shrink-0 text-terminal" strokeWidth={2} />
      ) : (
        <TriangleAlert className="mt-0.5 size-3.5 shrink-0" strokeWidth={1.75} />
      )}
      <span>{feedback.message}</span>
    </div>
  )
}

export function SettingsPage({
  config,
  status,
  version,
  platform,
  dataPath,
  configPath,
  autostartPath,
  onConfigChange,
}: {
  config: ConfigView
  status: StatusView
  version: string
  platform: string
  dataPath: string
  configPath: string
  autostartPath: string
  onConfigChange: (config: ConfigView) => void
}) {
  const [pending, setPending] = useState<string | null>(null)
  const [capInput, setCapInput] = useState(
    config.monthlyCapGb > 0 ? String(config.monthlyCapGb) : "0",
  )
  const [retentionInput, setRetentionInput] = useState(
    String(config.retentionDays),
  )
  const [capFeedback, setCapFeedback] = useState<Feedback | null>(null)
  const [retentionFeedback, setRetentionFeedback] = useState<Feedback | null>(
    null,
  )
  const [clearing, setClearing] = useState(false)
  const [clearOpen, setClearOpen] = useState(false)

  async function applyToggle(
    key: string,
    action: () => Promise<ConfigView>,
    successMessage?: () => void,
  ) {
    setPending(key)
    try {
      const next = await action()
      onConfigChange(next)
      successMessage?.()
    } catch (err) {
      toast.error("Could not save preference", {
        description: errorMessage(err),
      })
    } finally {
      setPending(null)
    }
  }

  async function changeTheme(theme: string) {
    if (theme === config.theme) return
    setPending("theme")
    try {
      const next = await backend.SetTheme(theme)
      onConfigChange(next)
    } catch (err) {
      toast.error("Could not change appearance", {
        description: errorMessage(err),
      })
    } finally {
      setPending(null)
    }
  }

  async function applyCap() {
    const trimmed = capInput.trim().replace(",", ".")
    const value = Number(trimmed)
    if (trimmed === "" || !Number.isFinite(value) || value < 0 || value > 1_000_000) {
      setCapFeedback({
        ok: false,
        message: "Enter a non-negative number of GB, for example 25 or 0.5.",
      })
      return
    }
    setPending("cap")
    try {
      const result = await backend.ApplyMonthlyCap(value)
      onConfigChange(result.config)
      setCapFeedback({ ok: result.ok, message: result.message })
      if (result.ok) {
        setCapInput(
          result.config.monthlyCapGb > 0
            ? String(result.config.monthlyCapGb)
            : "0",
        )
      }
    } catch (err) {
      setCapFeedback({ ok: false, message: errorMessage(err) })
    } finally {
      setPending(null)
    }
  }

  async function applyRetention() {
    const trimmed = retentionInput.trim()
    const value = Number(trimmed)
    if (
      trimmed === "" ||
      !Number.isInteger(value) ||
      value < 1 ||
      value > 36500
    ) {
      setRetentionFeedback({
        ok: false,
        message: "Enter a whole number of days between 1 and 36500.",
      })
      return
    }
    setPending("retention")
    try {
      const result = await backend.ApplyRetention(value)
      onConfigChange(result.config)
      setRetentionFeedback({ ok: result.ok, message: result.message })
      if (result.config.retentionDays > 0) {
        setRetentionInput(String(result.config.retentionDays))
      }
    } catch (err) {
      setRetentionFeedback({ ok: false, message: errorMessage(err) })
    } finally {
      setPending(null)
    }
  }

  async function clearHistory() {
    if (clearing) return
    setClearing(true)
    try {
      const result = await backend.ClearHistory()
      if (result.ok) {
        onConfigChange(result.config)
        toast.success("History cleared", {
          description: "All stored monnet usage history has been deleted.",
        })
      } else {
        toast.error("Could not clear history", {
          description: result.message,
        })
      }
    } catch (err) {
      toast.error("Could not clear history", {
        description: errorMessage(err),
      })
    } finally {
      setClearing(false)
    }
  }

  return (
    <div className="grid grid-cols-1 items-start gap-4 xl:grid-cols-2">
      <div className="space-y-4">
        <Panel
          eyebrow="Preferences"
          title="General"
          description="Window, startup and appearance preferences are saved immediately."
        >
          <Row
            label="Close window to the system tray"
            description="Closing the window hides monnet while monitoring continues."
            htmlFor="close-to-tray"
          >
            <Switch
              id="close-to-tray"
              checked={config.closeToTray}
              disabled={pending === "close"}
              onCheckedChange={(checked) =>
                void applyToggle("close", () =>
                  backend.SetCloseToTray(checked),
                )
              }
            />
          </Row>
          <Row
            label="Start minimized in the system tray"
            description="Launch without showing the window. Takes effect next launch."
            htmlFor="start-minimized"
          >
            <Switch
              id="start-minimized"
              checked={config.startMinimized}
              disabled={pending === "minimized"}
              onCheckedChange={(checked) =>
                void applyToggle("minimized", () =>
                  backend.SetStartMinimized(checked),
                )
              }
            />
          </Row>
          <Row
            label="Launch monnet at login"
            description={
              <>
                Starts minimized with{" "}
                <span className="mono text-[10.5px]">--minimized</span> when
                you sign in.
                <div className="mono mt-1.5 break-all text-[10px] leading-relaxed text-smoke">
                  {autostartPath || "Autostart entry not available"}
                </div>
              </>
            }
            htmlFor="launch-login"
          >
            <Switch
              id="launch-login"
              checked={config.launchAtLogin}
              disabled={pending === "login"}
              onCheckedChange={(checked) =>
                void applyToggle(
                  "login",
                  () => backend.SetLaunchAtLogin(checked),
                  () =>
                    toast.success(
                      checked
                        ? "Launch at login enabled"
                        : "Launch at login disabled",
                      {
                        description: checked
                          ? "monnet will start minimized when you sign in."
                          : "monnet will no longer start automatically.",
                      },
                    ),
                )
              }
            />
          </Row>
          <Row
            label="Resolve domain names"
            description="Look up PTR hostnames for remote IPs through your system DNS resolver and cache them locally for 7 days. Disable to hide hostnames and skip all reverse-DNS queries."
            htmlFor="resolve-domains"
          >
            <Switch
              id="resolve-domains"
              checked={config.resolveDomains}
              disabled={pending === "domains"}
              onCheckedChange={(checked) =>
                void applyToggle(
                  "domains",
                  () => backend.SetResolveDomains(checked),
                  () =>
                    toast.success(
                      checked
                        ? "Domain resolution enabled"
                        : "Domain resolution disabled",
                      {
                        description: checked
                          ? "Remote IPs will show hostnames from reverse DNS."
                          : "Hostnames are hidden and no reverse-DNS queries will run.",
                      },
                    ),
                )
              }
            />
          </Row>
          <Row
            label="Appearance"
            description="Follow the OS, or pin the paper light or obsidian dark theme."
          >
            <div className="flex justify-end">
              <Segmented
                ariaLabel="Appearance theme"
                value={config.theme}
                onChange={(theme) => void changeTheme(theme)}
                options={[
                  { value: "light", label: "Light" },
                  { value: "dark", label: "Dark" },
                  { value: "system", label: "System" },
                ]}
              />
            </div>
          </Row>
        </Panel>

        <Panel
          eyebrow="Diagnostics"
          title="Collector health & privacy"
          description="What is being measured right now and how much detail it provides."
        >
          <div className="p-4">
            <div className="flex flex-wrap items-center gap-2">
              <StatusPill status={status} />
              <span className="mono text-[11px] leading-none text-foreground">
                {status.mode || "Collector"}
              </span>
            </div>
            <p className="mt-3 text-[12px] leading-relaxed text-muted-foreground">
              {status.detail || "No collector detail reported yet."}
            </p>
            <div
              className={cn(
                "mt-3 rounded-md border px-3 py-2 text-[11.5px] leading-relaxed",
                status.error
                  ? "border-foreground/25 bg-well text-foreground"
                  : "border-border bg-well text-muted-foreground",
              )}
            >
              {status.error
                ? `Collector issue: ${status.error}`
                : "Collector health: no errors reported."}
            </div>
          </div>
          <div className="border-t border-border p-4">
            <div className="eyebrow text-muted-foreground">Privileges</div>
            <p className="mt-1.5 text-[11.5px] leading-relaxed text-muted-foreground">
              Windows uses a real-time ETW session (run as Administrator if
              per-app events are denied). Linux eBPF needs root or CAP_BPF +
              CAP_PERFMON. macOS uses Apple's nettop for per-app totals; remote
              IPs are not attributed there.
            </p>
          </div>
          <div className="border-t border-border p-4">
            <div className="eyebrow text-muted-foreground">Privacy</div>
            <p className="mt-1.5 text-[11.5px] leading-relaxed text-muted-foreground">
              monnet stores only byte counts, application names, executable
              paths, remote IP addresses, reverse-DNS hostnames, ports, and
              protocols. It never captures packet payloads or page URLs and
              sends no telemetry. When domain resolution is enabled, it looks
              up PTR hostnames for observed remote IPs through your system DNS
              resolver; this is the only network request the app makes and can
              be turned off above.
            </p>
          </div>
        </Panel>
      </div>

      <div className="space-y-4">
        <Panel
          eyebrow="Data cap & history"
          title="Storage & alerts"
          description="Cap alerts are desktop notifications. History lives in a local SQLite database."
        >
          <div className="border-b border-border p-4">
            <div className="flex flex-wrap items-end justify-between gap-3">
              <div className="min-w-0 flex-1">
                <div className="text-[13px] font-medium leading-tight text-foreground">
                  Monthly data cap (GB)
                </div>
                <p className="mt-1 max-w-[42ch] text-[11.5px] leading-relaxed text-muted-foreground">
                  0 disables the cap. Decimal GB matches ISP and Windows usage
                  figures.
                </p>
              </div>
              <div className="flex items-center gap-2">
                <Label htmlFor="monthly-cap" className="sr-only">
                  Monthly data cap in GB
                </Label>
                <Input
                  id="monthly-cap"
                  value={capInput}
                  onChange={(event) => setCapInput(event.target.value)}
                  placeholder="e.g. 25"
                  inputMode="decimal"
                  className="mono h-8 w-[104px] text-right"
                />
                <Button
                  variant="outline"
                  size="sm"
                  className="h-8"
                  disabled={pending === "cap"}
                  onClick={() => void applyCap()}
                >
                  Apply
                </Button>
              </div>
            </div>
            <Feedback feedback={capFeedback} />
          </div>

          <div className="border-b border-border p-4">
            <div className="flex flex-wrap items-end justify-between gap-3">
              <div className="min-w-0 flex-1">
                <div className="text-[13px] font-medium leading-tight text-foreground">
                  Keep history for (days)
                </div>
                <p className="mt-1 max-w-[42ch] text-[11.5px] leading-relaxed text-muted-foreground">
                  Older days are pruned now and on launch. Today is always kept.
                </p>
              </div>
              <div className="flex items-center gap-2">
                <Label htmlFor="retention-days" className="sr-only">
                  Retention in days
                </Label>
                <Input
                  id="retention-days"
                  value={retentionInput}
                  onChange={(event) => setRetentionInput(event.target.value)}
                  inputMode="numeric"
                  className="mono h-8 w-[104px] text-right"
                />
                <Button
                  variant="outline"
                  size="sm"
                  className="h-8"
                  disabled={pending === "retention"}
                  onClick={() => void applyRetention()}
                >
                  Apply
                </Button>
              </div>
            </div>
            <Feedback feedback={retentionFeedback} />
          </div>

          <div className="p-4">
            <div className="eyebrow text-muted-foreground">Local database</div>
            <div className="mono mt-2 break-all rounded-md border border-border bg-well px-3 py-2 text-[10.5px] leading-relaxed text-muted-foreground">
              {dataPath}
            </div>
            <div className="mt-3 flex flex-wrap items-center justify-between gap-3">
              <p className="max-w-[40ch] text-[11.5px] leading-relaxed text-muted-foreground">
                Clearing removes all stored daily totals and remote-IP
                breakdowns. Preferences and data cap are kept.
              </p>
              <AlertDialog open={clearOpen} onOpenChange={setClearOpen}>
                <AlertDialogTrigger asChild>
                  <Button
                    variant="destructive"
                    size="sm"
                    disabled={clearing}
                  >
                    <Trash2 className="size-3.5" />
                    {clearing ? "Clearing…" : "Clear all history…"}
                  </Button>
                </AlertDialogTrigger>
                <AlertDialogContent>
                  <AlertDialogHeader>
                    <AlertDialogTitle>
                      Clear all usage history?
                    </AlertDialogTitle>
                    <AlertDialogDescription>
                      This permanently deletes every stored daily total,
                      per-app total, and remote-IP breakdown. Your preferences
                      and data cap are kept. This cannot be undone.
                    </AlertDialogDescription>
                  </AlertDialogHeader>
                  <AlertDialogFooter>
                    <AlertDialogCancel>Cancel</AlertDialogCancel>
                    <AlertDialogAction onClick={() => void clearHistory()}>
                      Clear history
                    </AlertDialogAction>
                  </AlertDialogFooter>
                </AlertDialogContent>
              </AlertDialog>
            </div>
          </div>
        </Panel>

        <Panel
          eyebrow="About"
          title="About monnet"
          description="Cross-platform per-application network activity monitor."
        >
          <div className="p-4">
            <div className="space-y-2.5 text-[12px] text-muted-foreground">
              <div className="flex items-center justify-between gap-4">
                <span>Version</span>
                <span className="mono text-foreground">{version}</span>
              </div>
              <Separator />
              <div className="flex items-center justify-between gap-4">
                <span>Platform</span>
                <span className="mono text-foreground">{platform}</span>
              </div>
              <Separator />
              <div className="flex items-center justify-between gap-4">
                <span>License</span>
                <span className="mono text-foreground">MIT</span>
              </div>
              <Separator />
              <div className="flex items-center justify-between gap-4">
                <span>Source</span>
                <span className="mono truncate text-foreground">
                  github.com/nahom-network/monnet
                </span>
              </div>
            </div>
            <p className="mt-4 border-t border-border pt-3 text-[11.5px] leading-relaxed text-muted-foreground">
              Built with Go, Wails, React, Vite, Tailwind CSS and shadcn/ui.
              Data stays on this computer. Config:{" "}
              <span className="mono break-all text-[10.5px]">
                {configPath}
              </span>
            </p>
          </div>
        </Panel>
      </div>
    </div>
  )
}
