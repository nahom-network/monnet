#!/usr/bin/env bash
# Regenerate the checked-in eBPF Go loader and object files.
# Requires: clang, bpftool, libbpf headers, and a kernel with BTF at
# /sys/kernel/btf/vmlinux. Normal builds do NOT run this script.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

BPFTOOL="${BPFTOOL:-bpftool}"
if ! command -v "$BPFTOOL" >/dev/null 2>&1; then
  if [ -x /usr/sbin/bpftool ]; then
    BPFTOOL=/usr/sbin/bpftool
  else
    echo "bpftool not found; install bpftool (or set BPFTOOL)" >&2
    exit 1
  fi
fi

VMLINUX="internal/collector/bpf/vmlinux.h"
cleanup() { rm -f "$VMLINUX"; }
trap cleanup EXIT

if [ -r /sys/kernel/btf/vmlinux ]; then
  "$BPFTOOL" btf dump file /sys/kernel/btf/vmlinux format c > "$VMLINUX"
else
  echo "Host BTF not available; compiling against internal/collector/bpf/vmlinux_min.h" >&2
  cp internal/collector/bpf/vmlinux_min.h "$VMLINUX"
fi
(
  cd internal/collector
  go run github.com/cilium/ebpf/cmd/bpf2go \
    -cc clang -target amd64 -go-package collector -output-dir . \
    -cflags "-O2 -g -Wall -Werror -I bpf" \
    traffic bpf/traffic.bpf.c
)
echo "Generated eBPF bindings in internal/collector/traffic_*"
