package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/databeast/cyberhud/hardware/panels"
	_ "github.com/databeast/cyberhud/hardware/panels/all"
	"github.com/databeast/cyberhud/internal/consoleproto"
)

// orientationChoices is the orientation values joined as a|b|c.
func orientationChoices() string {
	return strings.Join(panels.ValidOrientations(), "|")
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, out io.Writer, errOut io.Writer) int {
	fs := flag.NewFlagSet("cyberhudctl", flag.ContinueOnError)
	fs.SetOutput(errOut)
	socketPath := fs.String("socket", "/run/cyberhudd/console.sock", "path to cyberhudd Unix socket")
	timeout := fs.Duration("timeout", 2*time.Second, "socket read/write timeout")

	if err := fs.Parse(args); err != nil {
		return 2
	}

	remaining := fs.Args()
	if len(remaining) == 0 {
		fmt.Fprintf(errOut, "ERR missing command\n\n")
		printUsage(errOut)
		return 2
	}

	// Check for multi-command path: if args contain a standalone ";"
	if containsSemicolon(remaining) {
		return runMultiCommand(remaining, *socketPath, *timeout, out, errOut)
	}

	// Single command path
	cmd, local, err := protocolCommand(remaining)
	if err != nil {
		fmt.Fprintf(errOut, "ERR %v\n\n", err)
		printUsage(errOut)
		return 2
	}
	if local {
		runLocal(remaining, out)
		return 0
	}

	resp, err := consoleproto.Roundtrip(*socketPath, cmd, *timeout)
	if err != nil {
		fmt.Fprintf(errOut, "ERR %v\n", err)
		return 1
	}
	fmt.Fprintln(out, formatResponseForDisplay(cmd, resp))
	if !resp.OK {
		return 1
	}
	return 0
}

// containsSemicolon returns true if the args slice contains a standalone ";" element.
func containsSemicolon(args []string) bool {
	for _, a := range args {
		if a == ";" {
			return true
		}
	}
	return false
}

