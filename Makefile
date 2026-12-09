VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
BUILD_DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -s -w -X bwsenv/cmd.Version=$(VERSION) -X bwsenv/cmd.Commit=$(COMMIT) -X bwsenv/cmd.Date=$(BUILD_DATE)
PREFIX ?= /usr/local
DESTDIR ?=

SHELL_SCRIPTS := install.sh $(wildcard scripts/*.sh)

.PHONY: build build-all clean install test test-race fmt fmt-check vet lint shellcheck compat verify run checksums notices release-prep

build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o bwsenv .

build-all: clean
	mkdir -p dist
	GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/bwsenv-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/bwsenv-darwin-arm64 .
	GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/bwsenv-linux-amd64 .
	GOOS=linux GOARCH=arm64 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/bwsenv-linux-arm64 .
	GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/bwsenv-windows-amd64.exe .

checksums:
	./scripts/release-checksums.sh dist

notices:
	./scripts/release-notices.sh dist/THIRD-PARTY-NOTICES.txt

release-prep: build-all
	$(MAKE) checksums notices
	./scripts/render-homebrew-formula.sh "$(VERSION)" dist/checksums.txt dist/bwsenv.rb

clean:
	rm -rf dist bwsenv bwsenv.exe

install: build
	install -d "$(DESTDIR)$(PREFIX)/bin"
	install -m 0755 bwsenv "$(DESTDIR)$(PREFIX)/bin/bwsenv"

test:
	go test ./...

test-race:
	go test -race ./...

fmt:
	gofmt -w .

fmt-check:
	test -z "$$(gofmt -l .)"

vet:
	go vet ./...

lint:
	golangci-lint run

shellcheck:
	shellcheck $(SHELL_SCRIPTS)

compat:
	./scripts/check-bws-compat.sh

verify: fmt-check vet test
	for script in $(SHELL_SCRIPTS); do bash -n "$$script" || exit; done
	./scripts/check-doc-links.sh
	./scripts/test-installer.sh
	./scripts/test-bws-compat.sh
	./scripts/test-homebrew-formula.sh
	./scripts/test-release-checksums.sh

run: build
	./bwsenv $(ARGS)
