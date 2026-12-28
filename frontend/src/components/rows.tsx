import type { AppRowView, RemoteRowView } from "@/lib/api"
import { domainSummary, formatBytes, formatPercent, monogram, plural } from "@/lib/format"
import {
  ResizableHeaderCell,
  useResizableTable,
  type ResizableColumn,
} from "@/components/ResizableTable"

export const APP_COLUMNS: ResizableColumn[] = [
  { key: "app", label: "Application", defaultWeight: 2.6, minWidth: 150 },
  {
    key: "topIp",
    label: "Top remote IP",
    defaultWeight: 1.25,
    minWidth: 110,
    hiddenAtOrBelow: 1240,
  },
  { key: "domain", label: "Domain", defaultWeight: 1.5, minWidth: 120 },
  {
    key: "share",
    label: "Share",
    defaultWeight: 1.05,
    minWidth: 90,
    hiddenAtOrBelow: 1100,
  },
  {
    key: "download",
    label: "Download",
    defaultWeight: 0.85,
    minWidth: 70,
    align: "right",
  },
  {
    key: "upload",
    label: "Upload",
    defaultWeight: 0.85,
    minWidth: 70,
    align: "right",
  },
  {
    key: "total",
    label: "Total",
    defaultWeight: 0.85,
    minWidth: 70,
    align: "right",
  },
]

export const REMOTE_COLUMNS: ResizableColumn[] = [
  { key: "ip", label: "Remote IP", defaultWeight: 1.7, minWidth: 120 },
  { key: "domain", label: "Domain", defaultWeight: 1.9, minWidth: 120 },
  {
    key: "ports",
    label: "Ports / protocol",
    defaultWeight: 1.15,
    minWidth: 100,
    hiddenAtOrBelow: 1100,
  },
  {
    key: "io",
    label: "Down / up",
    defaultWeight: 1.0,
    minWidth: 90,
    align: "right",
    hiddenAtOrBelow: 1240,
  },
  {
    key: "share",
    label: "Share",
    defaultWeight: 0.95,
    minWidth: 80,
    hiddenAtOrBelow: 1100,
  },
  {
    key: "total",
    label: "Total",
    defaultWeight: 0.8,
    minWidth: 70,
    align: "right",
  },
]

function ShareBar({ share }: { share: number }) {
  return (
    <div className="flex min-w-0 items-center gap-2">
      <div className="h-1 min-w-0 flex-1 overflow-hidden rounded-full bg-border">
        <div
          className="h-full rounded-full bg-primary"
          style={{ width: `${Math.min(100, Math.max(0, share))}%` }}
        />
      </div>
      <span className="mono w-10 shrink-0 text-right text-[10px] leading-none text-muted-foreground">
        {formatPercent(share)}
      </span>
    </div>
  )
}

function DomainCell({ domains }: { domains?: string[] | null }) {
  if (!domains || domains.length === 0) {
    return <span className="text-[11px] text-smoke">—</span>
  }
  return (
    <div
      className="mono min-w-0 truncate text-[11px] leading-tight text-foreground"
      title={domains.join(" · ")}
    >
      {domainSummary(domains)}
    </div>
  )
}

export function AppColumnsHeader() {
  const { gridTemplateColumns } = useResizableTable()
  return (
    <div
      className="app-grid eyebrow border-b border-border px-4 py-2.5 text-muted-foreground"
      data-resizable-grid
      style={{ gridTemplateColumns }}
    >
      <span>#</span>
      <ResizableHeaderCell columnKey="app">Application</ResizableHeaderCell>
      <ResizableHeaderCell columnKey="topIp" className="app-col-topip">
        Top remote IP
      </ResizableHeaderCell>
      <ResizableHeaderCell columnKey="domain" className="app-col-domain">
        Domain
      </ResizableHeaderCell>
      <ResizableHeaderCell columnKey="share" className="app-col-share">
        Share
      </ResizableHeaderCell>
      <ResizableHeaderCell columnKey="download">Download</ResizableHeaderCell>
      <ResizableHeaderCell columnKey="upload">Upload</ResizableHeaderCell>
      <ResizableHeaderCell columnKey="total">Total</ResizableHeaderCell>
    </div>
  )
}