// runMultiCommand handles a multi-command invocation by passing each command
// through the same explicit protocol parser as a single command. There is no
// client-side region context or command rewriting.
func runMultiCommand(args []string, sockPath string, timeout time.Duration, out io.Writer, errOut io.Writer) int {
	cmdGroups := SplitCommands(args)
	if len(cmdGroups) == 0 {
		fmt.Fprintf(errOut, "ERR no commands found\n")
		return 2
	}

	var protoCmds []string
	for _, group := range cmdGroups {
		if len(group) == 0 {
			continue
		}

		cmd, local, err := protocolCommand(group)
		if err != nil {
			fmt.Fprintf(errOut, "ERR %v\n", err)
			return 2
		}
		if local {
			runLocal(group, out)
			continue
		}
		protoCmds = append(protoCmds, cmd)
	}

	if len(protoCmds) == 0 {
		return 0
	}

	// One connection per command, so a multi-line response cannot leak
	// into the next one. Execution stops at the first failure.
	for _, cmd := range protoCmds {
		resp, err := consoleproto.Roundtrip(sockPath, cmd, timeout)
		if err != nil {
			fmt.Fprintf(errOut, "ERR %v\n", err)
			return 1
		}
		if !resp.OK {
			fmt.Fprintf(errOut, "ERR command %q failed: %s\n", cmd, displayText(resp))
			return 1
		}
		fmt.Fprintln(out, displayText(resp))
	}
	return 0
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  cyberhudctl [flags] <command>")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "System:")
	fmt.Fprintln(w, "  cyberhudctl [flags] status")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "GPIO:")
	fmt.Fprintln(w, "  cyberhudctl [flags] gpio status")
	fmt.Fprintln(w, "  cyberhudctl [flags] gpio pins")
	fmt.Fprintln(w, "  cyberhudctl [flags] gpio set <pin> <0|1>")
	fmt.Fprintln(w, "  cyberhudctl [flags] gpio in <pin>")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "STEMMA/QWIIC:")
	fmt.Fprintln(w, "  cyberhudctl [flags] stemma status")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Display regions:")
	fmt.Fprintln(w, "  cyberhudctl [flags] display regions                  # list all regions")
	fmt.Fprintln(w, "  cyberhudctl [flags] display geometry                 # region bounds + virtual display size")
	fmt.Fprintln(w, "  cyberhudctl [flags] display status")
	fmt.Fprintln(w, "  cyberhudctl [flags] display modes")
	fmt.Fprintln(w, "  cyberhudctl [flags] display screens                  # physical screens and their sizes")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Display layout (replaces a screen's regions; the first keeps the old first region's mode):")
	fmt.Fprintln(w, "  cyberhudctl [flags] display layout <screen> <preset>")
	fmt.Fprintln(w, "  cyberhudctl [flags] display presets                  # list layout presets")
	fmt.Fprintln(w, "  Presets: 1-full (one region, undoes a split), 2-horizontal (left/right), 2-vertical (top/bottom),")
	fmt.Fprintln(w, "           3-largetop, 3-largebottom,")
	fmt.Fprintln(w, "           3-largeleft, 3-largeright, 4-cross (2x2), 4-column")
	fmt.Fprintln(w)
	fmt.Fprintf(w, "Display orientation (%s):\n", orientationChoices())
	fmt.Fprintln(w, "  cyberhudctl [flags] display orientation <screen> <orientation>  # a screen change that swaps width and height waits for a restart")
	fmt.Fprintln(w, "  cyberhudctl [flags] display orientation <region> <orientation>  # turn one region now; save with freeze layout")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Display control (region addressing):")
	fmt.Fprintln(w, "  cyberhudctl [flags] display set <region> <mode> [key=value ...]")
	fmt.Fprintln(w, "  cyberhudctl [flags] display config <region> [key=value ...]")
	fmt.Fprintln(w, "  cyberhudctl [flags] display next <region>")
	fmt.Fprintln(w, "  cyberhudctl [flags] display prev <region>")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Policy:")
	fmt.Fprintln(w, "  cyberhudctl [flags] policy dump                      # dump all mode policies")
	fmt.Fprintln(w, "  cyberhudctl [flags] display policy <mode|region>     # query single mode/region policy")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Persistence:")
	fmt.Fprintln(w, "  cyberhudctl [flags] freeze                           # save hardware config (daemon-side)")
	fmt.Fprintln(w, "  cyberhudctl [flags] freeze policy                    # save all mode policies (daemon-side)")
	fmt.Fprintln(w, "  cyberhudctl [flags] freeze layout                    # save sliced screen layouts to display.layout")
	fmt.Fprintln(w, "  cyberhudctl [flags] freeze orientation               # save screen orientations to display.orientation")
	fmt.Fprintln(w, "  cyberhudctl [flags] freeze bindings                  # save the input bindings and gesture timing")
	fmt.Fprintln(w, "  cyberhudctl [flags] freeze all                       # save policies, layouts (with region modes), orientations and bindings")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Input bindings (a gesture on a panel input invokes an action):")
	fmt.Fprintln(w, "  cyberhudctl [flags] input list                       # the panel's inputs")
	fmt.Fprintln(w, "  cyberhudctl [flags] input actions                    # every bindable target")
	fmt.Fprintln(w, "  cyberhudctl [flags] input bindings                   # the live bindings")
	fmt.Fprintln(w, "  cyberhudctl [flags] input bind <input> <press|long|double> <target>")
	fmt.Fprintln(w, "  cyberhudctl [flags] input unbind <input> <press|long|double>")
	fmt.Fprintln(w, "  cyberhudctl [flags] input timing [long=<ms>] [double=<ms>]")
	fmt.Fprintln(w, "  Targets: global:next, global:prev, global:pause, global:switch:<mode>,")
	fmt.Fprintln(w, "           active:<action> (the current mode's action), modeAction[<n>] (its action n),")
	fmt.Fprintln(w, "           <mode>:<action> (only while it is the current mode)")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Keyboard (needs cyberhudd -keyboard):")
	fmt.Fprintln(w, "  cyberhudctl [flags] keyboard [status]                # grab state, chord and keyboards")
	fmt.Fprintln(w, "  cyberhudctl [flags] keyboard grab                    # take the keyboards exclusively")
	fmt.Fprintln(w, "  cyberhudctl [flags] keyboard release                 # give them back to the host")
	fmt.Fprintln(w, "  cyberhudctl [flags] keyboard toggle")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Mode data commands:")
	fmt.Fprintln(w, "  cyberhudctl [flags] display ticker set <text>")
	fmt.Fprintln(w, "  cyberhudctl [flags] display ticker [key=value ...]")
	fmt.Fprintln(w, "  cyberhudctl [flags] display image set file <path>")
	fmt.Fprintln(w, "  cyberhudctl [flags] display image set base64 <data>")
	fmt.Fprintln(w, "  cyberhudctl [flags] display image clear")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Multi-command:")
	fmt.Fprintln(w, "  cyberhudctl [flags] display set main.0 clock ';' status")
	fmt.Fprintln(w, "  Each command is explicit; there is no client-side region context.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Panels (local, no daemon needed):")
	fmt.Fprintln(w, "  cyberhudctl list-panels                              # panel names the -panel flag accepts")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Advanced:")
	fmt.Fprintln(w, "  cyberhudctl [flags] raw <line...>                    # send raw protocol line")
	fmt.Fprintln(w, "  cyberhudctl [flags] help modes                       # query daemon mode help")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Region reference:")
	fmt.Fprintln(w, "  Use <surface>.<index> notation (e.g., main.0, left-aux.0, main.2 on a sliced screen)")
	fmt.Fprintln(w, "  Or a region's alias, if it has one")
	fmt.Fprintln(w, "  Or bare integer for coordinator index (e.g., 0, 1, 2)")
	fmt.Fprintln(w, "  Run 'cyberhudctl display regions' to see available regions")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Flags:")
	fmt.Fprintln(w, "  -socket   Unix socket path (default /run/cyberhudd/console.sock)")
	fmt.Fprintln(w, "  -timeout  socket timeout (default 2s)")
}

