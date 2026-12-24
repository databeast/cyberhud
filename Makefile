BINARY    := cyberhudd
CTL       := cyberhudctl
WEB       := cyberhudweb
CMD       := ./cmd/$(BINARY)
CTLCMD    := ./cmd/$(CTL)
WEBCMD    := ./cmd/$(WEB)
PREFIX    ?= /usr
BINDIR    ?= $(PREFIX)/bin
SVCDIR    ?= /lib/systemd/system

PKGNAME      ?= cyberhud
# VERSION is the release tag on HEAD without its "v". An untagged build leaves
# it empty, and the binaries report "dev". `make VERSION=x.y.z` overrides it.
VERSION      ?= $(shell git describe --tags --exact-match --match 'v*' 2>/dev/null | sed 's/^v//')
RELEASE      ?= 1
ARCH         ?= $(GOARCH_PI)
MAINTAINER   ?= CyberHUD Maintainers
DESCRIPTION  ?= CyberHUD daemon and CLI for Raspberry Pi GPIO, STEMMA/QWIIC, and display control
URL          ?= https://github.com/databeast/cyberhud
DEB_MAINTAINER ?= CyberHUD Maintainers <conrad@1211.net>
DEB_VERSION    ?= $(VERSION)-$(RELEASE)

DISTDIR      ?= dist
FONT_PKG      := ./display/surface/fonts/...
# fontgen and gen-icons fetch their pinned sources into this cache
# (buildtools/internal/fetch.CacheDir).
CACHE_DIR     := .cache

# Default cross-compile target: Raspberry Pi (64-bit)
GOOS_PI   := linux
GOARCH_PI := arm64
SUDO      ?= sudo
PROFILE   ?=
DAEMON_FLAGS ?=

# Every go build of a shipped binary uses these flags, so all of them carry
# the version.
LDFLAGS   := -s -w -X github.com/databeast/cyberhud/internal/version.Version=$(VERSION)
GOBUILD    = go build -trimpath -ldflags "$(LDFLAGS)"

.PHONY: all build build-pi print-version install test race check-binary actionlint mutate mutate-pkgs vet generate clean clean-fonts clean-icons \
        run run-headless run-profile list-panels profile-cpu profile-flame \
        install-service install-web-service install-process-names uninstall service-status \
        prepare-debian deb \
        collect-snapshots generate-gallery docs-preview snapshots gifs sizzle-reel \
        website-install website-build website-dev website-preview \
        website-test website-test-e2e website-test-a11y website-test-visual website-clean

# --- Primary targets ---

all: vet test build

build: generate
	$(GOBUILD) -o $(BINARY) $(CMD)
	$(GOBUILD) -o $(CTL) $(CTLCMD)
	$(GOBUILD) -o $(WEB) $(WEBCMD)

# debian/rules builds through this target too, setting GOARCH_PI to the
# package architecture.
build-pi: generate
	GOOS=$(GOOS_PI) GOARCH=$(GOARCH_PI) $(GOBUILD) -o $(BINARY) $(CMD)
	GOOS=$(GOOS_PI) GOARCH=$(GOARCH_PI) $(GOBUILD) -o $(CTL) $(CTLCMD)
	GOOS=$(GOOS_PI) GOARCH=$(GOARCH_PI) $(GOBUILD) -o $(WEB) $(WEBCMD)

print-version:
	@echo $(VERSION)

# --- Code generation ---

generate:
	go generate $(FONT_PKG)

# --- Quality ---

vet: generate
	go vet ./...

test: generate
	go test -v -race ./...

race: generate
	CGO_ENABLED=1 go test -race ./...

# Fails if test-only code reached the daemon binary: anything from
# internal/testkit, or a fake or scripted-story constructor. The release build
# strips symbols, so this builds its own unstripped copy.
CHECK_BINARY_SYMBOLS := internal/testkit|NewFake|NewStory
check-binary: generate
	@tmp=$$(mktemp -d) && trap 'rm -rf "$$tmp"' EXIT && \
	go build -o "$$tmp/$(BINARY)" $(CMD) && \
	if go tool nm "$$tmp/$(BINARY)" | grep -E '$(CHECK_BINARY_SYMBOLS)'; then \
		echo "check-binary: test-only symbols in $(BINARY)" >&2; exit 1; \
	else echo "check-binary: $(BINARY) has no test-only symbols"; fi

ACTIONLINT_VERSION := v1.7.12
actionlint:
	go run github.com/rhysd/actionlint/cmd/actionlint@$(ACTIONLINT_VERSION)