export function AppRow({ app, rank }: { app: AppRowView; rank: number }) {
  const { gridTemplateColumns } = useResizableTable()
  return (
    <div
      className="app-grid border-b border-border px-4 py-3 transition-colors last:border-b-0 hover:bg-hover"
      data-resizable-grid
      style={{ gridTemplateColumns }}
    >
      <span className="mono text-[11px] leading-none text-muted-foreground">
        {String(rank).padStart(2, "0")}
      </span>
      <div className="flex min-w-0 items-center gap-3">
        <div className="flex size-8 shrink-0 items-center justify-center rounded-md border border-border bg-well text-[12px] font-medium leading-none text-foreground">
          {monogram(app.app)}
        </div>
        <div className="min-w-0">
          <div className="truncate text-[13px] font-medium leading-tight text-foreground">
            {app.app}
          </div>
          <div className="mt-1 flex min-w-0 items-center gap-1.5 text-[10.5px] leading-none text-muted-foreground">
            <span className="mono min-w-0 truncate" title={app.path}>
              {app.path || "Executable path unavailable"}
            </span>
            {app.topIp ? (
              <span
                className="app-topip-inline mono min-w-0 truncate text-smoke"
                title={
                  app.topIpDomains?.length
                    ? `${app.topIp} · ${app.topIpDomains.join(" · ")}`
                    : app.topIp
                }
              >
                · {app.topIp}
              </span>
            ) : null}
          </div>
        </div>
      </div>
      <div className="app-col-topip min-w-0">
        {app.topIp ? (
          <>
            <div
              className="mono truncate text-[12px] leading-tight text-foreground"
              title={app.topIp}
            >
              {app.topIp}
            </div>
            <div
              className="mono mt-1 truncate text-[10px] leading-none text-muted-foreground"
              title={formatBytes(app.topIpBytes)}
            >
              {formatBytes(app.topIpBytes)}
            </div>
          </>
        ) : (
          <span className="text-[11px] text-smoke">Not attributed</span>
        )}
      </div>
      <div className="app-col-domain min-w-0">
        <DomainCell domains={app.topIpDomains} />
      </div>
      <div className="app-col-share min-w-0">
        <ShareBar share={app.share} />
      </div>
      <div className="mono text-right text-[11px] leading-none text-muted-foreground">
        {formatBytes(app.rxBytes)}
      </div>
      <div className="mono text-right text-[11px] leading-none text-muted-foreground">
        {formatBytes(app.txBytes)}
      </div>
      <div className="mono text-right text-[12px] font-medium leading-none text-foreground">
        {formatBytes(app.total)}
      </div>
    </div>
  )
}

export function RemoteColumnsHeader() {
  const { gridTemplateColumns } = useResizableTable()
  return (
    <div
      className="remote-grid eyebrow border-b border-border px-4 py-2.5 text-muted-foreground"
      data-resizable-grid
      style={{ gridTemplateColumns }}
    >
      <span>#</span>
      <ResizableHeaderCell columnKey="ip">Remote IP</ResizableHeaderCell>
      <ResizableHeaderCell columnKey="domain" className="remote-col-domain">
        Domain
      </ResizableHeaderCell>
      <ResizableHeaderCell columnKey="ports" className="remote-col-ports">
        Ports / protocol
      </ResizableHeaderCell>
      <ResizableHeaderCell columnKey="io" className="remote-col-io">
        Down / up
      </ResizableHeaderCell>
      <ResizableHeaderCell columnKey="share" className="remote-col-share">
        Share
      </ResizableHeaderCell>
      <ResizableHeaderCell columnKey="total">Total</ResizableHeaderCell>
    </div>
  )
}

export function RemoteRow({ remote, rank }: { remote: RemoteRowView; rank: number }) {
  const { gridTemplateColumns } = useResizableTable()
  const extraApps = remote.apps.length > 1 ? ` +${remote.apps.length - 1}` : ""
  return (
    <div
      className="remote-grid border-b border-border px-4 py-3 transition-colors last:border-b-0 hover:bg-hover"
      data-resizable-grid
      style={{ gridTemplateColumns }}
    >
      <span className="mono text-[11px] leading-none text-muted-foreground">
        {String(rank).padStart(2, "0")}
      </span>
      <div className="min-w-0">
        <div
          className="mono truncate text-[13px] font-medium leading-tight text-foreground"
          title={remote.ip}
        >
          {remote.ip}
        </div>
        <div
          className="mt-1.5 truncate text-[11px] leading-none text-muted-foreground"
          title={remote.apps.join(", ")}
        >
          {remote.topApp ? `${remote.topApp}${extraApps}` : "Unattributed app"}
        </div>
      </div>
      <div className="remote-col-domain min-w-0">
        <DomainCell domains={remote.domains} />
      </div>
      <div className="remote-col-ports flex min-w-0 flex-wrap gap-1">
        {remote.ports.length === 0 ? (
          <span className="text-[11px] text-smoke">—</span>
        ) : (
          <>
            {remote.ports.slice(0, 2).map((port) => (
              <span
                key={port}
                className="mono inline-flex h-4.5 items-center rounded-sm border border-border bg-well px-1.5 text-[9.5px] leading-none text-muted-foreground"
              >
                {port}
              </span>
            ))}
            {remote.ports.length > 2 ? (
              <span className="mono inline-flex h-4.5 items-center px-0.5 text-[9.5px] text-smoke">
                +{remote.ports.length - 2}
              </span>
            ) : null}
          </>
        )}
      </div>
      <div className="remote-col-io mono text-right text-[10px] leading-relaxed text-muted-foreground">
        <div>↓ {formatBytes(remote.rxBytes)}</div>
        <div>↑ {formatBytes(remote.txBytes)}</div>
      </div>
      <div className="remote-col-share min-w-0">
        <ShareBar share={remote.share} />
      </div>
      <div className="mono text-right text-[12px] font-medium leading-none text-foreground">
        {formatBytes(remote.total)}
      </div>
    </div>
  )
}