// inputCommand routes "input <sub> ..." to its protocol command.
func inputCommand(args []string) (string, bool, error) {
	usage := errors.New("usage: input <list|actions|bindings|bind|unbind|timing> ...")
	if len(args) == 0 {
		return "", false, usage
	}
	sub := strings.ToLower(args[0])
	if sub != "timing" {
		spec, known := inputArgs[sub]
		if !known {
			return "", false, usage
		}
		if len(args) != spec.n {
			return "", false, fmt.Errorf("usage: %s", spec.usage)
		}
	}
	parts := make([]string, 0, len(args)+1)
	parts = append(parts, "input")
	for _, a := range args {
		parts = append(parts, strings.TrimSpace(a))
	}
	return strings.Join(parts, " "), false, nil
}

// inputArgs is, for each input sub-command with a fixed argument count, that
// count (the sub-command included) and its usage line.
var inputArgs = map[string]struct {
	n     int
	usage string
}{
	"list":     {1, "input list"},
	"actions":  {1, "input actions"},
	"bindings": {1, "input bindings"},
	"bind":     {4, "input bind <input> <press|long|double> <target>"},
	"unbind":   {3, "input unbind <input> <press|long|double>"},
}

// runLocal runs a command protocolCommand marked local, without the daemon.
func runLocal(args []string, out io.Writer) {
	switch strings.ToLower(args[0]) {
	case "list-panels":
		for _, name := range panels.Names() {
			fmt.Fprintln(out, name)
		}
	}
}

