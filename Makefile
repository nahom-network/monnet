SHELL := /bin/bash
BINARY ?= monnet
VERSION ?= 0.3.0
WAILS_TAGS ?= webkit2_41
LDFLAGS := -s -w \
	-X github.com/nahom-network/monnet/internal/version.Version=$(VERSION) \
	-X github.com/nahom-network/monnet/internal/version.Commit=local \
	-X github.com/nahom-network/monnet/internal/version.Date=$(shell date -u +%Y-%m-%d)

.PHONY: frontend build wails-build run dev bindings test race vet fmt eBPF clean

frontend:
	pnpm --dir frontend install --frozen-lockfile
	pnpm --dir frontend build

build: frontend
	CGO_ENABLED=1 go build -tags "desktop,production,$(WAILS_TAGS)" -trimpath \
		-ldflags "$(LDFLAGS)" -o bin/$(BINARY) .

wails-build: frontend
	wails build -s -skipbindings -tags "$(WAILS_TAGS)" -ldflags "$(LDFLAGS)"

run: frontend
	CGO_ENABLED=1 go run -tags "desktop,production,$(WAILS_TAGS)" . --data-dir /tmp/monnet-dev

dev:
	wails dev -tags "$(WAILS_TAGS)"

bindings: frontend
	wails generate module

test:
	go test ./...

race:
	go test -race ./internal/collector ./internal/config ./internal/format \
		./internal/model ./internal/report ./internal/service ./internal/store \
		./internal/desktop ./internal/hostnames

vet:
	go vet ./...

fmt:
	gofmt -w main.go already_*.go internal

# Regenerate checked-in eBPF bindings. Needs clang, bpftool and libbpf headers.
eBPF:
	./scripts/gen-ebpf.sh

clean:
	rm -rf bin build/bin
