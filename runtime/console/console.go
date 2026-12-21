// Package console provides a Unix-domain-socket server that exposes a simple
// line-oriented protocol for querying and controlling the cyberhud daemon.
//
// Each client connection is served in its own goroutine.  The protocol is
// line-based UTF-8:
//
//	Request  → <verb> [<sub-command>] [<args>]\n
//	Response → OK <data>\n  or  ERR <message>\n
//
// Commands:
//
//	status                                  – one-line daemon summary
//	gpio status                             – list all GPIO pin states
//	gpio pins                               – report pin usage and connector conflicts
//	gpio set <n> <0|1>                      – drive GPIO pin n to level 0 or 1
//	gpio in <n>                             – configure pin n as input and read its level
//	stemma status                           – list all detected STEMMA QT / QWIIC devices
//	display status (or list)                – list regions with current mode
//	display regions                         – list regions with their mode and allowed modes
//	display geometry                        – virtual display size and each region's rectangle
//	display screens                         – list physical screens, their sizes and orientation
//	display presets                         – list the layout presets
//	display modes                           – list available modes per region
//	display layout <screen> <preset>        – lay a screen out with a preset
//	display set <region> <mode> [key=value ...] – set region mode with optional config
//	display config <region> [key=value ...]  – query or configure the active mode
//	display orientation <screen|region> <o>  – orient a screen or turn one region (normal|cw|flip|ccw)
//	display next <region>                    – switch region to next mode
//	display prev <region>                    – switch region to previous mode
//	display policy <mode|region>            – show a mode's policy as JSON
//	display <mode> [args...]                – mode-specific data commands (ticker, image, etc.)
//	config dump                             – dump runtime configuration as JSON
//	policy dump                             – dump every mode's saved policy as JSON
//	input list                              – the running panel's inputs (JSON)
//	input actions                           – every bindable target: global, slots, mode actions (JSON)
//	input bindings                          – the live bindings (JSON)
//	input bind <input> <gesture> <target>   – bind a gesture to a target
//	input unbind <input> <gesture>          – remove a binding
//	input timing [long=<ms>] [double=<ms>]  – query or set gesture timing
//	freeze [policy|layout|orientation|bindings|all] – save live settings to the config file
//	help [modes]                            – show command help
//	quit / exit                             – close the connection
package console

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"periph.io/x/conn/v3/gpio"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modeapi"
	_ "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/hardware/driver"
	gpiopkg "github.com/databeast/cyberhud/hardware/gpio"
	"github.com/databeast/cyberhud/internal/consoleproto"
	hostport "github.com/databeast/cyberhud/runtime"
)

// PolicyStoreAccess is an interface for accessing the daemon's PolicyStore.
// The console server uses this to serve policy dump and freeze commands.
type PolicyStoreAccess interface {
	Get(modeID string) json.RawMessage
	Set(modeID string, data json.RawMessage)
	All() map[string]json.RawMessage
}

// GPIO subcommands
const (
	gpioStatus = "status"
	gpioSet    = "set"
	gpioIn     = "in"
	gpioPins   = "pins"
)

// Stemma subcommands
const (
	stemmaStatus = "status"
)

// Help subcommands
const (
	helpModes = "modes"
)

// Config subcommands
const (
	configDump = "dump"
)

// Policy subcommands
const (
	policyDump = "dump"
)

// Freeze subcommands
const (
	freezePolicy      = "policy"
	freezeLayout      = "layout"
	freezeOrientation = "orientation"
	freezeBindings    = "bindings"
	freezeAll         = "all"
)

// Response messages
const (
	msgNone                 = "OK (none)"
	msgEmptyCommand         = "ERR empty command"
	msgUnknownVerb          = "ERR unknown verb"
	msgPinReportUnavailable = "ERR pin report unavailable"
	msgDisplayUnavailable   = "ERR no display configured"
	msgLevelInvalid         = "ERR level must be 0 or 1"
	msgConfigUnavailable    = "ERR config snapshot unavailable"
	msgConfigUsage          = "ERR usage: config dump"
	msgHelpUsage            = "ERR usage: help [modes]"
	msgGPIOUsage            = "ERR usage: gpio <status|set|in|pins> ..."
	msgGPIOSetUsage         = "ERR usage: gpio set <pin> <0|1>"
	msgGPIOInUsage          = "ERR usage: gpio in <pin>"
	msgStemmaUsage          = "ERR usage: stemma status"
	msgPolicyUsage          = "ERR usage: policy dump"
	msgPolicyStoreNil       = "ERR policy store not configured"
	msgDisplayUsage         = "ERR usage: display <status|regions|geometry|screens|presets|modes|layout|orientation|set|config|next|prev|<mode>> ..."
	msgDisplayModesUsage    = "ERR usage: display modes"
	msgDisplayScreensUsage  = "ERR usage: display screens"
	msgDisplayPresetsUsage  = "ERR usage: display presets"
	msgDisplayGeometryUsage = "ERR usage: display geometry"
	msgDisplaySetUsage      = "ERR usage: display set <region> <mode> [key=value ...]"
	msgDisplayNextUsage     = "ERR usage: display next <region>"
	msgDisplayPrevUsage     = "ERR usage: display prev <region>"
	msgPresent              = "present"
	msgAbsent               = "absent"
)

