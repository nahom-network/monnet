.PHONY: build run test race vet fmt eBPF clean

BINARY ?= netpulse
VERSION ?= 0.1.0

build:
	CGO_ENABLED=1 go build -trimpath -ldflags "-s -w -X github.com/nahom-network/netpulse/internal/version.Version=$(VERSION)" -o bin/$(BINARY) ./cmd/netpulse

run:
	CGO_ENABLED=1 go run ./cmd/netpulse

test:
	go test ./...

race:
	go test -race ./internal/collector ./internal/config ./internal/format ./internal/model ./internal/report ./internal/service ./internal/store

vet:
	go vet ./...

fmt:
	gofmt -w cmd internal

# Regenerate checked-in eBPF bindings. Needs clang, bpftool and libbpf headers.
eBPF:
	./scripts/gen-ebpf.sh

clean:
	rm -rf bin dist
