import {
  CalendarDays,
  CalendarRange,
  Globe2,
  LayoutDashboard,
  Settings2,
  type LucideIcon,
} from "lucide-react"

import { BrandMark, StatusPill } from "@/components/brand"
import type { StatusView } from "@/lib/api"
import type { PageID } from "@/lib/nav"
import { cn } from "@/lib/utils"

const NAV_GROUPS: {
  label: string
  items: { id: PageID; label: string; icon: LucideIcon }[]
}[] = [
  {
    label: "Monitor",
    items: [
      { id: "overview", label: "Overview", icon: LayoutDashboard },
      { id: "daily", label: "Daily report", icon: CalendarDays },
      { id: "monthly", label: "Monthly usage", icon: CalendarRange },
      { id: "remotes", label: "Remote IPs", icon: Globe2 },
    ],
  },
  {
    label: "System",
    items: [{ id: "settings", label: "Settings", icon: Settings2 }],
  },
]

export function Sidebar({
  version,
  status,
  page,
  onNavigate,
}: {
  version: string
  status: StatusView
  page: PageID
  onNavigate: (page: PageID) => void
}) {
  return (
    <aside className="flex h-full w-[232px] shrink-0 flex-col border-r border-sidebar-border bg-sidebar">
      <div className="flex h-[68px] shrink-0 items-center gap-2.5 px-5">
        <BrandMark className="size-7" />
        <span className="text-[18px] font-[500] leading-none tracking-[-0.035em] text-foreground">
          monnet
        </span>
      </div>

      <div className="min-h-0 flex-1 overflow-y-auto px-3 pb-2 pt-1">
        {NAV_GROUPS.map((group, groupIndex) => (
          <nav
            key={group.label}
            aria-label={group.label}
            className={cn("flex flex-col gap-0.5", groupIndex > 0 && "mt-6")}
          >
            <div className="eyebrow px-2.5 pb-1.5 text-[10px] text-smoke">
              {group.label}
            </div>
            {group.items.map((item) => {
              const Icon = item.icon
              const active = page === item.id
              return (
                <button
                  key={item.id}
                  type="button"
                  aria-current={active ? "page" : undefined}
                  onClick={() => onNavigate(item.id)}
                  className={cn(
                    "flex h-9 w-full items-center gap-2.5 rounded-md px-2.5 text-left text-[13px] font-medium outline-none transition-colors focus-visible:ring-2 focus-visible:ring-ring/60",
                    active
                      ? "bg-primary text-primary-foreground"
                      : "text-muted-foreground hover:bg-hover hover:text-foreground",
                  )}
                >
                  <Icon className="size-4 shrink-0" strokeWidth={1.75} />
                  <span className="truncate">{item.label}</span>
                </button>
              )
            })}
          </nav>
        ))}
      </div>

      <div className="shrink-0 border-t border-sidebar-border p-3">
        <div className="rounded-md border border-border bg-well p-3">
          <div className="flex items-center justify-between gap-2">
            <span className="eyebrow text-[10px] text-muted-foreground">
              Collector
            </span>
            <StatusPill
              status={status}
              compact
              className="h-5 px-2 text-[10px]"
            />
          </div>
          <div className="mt-2.5 truncate text-[12px] font-medium leading-none text-foreground">
            {status.shortMode}
          </div>
          <p className="mt-2 line-clamp-4 text-[11px] leading-relaxed text-muted-foreground">
            {status.note}
          </p>
        </div>
        <div className="mt-3 flex items-center justify-between px-1 font-mono text-[9.5px] uppercase leading-none tracking-[0.08em] text-muted-foreground">
          <span>v{version}</span>
          <span>Local-only</span>
        </div>
      </div>
    </aside>
  )
}