var msgDisplayOrientationUsage = "ERR usage: display orientation <screen|region> <" + strings.Join(driver.ValidOrientations(), "|") + ">"

// Server listens on a Unix domain socket and answers queries about the
// cyberhud hardware state.
type Server struct {
	sockPath      string
	stemma        hostport.StemmaReader
	gpiomgr       *gpiopkg.Manager
	pinReport     func() string
	display       Display  // nil when the daemon runs without a display
	orient        Orienter // nil when the daemon runs without a display
	runtimeConfig func() string
	policyStore   PolicyStoreAccess
	config        *ConfigFile
	input         InputControl // nil when the running panel has no inputs
	listener      net.Listener
	wg            sync.WaitGroup
	stopOnce      sync.Once

	// connMu guards conns and stopping. Stop closes every open connection so
	// an idle client cannot hold it up.
	connMu   sync.Mutex
	conns    map[net.Conn]struct{}
	stopping bool
}

// New creates a Server.  sockPath is the path of the Unix socket to create.
// stemma lists the STEMMA devices; it may be nil, which reports none.
// display and orient are the bound, running display; both are nil when the
// daemon runs without one, and display verbs then answer an error.
// runtimeConfig is an optional closure that returns the current runtime
// configuration as a pre-serialized JSON string; it may be nil.
// policyStore provides access to the daemon's PolicyStore for policy dump and
// freeze commands; it may be nil if policy persistence is not configured.
// config is the daemon's config file, which freeze writes; it may be nil.
func New(sockPath string, stemma hostport.StemmaReader, gpiomgr *gpiopkg.Manager, pinReport func() string, display Display, orient Orienter, runtimeConfig func() string, policyStore PolicyStoreAccess, config *ConfigFile) *Server {
	return &Server{
		sockPath:      sockPath,
		stemma:        stemma,
		gpiomgr:       gpiomgr,
		pinReport:     pinReport,
		display:       display,
		orient:        orient,
		runtimeConfig: runtimeConfig,
		policyStore:   policyStore,
		config:        config,
	}
}

// Start begins listening on the Unix socket.
func (s *Server) Start() error {
	// Remove any stale socket file.
	_ = os.Remove(s.sockPath)

	l, err := net.Listen("unix", s.sockPath)
	if err != nil {
		return fmt.Errorf("console: listen %q: %w", s.sockPath, err)
	}
	if err := configureSocketPermissions(s.sockPath); err != nil {
		_ = l.Close()
		_ = os.Remove(s.sockPath)
		return err
	}
	s.listener = l

	s.wg.Add(1)
	go s.accept()
	return nil
}

func configureSocketPermissions(path string) error {
	if err := os.Chmod(path, 0o600); err != nil {
		return fmt.Errorf("console: chmod socket: %w", err)
	}
	grp, err := user.LookupGroup("cyberhud")
	if err != nil {
		return nil
	}
	gid, err := strconv.Atoi(strings.TrimSpace(grp.Gid))
	if err != nil {
		return nil
	}
	if err := os.Chmod(path, 0o660); err != nil {
		return fmt.Errorf("console: chmod socket group mode: %w", err)
	}
	if err := os.Chown(path, -1, gid); err != nil {
		return fmt.Errorf("console: chown socket group: %w", err)
	}
	dir := filepath.Dir(path)
	if err := os.Chmod(dir, 0o750); err != nil {
		return fmt.Errorf("console: chmod socket dir: %w", err)
	}
	if err := os.Chown(dir, -1, gid); err != nil {
		return fmt.Errorf("console: chown socket dir group: %w", err)
	}
	return nil
}

