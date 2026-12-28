import type { AppRowView, RemoteRowView } from "@/lib/api"
import { domainSummary, formatBytes, formatPercent, monogram, plural } from "@/lib/format"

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

export function AppColumnsHeader() {
  return (
    <div className="app-grid eyebrow border-b border-border px-4 py-2.5 text-muted-foreground">
      <span>#</span>
      <span>Application</span>
      <span className="app-col-topip">Top remote IP</span>
      <span className="app-col-share">Share</span>
      <span className="text-right">Download</span>
      <span className="text-right">Upload</span>
      <span className="text-right">Total</span>
    </div>
  )
}

export function AppRow({ app, rank }: { app: AppRowView; rank: number }) {
  return (
    <div className="app-grid border-b border-border px-4 py-3 transition-colors last:border-b-0 hover:bg-hover">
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
                {app.topIpDomains?.length
                  ? ` · ${domainSummary(app.topIpDomains)}`
                  : ""}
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
              title={
                app.topIpDomains?.length
                  ? `${app.topIpDomains.join(" · ")} · ${formatBytes(app.topIpBytes)}`
                  : formatBytes(app.topIpBytes)
              }
            >
              {app.topIpDomains?.length
                ? domainSummary(app.topIpDomains)
                : formatBytes(app.topIpBytes)}
            </div>
          </>
        ) : (
          <span className="text-[11px] text-smoke">Not attributed</span>
        )}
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
  return (
    <div className="remote-grid eyebrow border-b border-border px-4 py-2.5 text-muted-foreground">
      <span>#</span>
      <span>Remote IP / domain</span>
      <span className="remote-col-ports">Ports / protocol</span>
      <span className="remote-col-io text-right">Down / up</span>
      <span className="remote-col-share">Share</span>
      <span className="text-right">Total</span>
    </div>
  )
}

export function RemoteRow({ remote, rank }: { remote: RemoteRowView; rank: number }) {
  const extraApps = remote.apps.length > 1 ? ` +${remote.apps.length - 1}` : ""
  return (
    <div className="remote-grid border-b border-border px-4 py-3 transition-colors last:border-b-0 hover:bg-hover">
      <span className="mono text-[11px] leading-none text-muted-foreground">
        {String(rank).padStart(2, "0")}
      </span>
      <div className="min-w-0">
        <div className="flex min-w-0 items-baseline gap-2">
          <span
            className="mono shrink-0 text-[13px] font-medium leading-tight text-foreground"
            title={remote.ip}
          >
            {remote.ip}
          </span>
          {remote.domains?.length ? (
            <span
              className="mono min-w-0 truncate text-[10.5px] leading-none text-muted-foreground"
              title={remote.domains.join(" · ")}
            >
              {domainSummary(remote.domains)}
            </span>
          ) : null}
        </div>
        <div
          className="mt-1.5 truncate text-[11px] leading-none text-muted-foreground"
          title={remote.apps.join(", ")}
        >
          {remote.topApp ? `${remote.topApp}${extraApps}` : "Unattributed app"}
        </div>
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
        <div className="mt-1.5 truncate text-[10.5px] leading-none text-muted-foreground">
          {app.topIp ? (
            <>
              Top IP <span className="mono">{app.topIp}</span> ·{" "}
              {app.topIpDomains?.length ? (
                <span className="mono" title={app.topIpDomains.join(" · ")}>
                  {domainSummary(app.topIpDomains)}
                </span>
              ) : (
                formatBytes(app.topIpBytes)
              )}
            </>
          ) : (
            app.path || "No endpoint attribution"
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
        {remote.domains?.length ? (
          <div
            className="mono mt-1 truncate text-[10.5px] leading-none text-muted-foreground"
            title={remote.domains.join(" · ")}
          >
            {domainSummary(remote.domains)}
          </div>
        ) : null}
        <div className={remote.domains?.length ? "mt-2" : "mt-1.5"}>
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