export function AppMiniRow({ app, rank }: { app: AppRowView; rank: number }) {
  return (
    <div className="flex items-center gap-3 border-b border-border px-4 py-3 transition-colors last:border-b-0 hover:bg-hover">
      <span className="mono w-5 shrink-0 text-[11px] leading-none text-muted-foreground">
        {String(rank).padStart(2, "0")}
      </span>
      <div className="flex size-8 shrink-0 items-center justify-center rounded-md border border-border bg-well text-[12px] font-medium leading-none text-foreground">
        {monogram(app.app)}
      </div>
      <div className="min-w-0 flex-1">
        <div className="flex items-baseline justify-between gap-3">
          <span className="truncate text-[13px] font-medium leading-tight text-foreground">
            {app.app}
          </span>
          <span className="mono shrink-0 text-[12px] leading-none text-foreground">
            {formatBytes(app.total)}
          </span>
        </div>
        <div className="mt-1.5">
          <ShareBar share={app.share} />
        </div>
        <div className="mt-1.5 min-w-0 truncate text-[10.5px] leading-none text-muted-foreground">
          {app.topIp ? (
            <>
              <span>
                Top IP <span className="mono">{app.topIp}</span> ·{" "}
                {formatBytes(app.topIpBytes)}
              </span>
              <span className="text-smoke"> · </span>
              <span>Domain </span>
              {app.topIpDomains?.length ? (
                <span
                  className="mono truncate text-foreground"
                  title={app.topIpDomains.join(" · ")}
                >
                  {domainSummary(app.topIpDomains)}
                </span>
              ) : (
                <span className="mono text-smoke">—</span>
              )}
            </>
          ) : (
            <span className="truncate">{app.path || "No endpoint attribution"}</span>
          )}
        </div>
      </div>
    </div>
  )
}

export function RemoteMiniRow({
  remote,
  rank,
}: {
  remote: RemoteRowView
  rank: number
}) {
  return (
    <div className="flex items-center gap-3 border-b border-border px-4 py-3 transition-colors last:border-b-0 hover:bg-hover">
      <span className="mono w-5 shrink-0 text-[11px] leading-none text-muted-foreground">
        {String(rank).padStart(2, "0")}
      </span>
      <div className="min-w-0 flex-1">
        <div className="flex items-baseline justify-between gap-3">
          <span
            className="mono truncate text-[13px] font-medium leading-tight text-foreground"
            title={remote.ip}
          >
            {remote.ip}
          </span>
          <span className="mono shrink-0 text-[12px] leading-none text-foreground">
            {formatBytes(remote.total)}
          </span>
        </div>
        <div
          className="mt-1 truncate text-[10.5px] leading-none text-muted-foreground"
          title={remote.domains?.length ? remote.domains.join(" · ") : undefined}
        >
          Domain{" "}
          {remote.domains?.length ? (
            <span className="mono text-foreground">
              {domainSummary(remote.domains)}
            </span>
          ) : (
            <span className="mono text-smoke">—</span>
          )}
        </div>
        <div className="mt-2">
          <ShareBar share={remote.share} />
        </div>
        <div className="mt-1.5 flex min-w-0 items-center gap-1.5 truncate text-[10.5px] leading-none text-muted-foreground">
          <span className="truncate">{remote.topApp || "Unattributed app"}</span>
          {remote.ports.length > 0 ? (
            <span className="mono shrink-0 text-smoke">
              · {remote.ports.slice(0, 2).join(" ")}
              {remote.ports.length > 2
                ? ` +${remote.ports.length - 2}`
                : ""}
            </span>
          ) : null}
          {remote.apps.length > 1 ? (
            <span className="shrink-0 text-smoke">
              · {remote.apps.length} {plural(remote.apps.length, "app", "apps")}
            </span>
          ) : null}
        </div>
      </div>
    </div>
  )
}