// Stop shuts down the server.
func (s *Server) Stop() {
	s.stopOnce.Do(func() {
		if s.listener != nil {
			_ = s.listener.Close()
		}
		s.connMu.Lock()
		s.stopping = true
		for c := range s.conns {
			_ = c.Close()
		}
		s.connMu.Unlock()
	})
	s.wg.Wait()
}

// track records an open connection, or reports false when the server is
// stopping and the connection must be dropped.
func (s *Server) track(conn net.Conn) bool {
	s.connMu.Lock()
	defer s.connMu.Unlock()
	if s.stopping {
		return false
	}
	if s.conns == nil {
		s.conns = map[net.Conn]struct{}{}
	}
	s.conns[conn] = struct{}{}
	return true
}

func (s *Server) untrack(conn net.Conn) {
	s.connMu.Lock()
	defer s.connMu.Unlock()
	delete(s.conns, conn)
}

// SocketPath returns the path of the Unix socket.
func (s *Server) SocketPath() string {
	return s.sockPath
}

func (s *Server) accept() {
	defer s.wg.Done()
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			continue
		}
		s.wg.Add(1)
		go s.serve(conn)
	}
}

func (s *Server) serve(conn net.Conn) {
	defer s.wg.Done()
	defer conn.Close()
	if !s.track(conn) {
		return
	}
	defer s.untrack(conn)

	fmt.Fprintf(conn, "%s\n", consoleproto.Greeting)

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		resp := s.dispatch(line)
		fmt.Fprintf(conn, "%s\n", resp)
		// quit and exit end the session: the client then reads EOF.
		if verb, _ := consoleproto.ParseVerb(strings.Fields(line)[0]); verb == consoleproto.Quit || verb == consoleproto.Exit {
			return
		}
	}
}

func (s *Server) dispatch(line string) string {
	parts := strings.Fields(line)
	if len(parts) == 0 {
		return msgEmptyCommand
	}
	verb, ok := consoleproto.ParseVerb(parts[0])
	if !ok {
		return msgUnknownVerb
	}

	switch verb {
	case consoleproto.Quit, consoleproto.Exit:
		return consoleproto.Bye

	case consoleproto.Status:
		var devCount int
		for _, d := range s.stemmaDevices() {
			if d.Present {
				devCount++
			}
		}
		pins := s.gpiomgr.Snapshot()
		if s.display != nil {
			return fmt.Sprintf("OK stemma_devices=%d gpio_pins=%d display_regions=%d", devCount, len(pins), len(s.display.Status()))
		}
		return fmt.Sprintf("OK stemma_devices=%d gpio_pins=%d", devCount, len(pins))

	case consoleproto.GPIO:
		return s.handleGPIOCmd(parts[1:])

	case consoleproto.Stemma:
		return s.handleStemmaCmd(parts[1:])

	case consoleproto.Display:
		return s.handleDisplay(parts[1:])

	case consoleproto.Policy:
		return s.handlePolicy(parts[1:])

	case consoleproto.Freeze:
		return s.handleFreeze(parts[1:])

	case consoleproto.Help:
		return s.handleHelp(parts[1:])

	case consoleproto.Config:
		return s.handleConfig(parts[1:])

	case consoleproto.Input:
		return s.handleInput(parts[1:])

	default:
		return msgUnknownVerb
	}
}

func (s *Server) handleHelp(args []string) string {
	if len(args) == 0 {
		return msgHelpUsage
	}
	sub := strings.ToLower(strings.TrimSpace(args[0]))
	switch sub {
	case helpModes:
		return s.listModeCommands()
	default:
		return msgHelpUsage
	}
}

func (s *Server) handleConfig(args []string) string {
	if len(args) < 1 {
		return msgConfigUsage
	}
	sub := strings.ToLower(args[0])
	switch sub {
	case configDump:
		return s.handleConfigDump()
	default:
		return msgConfigUsage
	}
}

func (s *Server) handleConfigDump() string {
	if s.runtimeConfig == nil {
		return msgConfigUnavailable
	}
	result := s.runtimeConfig()
	if result == "" {
		return msgConfigUnavailable
	}
	return "OK\n" + result
}

func (s *Server) handlePolicy(args []string) string {
	if len(args) < 1 {
		return msgPolicyUsage
	}
	sub := strings.ToLower(args[0])
	switch sub {
	case policyDump:
		return s.handlePolicyDump()
	default:
		return msgPolicyUsage
	}
}

func (s *Server) handlePolicyDump() string {
	if s.policyStore == nil {
		return msgPolicyStoreNil
	}
	all := s.policyStore.All()
	data, err := json.Marshal(all)
	if err != nil {
		return fmt.Sprintf("ERR failed to serialize policies: %v", err)
	}
	return "OK " + string(data)
}

