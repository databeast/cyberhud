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
VERSION      ?= 0.8.0
RELEASE      ?= 1
ARCH         ?= $(GOARCH_PI)
MAINTAINER   ?= CyberHUD Maintainers
DESCRIPTION  ?= CyberHUD daemon and CLI for Raspberry Pi GPIO, STEMMA/QWIIC, and display control
URL          ?= https://github.com/databeast/cyberhud
DEB_MAINTAINER ?= CyberHUD Maintainers <conrad@1211.net>
DEB_VERSION    ?= $(VERSION)-$(RELEASE)

DISTDIR      ?= dist
FONTGEN_DIR   := buildtools/fontgen
FONT_PKG      := ./display/surface/fonts/...
ICONGEN_DIR   := buildtools/gen-icons
MATERIAL_BASE := https://raw.githubusercontent.com/google/material-design-icons/master/variablefont
MATERIAL_TTF  := MaterialSymbolsOutlined[FILL,GRAD,opsz,wght].ttf
MATERIAL_CP   := MaterialSymbolsOutlined[FILL,GRAD,opsz,wght].codepoints

# Default cross-compile target: Raspberry Pi (64-bit)
GOOS_PI   := linux
GOARCH_PI := arm64
SUDO      ?= sudo
PROFILE   ?=
DAEMON_FLAGS ?=

.PHONY: all build build-pi install test mutate vet generate clean clean-fonts clean-icons \
        run run-headless run-profile list-panels \
        install-service install-web-service uninstall service-status \
        prepare-debian deb \
        download-icons extract-icons \
        collect-snapshots generate-gallery docs-preview snapshots gifs sizzle-reel \
        website-install website-build website-dev website-preview \
        website-test website-test-e2e website-test-a11y website-test-visual website-clean

# --- Primary targets ---

all: vet test build

build: generate
	go build -o $(BINARY) $(CMD)
	go build -o $(CTL) $(CTLCMD)
	go build -o $(WEB) $(WEBCMD)

build-pi: generate
	GOOS=$(GOOS_PI) GOARCH=$(GOARCH_PI) go build -o $(BINARY) $(CMD)
	GOOS=$(GOOS_PI) GOARCH=$(GOARCH_PI) go build -o $(CTL) $(CTLCMD)
	GOOS=$(GOOS_PI) GOARCH=$(GOARCH_PI) go build -o $(WEB) $(WEBCMD)

# --- Code generation ---

generate: extract-icons
	go generate $(FONT_PKG)

download-icons:
	@mkdir -p $(ICONGEN_DIR)/.cache
	@if [ -f "$(ICONGEN_DIR)/.cache/MaterialSymbolsOutlined.ttf" ] && [ -s "$(ICONGEN_DIR)/.cache/MaterialSymbolsOutlined.ttf" ]; then \
		echo "Icon TTF already cached"; \
	else \
		echo "Downloading Material Symbols TTF..."; \
		curl -gfL -o "$(ICONGEN_DIR)/.cache/MaterialSymbolsOutlined.ttf" \
			"$(MATERIAL_BASE)/$(MATERIAL_TTF)" || \
			{ rm -f "$(ICONGEN_DIR)/.cache/MaterialSymbolsOutlined.ttf"; \
			  echo "ERROR: Failed to download $(MATERIAL_TTF)" >&2; exit 1; }; \
	fi
	@if [ -f "$(ICONGEN_DIR)/.cache/codepoints" ] && [ -s "$(ICONGEN_DIR)/.cache/codepoints" ]; then \
		echo "Icon codepoints already cached"; \
	else \
		echo "Downloading Material Symbols codepoints..."; \
		curl -gfL -o "$(ICONGEN_DIR)/.cache/codepoints" \
			"$(MATERIAL_BASE)/$(MATERIAL_CP)" || \
			{ rm -f "$(ICONGEN_DIR)/.cache/codepoints"; \
			  echo "ERROR: Failed to download $(MATERIAL_CP)" >&2; exit 1; }; \
	fi

extract-icons: download-icons
	@echo "Icon assets ready"

# --- Quality ---

vet: generate
	go vet ./...

test: generate
	go test ./...

# Mutation testing (gremlins, pinned via the go.mod tool directive).
# Defaults to the core pipeline packages (display modes, panels and wiring excluded).
# Override with PKG, one or more directories: `make mutate PKG=./display/style`.
MUTATE_PKGS := ./display/region ./display/coordinator ./display/surface ./display/style \
               ./display/catalog ./display/regionid ./display/widgets \
               ./runtime/action ./runtime/console ./runtime/host \
               ./hardware/driver
PKG ?= $(MUTATE_PKGS)
mutate: generate
	@for p in $(PKG); do \
		echo "=== gremlins $$p"; \
		go tool gremlins unleash $$p || exit 1; \
	done

# --- Install / Uninstall ---

install: build
	install -Dm755 $(BINARY) $(DESTDIR)$(BINDIR)/$(BINARY)
	install -Dm755 $(CTL) $(DESTDIR)$(BINDIR)/$(CTL)
	install -Dm755 $(WEB) $(DESTDIR)$(BINDIR)/$(WEB)

install-service:
	install -Dm644 systemd/$(BINARY).service $(DESTDIR)$(SVCDIR)/$(BINARY).service
	systemctl daemon-reload
	systemctl enable --now $(BINARY).service

# Optional: enable the web control UI. Not part of the default install — the web
# UI has no authentication, so enabling it is a deliberate opt-in.
install-web-service:
	install -Dm644 systemd/$(WEB).service $(DESTDIR)$(SVCDIR)/$(WEB).service
	systemctl daemon-reload
	systemctl enable --now $(WEB).service

uninstall:
	systemctl disable --now $(BINARY).service || true
	systemctl disable --now $(WEB).service || true
	rm -f $(DESTDIR)$(BINDIR)/$(BINARY)
	rm -f $(DESTDIR)$(BINDIR)/$(CTL)
	rm -f $(DESTDIR)$(BINDIR)/$(WEB)
	rm -f $(DESTDIR)$(SVCDIR)/$(BINARY).service
	rm -f $(DESTDIR)$(SVCDIR)/$(WEB).service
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

snapshots:
	go test -run PNGSnapshots -timeout 600s ./display/modes/...

# Animated GIF snapshots of the modes that move, written next to their PNGs.
# Run after `snapshots`: each mode's PNG test clears its snapshots/ directory.
gifs:
	go test -run GIFSnapshots -timeout 600s ./display/modes/...

# The display-mode gallery video (needs ffmpeg): a title card per mode, then
# its color-fast-240x240 GIF playing on the LCD HAT board. Reads the snapshots
# as they are; run `make snapshots gifs` first for fresh ones.
sizzle-reel:
	go run ./buildtools/sizzlereel

# GIFs must be rendered after the PNGs (the PNG tests clear snapshots/), so
# they run in the recipe rather than as a parallel-safe prerequisite.
collect-snapshots: snapshots
	$(MAKE) gifs
	go run ./buildtools/docsnap/collect

generate-gallery:
	go run ./buildtools/docsnap/gallery

docs-preview: collect-snapshots generate-gallery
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
	rm -rf $(FONTGEN_DIR)/.cache

clean-icons:
	rm -f display/surface/fonts/gen_material_icons*.go
	rm -rf $(ICONGEN_DIR)/.cache

clean: clean-fonts clean-icons
	rm -f $(BINARY)
	rm -f $(CTL)
	rm -f $(WEB)
	rm -rf $(DISTDIR)