// protocolCommand routes CLI args to a protocol command string.
// Returns the command string, whether it was handled locally (no send needed), and any error.
func protocolCommand(args []string) (string, bool, error) {
	if len(args) == 0 {
		return "", false, errors.New("missing command")
	}
	switch strings.ToLower(args[0]) {
	case "status":
		if len(args) != 1 {
			return "", false, errors.New("usage: status")
		}
		return "status", false, nil

	case "stemma":
		if len(args) < 2 {
			return "", false, errors.New("usage: stemma status")
		}
		sub := strings.ToLower(args[1])
		switch sub {
		case "status":
			if len(args) != 2 {
				return "", false, errors.New("usage: stemma status")
			}
			return "stemma status", false, nil
		default:
			return "", false, errors.New("usage: stemma status")
		}

	case "gpio":
		if len(args) < 2 {
			return "", false, errors.New("usage: gpio <status|set|in|pins> ...")
		}
		sub := strings.ToLower(args[1])
		switch sub {
		case "status":
			if len(args) != 2 {
				return "", false, errors.New("usage: gpio status")
			}
			return "gpio status", false, nil
		case "pins":
			if len(args) != 2 {
				return "", false, errors.New("usage: gpio pins")
			}
			return "gpio pins", false, nil
		case "in":
			if len(args) != 3 {
				return "", false, errors.New("usage: gpio in <pin>")
			}
			if _, err := strconv.Atoi(args[2]); err != nil {
				return "", false, errors.New("pin must be an integer")
			}
			return "gpio in " + args[2], false, nil
		case "set":
			if len(args) != 4 {
				return "", false, errors.New("usage: gpio set <pin> <0|1>")
			}
			if _, err := strconv.Atoi(args[2]); err != nil {
				return "", false, errors.New("pin must be an integer")
			}
			if args[3] != "0" && args[3] != "1" {
				return "", false, errors.New("level must be 0 or 1")
			}
			return "gpio set " + args[2] + " " + args[3], false, nil
		default:
			return "", false, errors.New("usage: gpio <status|set|in|pins> ...")
		}

	case "display":
		if len(args) < 2 {
			return "", false, errors.New("usage: display <regions|geometry|screens|presets|status|modes|layout|orientation|set|config|next|prev|policy|...> ...")
		}
		sub := strings.ToLower(args[1])
		switch sub {
		case "regions":
			if len(args) != 2 {
				return "", false, errors.New("usage: display regions")
			}
			return "display regions", false, nil
		case "status", "list", "modes", "geometry", "screens", "presets":
			if len(args) != 2 {
				return "", false, fmt.Errorf("usage: display %s", sub)
			}
			return "display " + sub, false, nil
		case "layout":
			if len(args) != 4 {
				return "", false, errors.New("usage: display layout <screen> <preset>")
			}
			return "display layout " + strings.ToLower(strings.TrimSpace(args[2])) + " " + strings.ToLower(strings.TrimSpace(args[3])), false, nil
		case "orientation":
			if len(args) != 4 {
				return "", false, errors.New("usage: display orientation <screen|region> <" + orientationChoices() + ">")
			}
			return "display orientation " + strings.ToLower(strings.TrimSpace(args[2])) + " " + strings.ToLower(strings.TrimSpace(args[3])), false, nil
		case "set":
			if len(args) < 4 {
				return "", false, errors.New("usage: display set <region> <mode> [key=value ...]")
			}
			if strings.TrimSpace(args[3]) == "" {
				return "", false, errors.New("mode must not be empty")
			}
			parts := []string{"display set", strings.ToLower(strings.TrimSpace(args[2])), strings.ToLower(strings.TrimSpace(args[3]))}
			for _, kv := range args[4:] {
				parts = append(parts, strings.TrimSpace(kv))
			}
			return strings.Join(parts, " "), false, nil
		case "config":
			if len(args) < 3 {
				return "", false, errors.New("usage: display config <region> [key=value ...]")
			}
			parts := []string{"display config", strings.ToLower(strings.TrimSpace(args[2]))}
			for _, kv := range args[3:] {
				parts = append(parts, strings.TrimSpace(kv))
			}
			return strings.Join(parts, " "), false, nil
		case "next", "prev":
			if len(args) != 3 {
				return "", false, fmt.Errorf("usage: display %s <region>", sub)
			}
			return "display " + sub + " " + strings.ToLower(strings.TrimSpace(args[2])), false, nil
		case "policy":
			// display policy <mode|region>
			if len(args) < 3 {
				return "", false, errors.New("usage: display policy <mode|region>")
			}
			parts := []string{"display policy"}
			for _, a := range args[2:] {
				parts = append(parts, strings.TrimSpace(a))
			}
			return strings.Join(parts, " "), false, nil
		default:
			// Mode-specific sub-commands: "display <mode> [args...]"
			// e.g., "display ticker set hello", "display image clear"
			parts := make([]string, 0, len(args))
			parts = append(parts, "display")
			for _, a := range args[1:] {
				parts = append(parts, strings.TrimSpace(a))
			}
			return strings.Join(parts, " "), false, nil
		}

	case "freeze":
		// "freeze" or "freeze policy" — both are protocol commands sent to daemon
		if len(args) == 1 {
			return "freeze", false, nil
		}
		if len(args) == 2 && strings.ToLower(args[1]) == "policy" {
			return "freeze policy", false, nil
		}
		if len(args) == 2 && strings.ToLower(args[1]) == "layout" {
			return "freeze layout", false, nil
		}
		if len(args) == 2 && strings.ToLower(args[1]) == "orientation" {
			return "freeze orientation", false, nil
		}
		if len(args) == 2 && strings.ToLower(args[1]) == "bindings" {
			return "freeze bindings", false, nil
		}
		if len(args) == 2 && strings.ToLower(args[1]) == "all" {
			return "freeze all", false, nil
		}
		return "", false, errors.New("usage: freeze | freeze policy | freeze layout | freeze orientation | freeze bindings | freeze all")

	case "input":
		return inputCommand(args[1:])

	case "keyboard":
		usage := errors.New("usage: keyboard [status|grab|release|toggle]")
		switch len(args) {
		case 1:
			return "keyboard", false, nil
		case 2:
			switch sub := strings.ToLower(args[1]); sub {
			case "status", "grab", "release", "toggle":
				return "keyboard " + sub, false, nil
			}
		}
		return "", false, usage

	case "policy":
		if len(args) < 2 {
			return "", false, errors.New("usage: policy dump")
		}
		sub := strings.ToLower(args[1])
		switch sub {
		case "dump":
			if len(args) != 2 {
				return "", false, errors.New("usage: policy dump")
			}
			return "policy dump", false, nil
		default:
			return "", false, errors.New("usage: policy dump")
		}

	case "list-panels":
		if len(args) != 1 {
			return "", false, errors.New("usage: list-panels")
		}
		return "", true, nil

	case "raw":
		if len(args) < 2 {
			return "", false, errors.New("usage: raw <line...>")
		}
		return strings.Join(args[1:], " "), false, nil

	case "help":
		if len(args) < 2 {
			return "", false, errors.New("usage: help modes")
		}
		return strings.Join(args, " "), false, nil

	default:
		return "", false, fmt.Errorf("unknown command %q; see usage", args[0])
	}
}