func (s *Server) handleFreeze(args []string) string {
	var build func(*ConfigChange) string
	switch {
	// No args or first arg is "policy" → freeze policy
	case len(args) == 0 || strings.ToLower(args[0]) == freezePolicy:
		build = s.policyChange
	case len(args) == 1 && strings.ToLower(args[0]) == freezeLayout:
		build = s.layoutChange
	case len(args) == 1 && strings.ToLower(args[0]) == freezeOrientation:
		build = s.orientationChange
	case len(args) == 1 && strings.ToLower(args[0]) == freezeBindings:
		build = s.bindingsChange
	case len(args) == 1 && strings.ToLower(args[0]) == freezeAll:
		build = s.allChanges
	default:
		return "ERR usage: freeze [policy|layout|orientation|bindings|all]"
	}
	if s.config == nil || s.config.Path() == "" {
		return "ERR config path not configured"
	}
	var c ConfigChange
	if msg := build(&c); msg != "" {
		return msg
	}
	if err := s.config.Apply(c); err != nil {
		return fmt.Sprintf("ERR %v", err)
	}
	return "OK"
}

// allChanges saves everything the console can change, in one write: every
// mode's policy, and, while the display runs, the screen layouts (with each
// region's mode) and orientations. Orientation is applied last because it
// drops the layout of a screen whose width and height are about to swap.
func (s *Server) allChanges(c *ConfigChange) string {
	saved := false
	if s.policyStore != nil {
		if msg := s.policyChange(c); msg != "" {
			return msg
		}
		saved = true
	}
	if s.display != nil && len(s.display.Screens()) > 0 {
		if msg := s.layoutChange(c); msg != "" {
			return msg
		}
		saved = true
	}
	if s.orient != nil && len(s.orient.Orientations()) > 0 {
		if msg := s.orientationChange(c); msg != "" {
			return msg
		}
		saved = true
	}
	if s.input != nil {
		if msg := s.bindingsChange(c); msg != "" {
			return msg
		}
		saved = true
	}
	if !saved {
		return "ERR nothing to save: no policy store and the display is not running"
	}
	return ""
}

// orientationChange saves every screen's wanted orientation (its pending one
// if set, else its current one) as a per-screen object. A screen whose wanted
// orientation swaps its width and height also loses its display.layout entry,
// because that layout was sized for the old shape and would not fit after
// the restart.
func (s *Server) orientationChange(c *ConfigChange) string {
	if s.orient == nil {
		return msgDisplayUnavailable
	}
	orients := s.orient.Orientations()
	if len(orients) == 0 {
		return "ERR the display is not running, so there is no orientation to save"
	}
	c.Orientation = make(map[string]string, len(orients))
	for _, o := range orients {
		c.Orientation[o.Name] = string(o.Wanted())
		if o.SwapsSize() {
			c.Reshaped = append(c.Reshaped, o.Name)
		}
	}
	return ""
}

// policyChange saves every mode's current policy.
func (s *Server) policyChange(c *ConfigChange) string {
	if s.policyStore == nil {
		return msgPolicyStoreNil
	}
	c.Policies = s.policyStore.All()
	return ""
}

// layoutChange saves the current layout of every sliced screen, including
// each region's mode. With no sliced screen it removes display.layout, so the
// panel starts with its default region again.
func (s *Server) layoutChange(c *ConfigChange) string {
	if s.display == nil {
		return msgDisplayUnavailable
	}
	c.Layout = s.display.Layouts()
	if c.Layout == nil {
		c.Layout = map[string][]region.SliceConfig{}
	}
	return ""
}

// requestResume resumes a paused display after a change to what it shows
// that does not pass through the switch queue. Mode and layout switches
// resume it by themselves; policy changes resume it through the daemon's
// policy hook.
func (s *Server) requestResume() {
	if r, ok := s.display.(interface{ RequestResume() }); ok {
		r.RequestResume()
	}
}

