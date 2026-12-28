import type { StatusView } from "@/lib/api"

export function remoteEmptyBody(
  status: StatusView,
  variant: "overview" | "monthly" | "remotes",
): string {
  if (status.limited || status.error) {
    if (variant === "remotes") {
      return "Per-remote-IP attribution needs the per-app collector. monnet is currently using system-wide interface counters, so remote IPs cannot be identified."
    }
    if (variant === "monthly") {
      return "Per-remote-IP attribution needs the per-app collector. monnet is currently using system-wide interface counters."
    }
    return "Per-remote-IP attribution needs the per-app collector. monnet is currently using system-wide interface counters, so it can show app totals only as System (unattributed)."
  }
  if (status.mode.includes("remote IPs not attributed")) {
    if (variant === "remotes") {
      return "The macOS nettop collector reports per-app totals but does not expose stable remote peers. Windows ETW and Linux eBPF collectors provide per-IP attribution."
    }
    return "The macOS nettop collector reports per-app totals but does not expose stable remote peers. Use Windows ETW or Linux eBPF for per-IP attribution."
  }
  if (variant === "monthly") {
    return "No remote endpoints were recorded for this month. Per-IP attribution requires the per-app collector and some attributed traffic."
  }
  if (variant === "overview") {
    return "Browse or stream something and the remote endpoints that carried your traffic will appear here."
  }
  return "Browse or stream something and the remote endpoints that carried your traffic will appear here. Loopback and local-only traffic may also stay unattributed."
}