# Mutation testing (gremlins, pinned via the go.mod tool directive).
# Defaults to the core pipeline: every package under display, runtime and
# hardware except those matching MUTATE_EXCLUDE (display modes, panels, the
# frozen drivers, hardware I/O and the runtime UI), so a new core package is
# included without editing this file. Override with PKG, one or more
# directories: `make mutate PKG=./display/style`.
MUTATE_EXCLUDE := /displaymodes(/|$$)|/hardware/panels(/|$$)|/hardware/driver/|/hardware/gpio(/|$$)|/hardware/input(/|$$)|/runtime/ui(/|$$)
MUTATE_LIST     = go list -f '{{.Dir}}' ./display/... ./runtime/... ./hardware/... | grep -Ev '$(MUTATE_EXCLUDE)'
PKG ?=
mutate: generate
	@pkgs="$(PKG)"; \
	if [ -z "$$pkgs" ]; then pkgs=$$($(MUTATE_LIST)); fi; \
	for p in $$pkgs; do \
		echo "=== gremlins $$p"; \
		go tool gremlins unleash $$p || exit 1; \
	done

# The packages `make mutate` scans by default.
mutate-pkgs:
	@$(MUTATE_LIST)

# --- Install / Uninstall ---

install: build
	install -Dm755 $(BINARY) $(DESTDIR)$(BINDIR)/$(BINARY)
	install -Dm755 $(CTL) $(DESTDIR)$(BINDIR)/$(CTL)
	install -Dm755 $(WEB) $(DESTDIR)$(BINDIR)/$(WEB)

install-service:
	install -Dm644 systemd/$(BINARY).service $(DESTDIR)$(SVCDIR)/$(BINARY).service
	install -Dm644 polkit/50-cyberhud-power.rules $(DESTDIR)/etc/polkit-1/rules.d/50-cyberhud-power.rules
	install -Dm644 polkit/50-cyberhud-services.rules $(DESTDIR)/etc/polkit-1/rules.d/50-cyberhud-services.rules
	install -Dm644 dbus/cyberhud-bluetooth-control.conf $(DESTDIR)/etc/dbus-1/system.d/cyberhud-bluetooth.conf
	systemctl reload dbus.service || true
	systemctl daemon-reload
	systemctl enable --now $(BINARY).service

# Optional: enable the web control UI. Not part of the default install — the web
# UI has no authentication, so enabling it is a deliberate opt-in.
install-web-service:
	install -Dm644 systemd/$(WEB).service $(DESTDIR)$(SVCDIR)/$(WEB).service
	systemctl daemon-reload
	systemctl enable --now $(WEB).service

# Optional: let the servicemon display mode name the process holding each port.
# This grants the daemon CAP_SYS_PTRACE, so it is a deliberate opt-in.
install-process-names:
	install -Dm644 systemd/$(BINARY)-ptrace.conf $(DESTDIR)/etc/systemd/system/$(BINARY).service.d/50-cyberhud-ptrace.conf
	systemctl daemon-reload
	systemctl restart $(BINARY).service

uninstall:
	systemctl disable --now $(BINARY).service || true
	systemctl disable --now $(WEB).service || true
	rm -f $(DESTDIR)$(BINDIR)/$(BINARY)
	rm -f $(DESTDIR)$(BINDIR)/$(CTL)
	rm -f $(DESTDIR)$(BINDIR)/$(WEB)
	rm -f $(DESTDIR)$(SVCDIR)/$(BINARY).service
	rm -f $(DESTDIR)$(SVCDIR)/$(WEB).service
	rm -f $(DESTDIR)/etc/systemd/system/$(BINARY).service.d/50-cyberhud-ptrace.conf
	rm -f $(DESTDIR)/etc/polkit-1/rules.d/50-cyberhud-power.rules
	rm -f $(DESTDIR)/etc/polkit-1/rules.d/50-cyberhud-services.rules
	rm -f $(DESTDIR)/etc/dbus-1/system.d/cyberhud-bluetooth.conf
	systemctl daemon-reload

# --- Run ---

run: build
	$(SUDO) ./$(BINARY) $(DAEMON_FLAGS)

run-headless: build
	$(SUDO) ./$(BINARY) -nodisplay $(DAEMON_FLAGS)

run-profile: build
	$(SUDO) ./$(BINARY) -panel="$(PROFILE)" $(DAEMON_FLAGS)

list-panels:
	go run $(CTLCMD) list-panels

# --- CPU profiling ---