func (s *Server) handleDisplayPolicy(args []string) string {
	if len(args) < 1 {
		return "ERR usage: display policy <mode|region_id>"
	}
	arg := args[0]

	// First, check if the argument is a known mode ID.
	snap := catalog.Snapshotter(arg)
	if snap != nil {
		// It's a known mode — return its global policy snapshot.
		policy := snap.SnapshotPolicy()
		data, err := json.Marshal(policy)
		if err != nil {
			return fmt.Sprintf("ERR failed to serialize policy: %v", err)
		}
		return consoleproto.FormatPolicy(consoleproto.ModePolicy{JSON: data})
	}

	// Not a known mode — try to resolve as a region_id.
	ref, errMsg := s.parseRegion(arg)
	if errMsg != "" {
		// Neither a known mode nor a valid region.
		return fmt.Sprintf("ERR unknown mode or region %q; available regions: %s", arg, s.availableRegions())
	}

	// Look up the current mode running on this region.
	currentMode := s.currentMode(ref)
	if currentMode == "" {
		return fmt.Sprintf("ERR no active mode on region %s", s.regionID(ref))
	}

	// Get the mode's snapshotter and return mode name + policy.
	regionSnap := catalog.Snapshotter(currentMode)
	if regionSnap == nil {
		return consoleproto.FormatPolicy(consoleproto.ModePolicy{Mode: currentMode, JSON: []byte("{}")})
	}
	policy := regionSnap.SnapshotPolicy()
	data, err := json.Marshal(policy)
	if err != nil {
		return fmt.Sprintf("ERR failed to serialize policy: %v", err)
	}
	return consoleproto.FormatPolicy(consoleproto.ModePolicy{Mode: currentMode, JSON: data})
}

func (s *Server) listModeCommands() string {
	cmds := catalog.Commands()
	if len(cmds) == 0 {
		return msgNone
	}
	defs := catalog.Definitions()
	meta := make(map[string]catalog.Definition, len(defs))
	for _, def := range defs {
		meta[def.ID] = def
	}
	out := make([]consoleproto.HelpCommand, 0, len(cmds))
	for _, cmd := range cmds {
		hc := consoleproto.HelpCommand{Verb: cmd.Verb, Usage: cmd.Usage, Summary: cmd.Summary}
		if def, ok := meta[cmd.Verb]; ok {
			hc.Mode = &consoleproto.HelpMode{
				Title:    def.Title,
				Scope:    def.Scope,
				Category: def.Category,
				Options:  optionRows(def.Options),
			}
		}
		out = append(out, hc)
	}
	return consoleproto.FormatHelpModes(out)
}