// displayText is a response as cyberhudctl prints it: one line per response
// line, trimmed.
func displayText(resp consoleproto.Response) string {
	lines := resp.Lines()
	for i, l := range lines {
		lines[i] = strings.TrimSpace(l)
	}
	return strings.Join(lines, "\n")
}

func formatResponseForDisplay(cmd string, resp consoleproto.Response) string {
	if resp.OK && strings.EqualFold(strings.TrimSpace(cmd), "help modes") {
		if pretty := formatHelpModes(consoleproto.ParseHelpModes(resp)); pretty != "" {
			return pretty
		}
	}
	return displayText(resp)
}

// formatHelpModes renders a "help modes" response for reading, or "" when
// it lists no commands.
func formatHelpModes(cmds []consoleproto.HelpCommand) string {
	var b strings.Builder
	n := 0
	for _, cmd := range cmds {
		if cmd.Verb == "" {
			continue
		}
		if n == 0 {
			b.WriteString("Mode Commands:\n")
		} else {
			b.WriteByte('\n')
		}
		n++
		var title, scope string
		var options []consoleproto.OptionRow
		if cmd.Mode != nil {
			title, scope, options = cmd.Mode.Title, cmd.Mode.Scope, cmd.Mode.Options
		}
		fmt.Fprintf(&b, "- %s", cmd.Verb)
		if title != "" || scope != "" {
			fmt.Fprintf(&b, " (%s", title)
			if scope != "" {
				fmt.Fprintf(&b, ", scope=%s", scope)
			}
			b.WriteString(")")
		}
		b.WriteByte('\n')
		if cmd.Summary != "" {
			fmt.Fprintf(&b, "  %s\n", cmd.Summary)
		}
		if cmd.Usage != "" {
			fmt.Fprintf(&b, "  usage: %s\n", cmd.Usage)
		}
		var shown []consoleproto.OptionRow
		for _, opt := range options {
			if opt.Key != "" {
				shown = append(shown, opt)
			}
		}
		if len(shown) > 0 {
			b.WriteString("  options:\n")
			for _, opt := range shown {
				fmt.Fprintf(&b, "    - %s (%s, default=%s): %s\n", opt.Key, opt.Type, opt.Default, opt.Summary)
			}
		}
	}
	return strings.TrimRight(b.String(), "\n")
}