# Collects CPU profiles from a running cyberhudd over CPUPROF_DURATION and
# merges them into one profile. Run it on the machine the daemon runs on, with
# the daemon started under -pprof (DAEMON_FLAGS=-pprof=127.0.0.1:6060). Each
# run writes slices, cpu.csv and merged.pb.gz into its own dated directory.
CPUPROF_ADDR     ?= 127.0.0.1:6060
CPUPROF_DURATION ?= 1h
CPUPROF_SLICE    ?= 30s
CPUPROF_DIR      ?= $(CACHE_DIR)/cpuprof
CPUPROF_RUN      := $(CPUPROF_DIR)/$(shell date +%Y%m%d-%H%M%S)

profile-cpu:
	go run ./buildtools/cpuprof -addr $(CPUPROF_ADDR) -duration $(CPUPROF_DURATION) \
		-slice $(CPUPROF_SLICE) -out $(CPUPROF_RUN)
	go tool pprof -proto $(CPUPROF_RUN)/slice-*.pb.gz > $(CPUPROF_RUN)/merged.pb.gz
	@echo "merged profile: $(CPUPROF_RUN)/merged.pb.gz"

# Serves the flame graph of a merged profile (the newest run unless
# CPUPROF_MERGED names another) at http://127.0.0.1:8081/ui/flamegraph.
CPUPROF_MERGED ?= $(lastword $(sort $(wildcard $(CPUPROF_DIR)/*/merged.pb.gz)))

profile-flame:
	go tool pprof -http=127.0.0.1:8081 -no_browser $(CPUPROF_MERGED)

service-status:
	$(SUDO) systemctl status $(BINARY).service --no-pager -l
	$(SUDO) journalctl -u $(BINARY).service -n 80 --no-pager

# --- Packaging ---

prepare-debian:
	chmod +x debian/rules debian/cyberhud.config debian/cyberhud.postinst debian/cyberhud.prerm debian/cyberhud.postrm
	@if head -n1 debian/changelog | grep -qF "cyberhud ($(DEB_VERSION))"; then \
		echo "debian/changelog already has $(DEB_VERSION)"; \
	else \
		d=$$(date -R); \
		{ printf "cyberhud (%s) unstable; urgency=medium\n\n  * Automated package build.\n\n -- %s  %s\n\n" "$(DEB_VERSION)" "$(DEB_MAINTAINER)" "$$d"; cat debian/changelog; } > debian/changelog.new && \
		mv debian/changelog.new debian/changelog; \
	fi

deb: prepare-debian
	TARGET_GOARCH=$(ARCH) dpkg-buildpackage -us -uc -b -a$(ARCH)
	install -d $(DISTDIR)
	cp -f ../cyberhud_$(DEB_VERSION)_*.deb $(DISTDIR)/

# --- Documentation ---

# Every mode's PNG and GIF snapshots, written into its snapshots/ directory.
snapshots:
	go test -run '^TestSnapshots(PNG|GIF)$$' -timeout 600s ./displaymodes/...

# Only the animated GIF snapshots of the modes that move.
gifs:
	go test -run '^TestSnapshotsGIF$$' -timeout 600s ./displaymodes/...

# The display-mode gallery video (needs ffmpeg): a title card per mode, then
# its color-fast-240x240 GIF playing on the LCD HAT board. Reads the snapshots
# as they are; run `make snapshots` first for fresh ones.
sizzle-reel:
	go run ./buildtools/sizzlereel

collect-snapshots: snapshots
	go run ./buildtools/docsnap/collect

generate-gallery:
	go run ./buildtools/docsnap/gallery

docs-preview: collect-snapshots generate-gallery
	go run ./buildtools/docgen
	cd ghpages && mkdocs serve

# --- Website (cyberhud.io) ---

website-install:
	cd website && npm ci

website-dev: website-install
	cd website && npm run dev

website-build: website-install
	cd website && npx astro build

website-preview: website-build
	cd website && npm run preview

website-test: website-install
	cd website && npx vitest run

website-test-e2e: website-build
	cd website && npx playwright test

website-test-a11y: website-build
	cd website && npx playwright test tests/e2e/accessibility.spec.ts

website-test-visual: website-build
	cd website && npx playwright test tests/visual/

website-clean:
	rm -rf website/dist website/node_modules

# --- Cleanup ---

clean-fonts:
	rm -f display/surface/fonts/gen_*.go
	rm -rf $(CACHE_DIR)/fontgen

clean-icons:
	rm -f display/surface/fonts/gen_material_icons*.go
	rm -rf $(CACHE_DIR)/icons

clean: clean-fonts clean-icons
	rm -f $(BINARY)
	rm -f $(CTL)
	rm -f $(WEB)
	rm -rf $(DISTDIR)