func (s *Server) handleDisplay(args []string) string {
	if s.display == nil {
		return msgDisplayUnavailable
	}
	if len(args) < 1 {
		return msgDisplayUsage
	}
	sub := strings.ToLower(args[0])
	switch sub {
	case "status", "list":
		return s.listDisplay()
	case "regions":
		return s.listDisplayRegions()
	case "geometry":
		if len(args) != 1 {
			return msgDisplayGeometryUsage
		}
		return s.listDisplayGeometry()
	case "modes":
		if len(args) != 1 {
			return msgDisplayModesUsage
		}
		return s.listDisplayModes()
	case "screens":
		if len(args) != 1 {
			return msgDisplayScreensUsage
		}
		return s.listDisplayScreens()
	case "presets":
		if len(args) != 1 {
			return msgDisplayPresetsUsage
		}
		return consoleproto.FormatPresets(region.PresetNames())
	case "orientation":
		if len(args) != 3 {
			return msgDisplayOrientationUsage
		}
		orient, err := driver.ParseOrientation(args[2])
		if err != nil {
			return fmt.Sprintf("ERR %v", err)
		}
		// A bare screen name turns the screen; anything else that names a
		// region (main.1, an alias, an index) turns just that region.
		if !s.isScreen(args[1]) {
			ref, errMsg := s.parseRegion(args[1])
			if errMsg != "" {
				return errMsg
			}
			r, _, ok := s.display.Lookup(ref)
			if !ok {
				return fmt.Sprintf("ERR unknown region %q", args[1])
			}
			if err := s.display.SetRegionOrientation(r.Name(), orient); err != nil {
				return fmt.Sprintf("ERR %v", err)
			}
			s.requestResume()
			// The region's screen is laid out again, which renames a screen's
			// unsliced region to <screen>.0, so echo the target as given.
			return fmt.Sprintf("OK region=%s orientation=%s", strings.ToLower(args[1]), orient)
		}
		if s.orient == nil {
			return msgDisplayUnavailable
		}
		applied, err := s.orient.SetOrientation(args[1], orient)
		if err != nil {
			return fmt.Sprintf("ERR %v", err)
		}
		screen := strings.ToLower(args[1])
		if !applied {
			return fmt.Sprintf("OK screen=%s pending=%s restart=required", screen, orient)
		}
		s.requestResume()
		return fmt.Sprintf("OK screen=%s orientation=%s", screen, orient)
	case "layout":
		if len(args) != 3 {
			return "ERR usage: display layout <screen> <preset>; presets: " + strings.Join(region.PresetNames(), ", ")
		}
		preset, err := region.ParsePreset(args[2])
		if err != nil {
			return fmt.Sprintf("ERR %v", err)
		}
		if err := s.display.ApplyPreset(args[1], preset); err != nil {
			return fmt.Sprintf("ERR %v", err)
		}
		return fmt.Sprintf("OK screen=%s layout=%s", strings.ToLower(args[1]), preset)
	case "set":
		if len(args) < 3 {
			return msgDisplaySetUsage
		}
		ref, errMsg := s.parseRegion(args[1])
		if errMsg != "" {
			return errMsg
		}
		mode, err := s.display.SwitchRef(ref, modeapi.ModeID(args[2]), modeapi.CauseConsole)
		if err != nil {
			return fmt.Sprintf("ERR %v", err)
		}
		// If extra key=value args provided, forward them to the mode's catalog command handler.
		if len(args) > 3 {
			if def, ok := catalog.Command(string(mode)); ok {
				result := def.Run(args[3:], s.refContext(ref))
				if strings.HasPrefix(result, "ERR ") {
					return result
				}
			}
		}
		return fmt.Sprintf("OK region=%s mode=%s", s.regionID(ref), mode)
	case "config":
		if len(args) < 2 {
			return "ERR usage: display config <region> [key=value ...]"
		}
		ref, errMsg := s.parseRegion(args[1])
		if errMsg != "" {
			return errMsg
		}
		// Find the current mode on this region and forward args to its command handler.
		current := s.currentMode(ref)
		if current == "" {
			return "ERR no active mode on region"
		}
		def, ok := catalog.Command(current)
		if !ok {
			return fmt.Sprintf("ERR mode %q has no configurable options", current)
		}
		return def.Run(args[2:], s.refContext(ref))
	case "next":
		if len(args) != 2 {
			return msgDisplayNextUsage
		}
		ref, errMsg := s.parseRegion(args[1])
		if errMsg != "" {
			return errMsg
		}
		mode, err := s.display.NextRef(ref)
		if err != nil {
			return fmt.Sprintf("ERR %v", err)
		}
		return fmt.Sprintf("OK region=%s mode=%s", s.regionID(ref), mode)
	case "prev":
		if len(args) != 2 {
			return msgDisplayPrevUsage
		}
		ref, errMsg := s.parseRegion(args[1])
		if errMsg != "" {
			return errMsg
		}
		mode, err := s.display.PrevRef(ref)
		if err != nil {
			return fmt.Sprintf("ERR %v", err)
		}
		return fmt.Sprintf("OK region=%s mode=%s", s.regionID(ref), mode)
	case "policy":
		return s.handleDisplayPolicy(args[1:])
	default:
		// Mode-specific commands: "display <mode-id> [args...]"
		// e.g., "display ticker set hello", "display image clear"
		if def, ok := catalog.Command(sub); ok {
			return def.Run(args[1:], s.modeContext(sub))
		}
		return msgDisplayUsage
	}
}

// parseRegion resolves a region argument once, to a reference that stays
// bound to that region. The string is an ERR response.
func (s *Server) parseRegion(arg string) (region.RegionRef, string) {
	ref, err := s.display.ParseRef(arg)
	if err != nil {
		return region.RegionRef{}, fmt.Sprintf("ERR unknown region %q; available: %s", strings.TrimSpace(arg), s.availableRegions())
	}
	return ref, ""
}

// modeContext is the context of a command for a mode: the hints of every
// live region running it. Empty without a display or when it runs nowhere.
func (s *Server) modeContext(mode string) catalog.CommandContext {
	var ctx catalog.CommandContext
	if s.display == nil {
		return ctx
	}
	for _, r := range s.display.Regions() {
		if strings.EqualFold(r.CurrentMode(), mode) {
			ctx.Hints = append(ctx.Hints, r.TextHints())
		}
	}
	return ctx
}

// refContext is the context of a command for one region: that region's hints.
func (s *Server) refContext(ref region.RegionRef) catalog.CommandContext {
	r, _, ok := s.display.Lookup(ref)
	if !ok {
		return catalog.CommandContext{}
	}
	return catalog.CommandContext{Hints: []textlayout.TextHints{r.TextHints()}}
}

// currentMode is the mode of the region ref names, or "" once it is gone.
func (s *Server) currentMode(ref region.RegionRef) string {
	r, _, ok := s.display.Lookup(ref)
	if !ok {
		return ""
	}
	return r.CurrentMode()
}

