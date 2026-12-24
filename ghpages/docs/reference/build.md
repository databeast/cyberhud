# Build and Deployment

This page documents the build toolchain, CI/CD workflows, and external dependencies for CyberHUD.

## Go Version

CyberHUD requires **Go 1.27** or later, as specified by the `go 1.27.0` directive in `go.mod`.

## Makefile Targets

The project Makefile provides the following targets:

| Target | Description |
|--------|-------------|
| `build` | Compiles `cyberhudd` (daemon), `cyberhudctl` (CLI), and `cyberhudweb` (web control UI) for the host platform after running code generation |
| `build-pi` | Cross-compiles all three binaries for Raspberry Pi (linux/arm64) after running code generation |
| `generate` | Runs code generation for fonts and icons (downloads Material Symbols assets if not cached, then runs `go generate`) |
| `test` | Runs `go test ./...` across all packages after code generation |
| `vet` | Runs `go vet ./...` across all packages after code generation |
| `install` | Builds then installs all three binaries to `$(DESTDIR)/usr/bin/` with mode 755 |
| `deb` | Builds a Debian package using `dpkg-buildpackage` and copies the `.deb` to `dist/`. Defaults to arm64; set `ARCH=amd64` for x86-64 |
| `clean` | Removes compiled binaries, generated font/icon source files, caches, and the `dist/` directory |
| `run` | Builds then runs the daemon with sudo (supports `DAEMON_FLAGS` for extra arguments) |
| `run-headless` | Builds then runs the daemon with `-nodisplay` (supply a panel via `DAEMON_FLAGS`, e.g. `DAEMON_FLAGS="-panel waveshare-1.3hat"`) |
| `all` | `vet`, `test`, then `build` |
| `race` | Runs `go test -race ./...` (needs `CGO_ENABLED=1`); snapshot rendering is skipped under `-race`, so CI runs it after a plain `go test ./...` |
| `check-binary` | Builds the daemon unstripped and fails if test-only symbols (`internal/testkit`, fakes, scripted stories) reached it |
| `actionlint` | Lints the GitHub workflows with a pinned `actionlint` |
| `mutate`, `mutate-pkgs` | Mutation testing with `gremlins` on the core pipeline packages; `PKG=./display/style` picks packages, `mutate-pkgs` lists the default set |
| `print-version` | Prints the package version derived from the release tag |
| `list-panels` | Prints the supported panel IDs |
| `install-service`, `install-web-service`, `uninstall`, `service-status` | Install, remove and inspect the systemd units |
| `run-profile` | Builds then runs the daemon with `-panel="$(PROFILE)"` |
| `snapshots` | Renders every mode's PNG and GIF snapshots into its `snapshots/` directory |
| `gifs` | Renders only the animated GIF snapshots |
| `sizzle-reel` | Renders the display-mode gallery video from the snapshots (needs `ffmpeg`) |
| `collect-snapshots`, `generate-gallery`, `docs-preview` | Collect snapshots into the docs tree, generate the gallery page, and serve the MkDocs site locally |
| `website-install`, `website-dev`, `website-build`, `website-preview`, `website-clean` | Install, develop, build, preview and clean the Astro website |
| `website-test`, `website-test-e2e`, `website-test-a11y`, `website-test-visual` | Run the website's unit, end-to-end, accessibility and visual tests |

## CI/CD Workflows

### Debian Packaging (`.github/workflows/deb.yml`)

Builds arm64 and amd64 `.deb` packages for releases and publishes them as GitHub release assets.

**Triggers:**

- Tag push matching `v*`
- Manual dispatch (with optional version override)

**Architectures:** arm64 and amd64, built as separate matrix jobs (one architecture failing does not cancel the other)

**CI gate:** the workflow first runs the reusable CI workflow (`.github/workflows/ci.yml`); the package jobs wait for it to pass.

**Build steps (per architecture):**

1. Check out repository
2. Set up Go (version from `go.mod`)
3. Derive package version from the manual input or the tag (without the leading `v`; `make print-version`), and check that it is a valid Debian upstream version
4. Install Debian packaging dependencies (`debhelper`, `dpkg-dev`, `fakeroot`; plus `crossbuild-essential-arm64` for arm64)
5. Build the Debian package (`make deb VERSION=... ARCH=<arch>`; `make deb` runs code generation first)
6. Upload `.deb` as artifact

