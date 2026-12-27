/*
 * Minimal kernel type definitions for compiling NetPulse's eBPF program in
 * environments without /sys/kernel/btf/vmlinux (for example containers).
 *
 * Field names and types match the kernel's BTF so CO-RE relocations work at
 * load time; CO-RE replaces the offsets baked in from this header with the
 * running kernel's real offsets. scripts/gen-ebpf.sh prefers a full vmlinux.h
 * dumped from the host's BTF when one is available.
 */
#ifndef __VMLINUX_H__
#define __VMLINUX_H__

typedef unsigned char __u8;
typedef signed char __s8;
typedef unsigned short __u16;
typedef signed short __s16;
typedef unsigned int __u32;
typedef signed int __s32;
typedef unsigned long long __u64;
typedef signed long long __s64;
typedef __u16 __be16;
typedef __u32 __be32;
typedef __u64 __be64;
typedef __u32 __wsum;

enum bpf_map_type {
	BPF_MAP_TYPE_UNSPEC = 0,
	BPF_MAP_TYPE_HASH = 1,
	BPF_MAP_TYPE_ARRAY = 2,
	BPF_MAP_TYPE_PERCPU_HASH = 5,
	BPF_MAP_TYPE_PERCPU_ARRAY = 6,
	BPF_MAP_TYPE_LRU_HASH = 9,
	BPF_MAP_TYPE_LRU_PERCPU_HASH = 10,
};

#define BPF_ANY 0
#define BPF_NOEXIST 1
#define BPF_EXIST 2

struct pt_regs {
	unsigned long r15;
	unsigned long r14;
	unsigned long r13;
	unsigned long r12;
	unsigned long bp;
	unsigned long bx;
	unsigned long r11;
	unsigned long r10;
	unsigned long r9;
	unsigned long r8;
	unsigned long ax;
	unsigned long cx;
	unsigned long dx;
	unsigned long si;
	unsigned long di;
	unsigned long orig_ax;
	unsigned long ip;
	unsigned long cs;
	unsigned long flags;
	unsigned long sp;
	unsigned long ss;
};

struct in6_addr {
	union {
		__u8 u6_addr8[16];
		__be16 u6_addr16[8];
		__be32 u6_addr32[4];
	} in6_u;
};

struct sock_common {
	union {
		struct {
			__be32 skc_daddr;
			__be32 skc_rcv_saddr;
		};
	};
	unsigned short skc_family;
	unsigned short skc_state;
	unsigned char skc_reuse;
	unsigned char skc_reuseport;
	int skc_bound_dev_if;
	union {
		struct in6_addr skc_v6_daddr;
		struct in6_addr skc_v6_rcv_saddr;
	};
	__be16 skc_dport;
	__u16 skc_num;
};

struct sock {
	struct sock_common __sk_common;
};

#endif /* __VMLINUX_H__ */