// isScreen reports whether arg is the name of a physical screen.
func (s *Server) isScreen(arg string) bool {
	for _, sc := range s.display.Screens() {
		if strings.EqualFold(sc.Name, strings.TrimSpace(arg)) {
			return true
		}
	}
	return false
}

// regionID returns the identifier of the region ref names, in <surface>.<n>
// form.
func (s *Server) regionID(ref region.RegionRef) string {
	r, index, ok := s.display.Lookup(ref)
	if !ok || r.Name() == "" {
		return fmt.Sprintf("%d.0", index)
	}
	return string(consoleproto.Label(r.Name()))
}

// availableRegions returns a comma-separated list of available regions in
// <surface>.<index> format (e.g., "main.0, left-aux.0, right-aux.0").
func (s *Server) availableRegions() string {
	regions := s.display.Status()
	if len(regions) == 0 {
		return "(none)"
	}
	names := make([]string, 0, len(regions))
	for _, r := range regions {
		name := r.Name
		if name == "" {
			name = fmt.Sprintf("%d", r.Index)
		}
		names = append(names, string(consoleproto.Label(name)))
	}
	return strings.Join(names, ", ")
}

func (s *Server) listDisplay() string {
	var rows []consoleproto.RegionRow
	for _, r := range s.display.Status() {
		name := r.Name
		if name == "" {
			name = fmt.Sprintf("%d", r.Index)
		}
		row := consoleproto.RegionRow{
			ID:         consoleproto.Label(name),
			Name:       r.Name,
			Controller: r.Controller,
			Alias:      r.Alias,
			Mode:       r.Current,
			Modes:      r.Modes,
		}
		if r.Orientation != driver.OrientationNormal {
			row.Orientation = string(r.Orientation)
		}
		rows = append(rows, row)
	}
	return consoleproto.FormatStatus(rows)
}

func (s *Server) listDisplayRegions() string {
	regions := s.display.Status()
	if len(regions) == 0 {
		return "OK no regions configured"
	}
	var sb strings.Builder
	sb.WriteString("OK")
	for _, r := range regions {
		name := r.Name
		if name == "" {
			name = fmt.Sprintf("region%d", r.Index)
		}
		fmt.Fprintf(&sb, "\n%s%s mode=%s modes=%s", consoleproto.Label(name), consoleproto.AliasField(r.Alias), r.Current, strings.Join(r.Modes, ","))
	}
	return sb.String()
}

// listDisplayGeometry reports the virtual-display dimensions and each region's
// placement rectangle in virtual-display pixel coordinates. The first data line is
// the virtual display total size; each subsequent line describes one region's
// origin and size. Geometry is only populated once the daemon has bound its live
// RegionManager (i.e. the display is running); before then the region list is empty.
//
// Format:
//
//	OK
//	  virtual w=<W> h=<H>
//	  region=<name>.0 index=<i> name=<name> x=<X> y=<Y> w=<W> h=<H>
//	  ...
func (s *Server) listDisplayGeometry() string {
	geo := s.display.Geometry()
	out := consoleproto.Geometry{VirtualW: geo.VirtualW, VirtualH: geo.VirtualH}
	for _, r := range geo.Regions {
		name := r.Name
		if name == "" {
			name = fmt.Sprintf("region%d", r.Index)
		}
		out.Regions = append(out.Regions, consoleproto.GeometryRow{
			ID: consoleproto.Label(name), Index: r.Index, Name: r.Name,
			X: r.X, Y: r.Y, W: r.W, H: r.H, Alias: r.Alias,
		})
	}
	return consoleproto.FormatGeometry(out)
}

// listDisplayScreens reports each physical screen and its size, which is the
// space a layout is defined in.
//
// Format:
//
//	OK
//	  orientations=normal,cw,flip,ccw
//	  screen=<name> w=<W> h=<H>
func (s *Server) listDisplayScreens() string {
	orients := map[string]region.ScreenOrientation{}
	if s.orient != nil {
		for _, o := range s.orient.Orientations() {
			orients[strings.ToLower(o.Name)] = o
		}
	}
	var rows []consoleproto.ScreenRow
	for _, sc := range s.display.Screens() {
		row := consoleproto.ScreenRow{Name: sc.Name, W: sc.Size.X, H: sc.Size.Y}
		if o, ok := orients[strings.ToLower(sc.Name)]; ok {
			row.Orientation, row.Pending = string(o.Current), string(o.Pending)
		}
		rows = append(rows, row)
	}
	return consoleproto.FormatScreens(rows, driver.ValidOrientations())
}

