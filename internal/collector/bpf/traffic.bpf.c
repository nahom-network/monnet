// SPDX-License-Identifier: MIT
//
// NetPulse Linux traffic accounting program.
//
// Entry kretprobes capture the remote endpoint from the socket and stash it in
// pending_flow keyed by pid_tgid. Return kretprobes add the returned byte count
// to rx_flows/tx_flows keyed by (pid_tgid, remote address, port, family).
// Per-CPU LRU maps keep the hot path free of atomic operations; userspace sums
// the per-CPU slots on each poll.
//
// Only compiled by scripts/gen-ebpf.sh; generated Go and BPF objects are
// checked in so release builds do not need clang or kernel headers.

#include "vmlinux.h"
#include <bpf/bpf_helpers.h>
#include <bpf/bpf_tracing.h>
#include <bpf/bpf_core_read.h>

#define NETPULSE_AF_INET 2
#define NETPULSE_AF_INET6 10
#define MAX_PENDING 8192
#define MAX_FLOWS 32768

struct flow_info {
	__u32 addr[4];
	__u16 port;
	__u16 family;
};

struct flow_key {
	__u64 pid_tgid;
	__u32 addr[4];
	__u16 port;
	__u16 family;
	__u16 proto;
	__u16 pad;
};

struct {
	__uint(type, BPF_MAP_TYPE_HASH);
	__uint(max_entries, MAX_PENDING);
	__type(key, __u64);
	__type(value, struct flow_info);
} pending_flow SEC(".maps");

struct {
	__uint(type, BPF_MAP_TYPE_LRU_PERCPU_HASH);
	__uint(max_entries, MAX_FLOWS);
	__type(key, struct flow_key);
	__type(value, __u64);
} rx_flows SEC(".maps");

struct {
	__uint(type, BPF_MAP_TYPE_LRU_PERCPU_HASH);
	__uint(max_entries, MAX_FLOWS);
	__type(key, struct flow_key);
	__type(value, __u64);
} tx_flows SEC(".maps");

static __always_inline int capture_flow(struct pt_regs *ctx)
{
	struct sock *sk = (struct sock *)PT_REGS_PARM1(ctx);
	if (!sk)
		return 0;

	__u64 pid_tgid = bpf_get_current_pid_tgid();
	struct flow_info info = {};
	__u16 family = BPF_CORE_READ(sk, __sk_common.skc_family);

	if (family == NETPULSE_AF_INET) {
		info.family = NETPULSE_AF_INET;
		info.addr[0] = BPF_CORE_READ(sk, __sk_common.skc_daddr);
		info.port = BPF_CORE_READ(sk, __sk_common.skc_dport);
	} else if (family == NETPULSE_AF_INET6) {
		info.family = NETPULSE_AF_INET6;
		BPF_CORE_READ_INTO(&info.addr, sk, __sk_common.skc_v6_daddr);
		info.port = BPF_CORE_READ(sk, __sk_common.skc_dport);
	}

	bpf_map_update_elem(&pending_flow, &pid_tgid, &info, BPF_ANY);
	return 0;
}

#define ENTRY_PROG(fn) \
	SEC("kprobe/" #fn) \
	int entry_##fn(struct pt_regs *ctx) \
	{ \
		return capture_flow(ctx); \
	}

ENTRY_PROG(tcp_sendmsg)
ENTRY_PROG(tcp_recvmsg)
ENTRY_PROG(udp_sendmsg)
ENTRY_PROG(udp_recvmsg)

#define RETURN_PROG(fn, traffic_map, ip_proto) \
	SEC("kretprobe/" #fn) \
	int ret_##fn(struct pt_regs *ctx) \
	{ \
		__u64 pid_tgid = bpf_get_current_pid_tgid(); \
		int ret = (int)PT_REGS_RC(ctx); \
		if (ret <= 0) { \
			bpf_map_delete_elem(&pending_flow, &pid_tgid); \
			return 0; \
		} \
		struct flow_info *info = bpf_map_lookup_elem(&pending_flow, &pid_tgid); \
		struct flow_key key = {}; \
		key.pid_tgid = pid_tgid; \
		key.proto = ip_proto; \
		if (info) { \
			key.addr[0] = info->addr[0]; \
			key.addr[1] = info->addr[1]; \
			key.addr[2] = info->addr[2]; \
			key.addr[3] = info->addr[3]; \
			key.port = info->port; \
			key.family = info->family; \
			bpf_map_delete_elem(&pending_flow, &pid_tgid); \
		} \
		__u64 bytes = (__u64)ret; \
		__u64 *val = bpf_map_lookup_elem(&traffic_map, &key); \
		if (val) { \
			*val += bytes; \
		} else { \
			bpf_map_update_elem(&traffic_map, &key, &bytes, BPF_ANY); \
		} \
		return 0; \
	}

RETURN_PROG(tcp_sendmsg, tx_flows, 6)
RETURN_PROG(tcp_recvmsg, rx_flows, 6)
RETURN_PROG(udp_sendmsg, tx_flows, 17)
RETURN_PROG(udp_recvmsg, rx_flows, 17)

char LICENSE[] SEC("license") = "GPL";