**Outputs:**

- Artifacts: `cyberhud-deb-arm64` and `cyberhud-deb-amd64`, each containing that architecture's `.deb`
- On tagged builds (`v*`): a release job collects both `.deb` files and publishes them to the corresponding [GitHub Release](https://github.com/databeast/cyberhud/releases) with auto-generated release notes

---

### MkDocs Site Deployment (`.github/workflows/docs.yml`)

Builds and deploys the MkDocs documentation site to GitHub Pages.

**Triggers:**

- Push to `main` branch (no path filter: the snapshots and gallery depend on much of the tree)
- Pull requests
- Manual dispatch

**Build steps:**

1. Check out repository
2. Set up Go (version from `go.mod`)
3. Set up Python 3.x and install MkDocs dependencies from `ghpages/requirements.txt`
4. Run code generation (`make generate`)
5. Collect snapshots into docs directory (`make collect-snapshots`, which first renders the mode PNG snapshots with `make snapshots`)
6. Generate gallery page (`make generate-gallery`)
7. Generate the option and pin tables (`go run ./buildtools/docgen`)
8. Build site with `mkdocs build --strict`
9. Upload pages artifact (push and manual dispatch only)

**Deployment target:** GitHub Pages (via `actions/deploy-pages`), deployed on push to `main` and manual dispatch; pull requests build only

---

### Astro Website Deployment (`.github/workflows/website.yml`)

Builds the Astro marketing site (cyberhud.io) and runs Lighthouse CI.

**Triggers:**

- Push to `main` branch affecting `website/`
- Manual dispatch

**Node.js version:** 22.x

**Build steps:**

1. Check out repository
2. Set up Node.js 22.x with npm cache
3. Install dependencies (`npm ci` in `website/`)
4. Build site (`npx astro build` in `website/`)
5. Run Lighthouse CI (desktop and mobile configurations)

## External Dependencies

Direct dependencies declared in `go.mod`:

| Module | Purpose |
|--------|---------|
| `periph.io/x/conn/v3` | Hardware abstraction layer providing interfaces for SPI, I2C, and GPIO communication with display panels and peripherals |
| `periph.io/x/devices/v3` | Chip drivers (ADS1015/ADS1115 ADC, INA219 power monitor) behind the Power display mode's battery gauge |
| `periph.io/x/host/v3` | Host platform initialization that detects and registers available hardware drivers for periph.io interfaces |
| `github.com/fogleman/gg` | 2D graphics rendering library used to draw shapes, text, and composited frames for display modes |
| `github.com/go-zeromq/zmq4` | ZeroMQ messaging library enabling the ZMQ display mode to receive and render external data streams |
| `github.com/eclipse/paho.golang` | MQTT 5 client enabling the MQTT display mode to subscribe to a broker and render its messages |
| `github.com/mdlayher/wifi` | Wi-Fi station information retrieval for the WiFi display mode (signal strength, SSID, link speed) |
| `github.com/tarm/serial` | Serial port communication for the Serial display mode, reading data from UART-connected devices |
| `github.com/fsnotify/fsnotify` | File system event notifications used by the USB display mode to notice device changes |
| `github.com/boombuler/barcode` | QR code encoding for the QR code display mode |
| `github.com/arran4/golang-ical` | iCalendar (.ics) parsing for the schedule display mode |
| `github.com/prometheus/procfs` | Reads of `/proc` and `/sys` (CPU, memory, mounts, disk counters, fans) behind `runtime/host` |
| `golang.org/x/sys` | Low-level system calls |
| `pgregory.net/rapid` | Property-based testing framework used for randomized test generation in policy and protocol tests |
| `github.com/srwiley/oksvg` | SVG parsing library that loads Material Symbols icon SVGs for rendering on display surfaces |
| `github.com/srwiley/rasterx` | SVG rasterization engine that renders parsed SVG paths into pixel bitmaps for display output |
| `golang.org/x/image` | Extended image format support and font rendering used by the graphics pipeline |