func (s *Server) listDisplayModes() string {
	var table []consoleproto.ModeRegion
	for _, r := range s.display.Definitions() {
		name := r.Name
		if name == "" {
			name = fmt.Sprintf("%d", r.Index)
		}
		mr := consoleproto.ModeRegion{
			ID:         consoleproto.Label(name),
			Name:       r.Name,
			Controller: r.Controller,
			Current:    r.Current,
		}
		// Per-option metadata lets clients (CLI, web UI) render a config
		// editor.
		for _, mode := range r.Modes {
			mr.Modes = append(mr.Modes, consoleproto.ModeRow{
				ID:       mode.ID,
				Title:    mode.Title,
				Scope:    mode.Scope,
				Category: mode.Category,
				Summary:  mode.Summary,
				Options:  optionRows(mode.Options),
			})
		}
		table = append(table, mr)
	}
	return consoleproto.FormatModes(table)
}

// optionRows converts a mode's option metadata for the wire.
func optionRows(opts []catalog.OptionDefinition) []consoleproto.OptionRow {
	var out []consoleproto.OptionRow
	for _, o := range opts {
		out = append(out, consoleproto.OptionRow{
			Key:     o.Key,
			Type:    o.Type,
			Default: o.Default,
			Summary: o.Summary,
			Allowed: o.Allowed,
			Group:   o.Group,
		})
	}
	return out
}

// stemmaDevices returns the STEMMA devices, or nil with no reader.
func (s *Server) stemmaDevices() []hostport.StemmaDevice {
	if s.stemma == nil {
		return nil
	}
	return s.stemma.StemmaDevices()
}

func (s *Server) listStemma() string {
	devs := s.stemmaDevices()
	if len(devs) == 0 {
		return "OK (none)"
	}
	var sb strings.Builder
	sb.WriteString("OK")
	for _, d := range devs {
		statusStr := "absent"
		if d.Present {
			statusStr = "present"
		}
		fmt.Fprintf(&sb, "\n  bus=%s addr=0x%02X status=%s name=%q",
			d.Bus, d.Addr, statusStr, d.Name)
	}
	return sb.String()
}

func (s *Server) listGPIO() string {
	pins := s.gpiomgr.Snapshot()
	if len(pins) == 0 {
		return "OK (none)"
	}
	var sb strings.Builder
	sb.WriteString("OK")
	for _, p := range pins {
		fmt.Fprintf(&sb, "\n  %s", p.String())
	}
	return sb.String()
}

func (s *Server) handleGPIOCmd(args []string) string {
	if len(args) < 1 {
		return msgGPIOUsage
	}
	sub := strings.ToLower(args[0])

	switch sub {
	case gpioStatus:
		return s.listGPIO()
	case gpioPins:
		if s.pinReport == nil {
			return msgPinReportUnavailable
		}
		return s.pinReport()
	case gpioSet:
		if len(args) < 3 {
			return msgGPIOSetUsage
		}
		pinNum, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Sprintf("ERR invalid pin number %q", args[1])
		}
		lvlInt, err := strconv.Atoi(args[2])
		if err != nil || (lvlInt != 0 && lvlInt != 1) {
			return msgLevelInvalid
		}
		lvl := gpio.Level(lvlInt == 1)
		if err := s.gpiomgr.SetOutput(pinNum, lvl); err != nil {
			return fmt.Sprintf("ERR %v", err)
		}
		return fmt.Sprintf("OK GPIO%d set to %d", pinNum, lvlInt)
	case gpioIn:
		if len(args) < 2 {
			return msgGPIOInUsage
		}
		pinNum, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Sprintf("ERR invalid pin number %q", args[1])
		}
		if err := s.gpiomgr.SetInput(pinNum, gpio.PullNoChange); err != nil {
			return fmt.Sprintf("ERR %v", err)
		}
		lvl, err := s.gpiomgr.Read(pinNum)
		if err != nil {
			return fmt.Sprintf("ERR %v", err)
		}
		val := 0
		if lvl {
			val = 1
		}
		return fmt.Sprintf("OK GPIO%d input level=%d", pinNum, val)
	default:
		return msgGPIOUsage
	}
}

func (s *Server) handleStemmaCmd(args []string) string {
	if len(args) < 1 {
		return msgStemmaUsage
	}
	sub := strings.ToLower(args[0])
	switch sub {
	case stemmaStatus:
		return s.listStemma()
	default:
		return msgStemmaUsage
	}
}
