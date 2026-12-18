package catalog

import (
	"sort"
	"strings"
	"sync"

	"github.com/databeast/cyberhud/display/catalog/cmdutil"
)

// CommandHandler processes mode-specific console sub-commands.
type CommandHandler func(args []string) string

// CommandContext is where a console command applies; see cmdutil.CommandContext.
type CommandContext = cmdutil.CommandContext

// CommandDefinition describes a registered mode-specific console command verb.
type CommandDefinition struct {
	Verb    string
	Summary string
	Usage   string
	Handle  CommandHandler
	// HandleWith, when set, is used instead of Handle so the command sees the
	// console's context (for fitness notes). A cmdutil.CmdHandler provides
	// both: Handle: h.Handle, HandleWith: h.HandleWith.
	HandleWith func(args []string, ctx CommandContext) string
}

// Run handles args with ctx: through HandleWith when the command takes a
// context, otherwise through Handle.
func (d CommandDefinition) Run(args []string, ctx CommandContext) string {
	if d.HandleWith != nil {
		return d.HandleWith(args, ctx)
	}
	return d.Handle(args)
}

var (
	commandsMu sync.RWMutex
	commands   = map[string]CommandDefinition{}
)

// RegisterCommand publishes a mode-specific console command handler.
func RegisterCommand(def CommandDefinition) {
	def.Verb = strings.ToLower(strings.TrimSpace(def.Verb))
	if def.Verb == "" || def.Handle == nil {
		return
	}
	def.Summary = strings.TrimSpace(def.Summary)
	def.Usage = strings.TrimSpace(def.Usage)
	commandsMu.Lock()
	defer commandsMu.Unlock()
	commands[def.Verb] = def
}

// Command returns a registered command definition by verb.
func Command(verb string) (CommandDefinition, bool) {
	verb = strings.ToLower(strings.TrimSpace(verb))
	commandsMu.RLock()
	def, ok := commands[verb]
	commandsMu.RUnlock()
	if ok {
		return def, true
	}
	return generatedCommand(verb)
}

// Commands returns all command definitions ordered by verb, including the
// generated ones for defined modes that registered no command.
func Commands() []CommandDefinition {
	commandsMu.RLock()
	out := make([]CommandDefinition, 0, len(commands))
	for _, def := range commands {
		out = append(out, def)
	}
	commandsMu.RUnlock()
	for _, id := range IDs() {
		commandsMu.RLock()
		_, registered := commands[id]
		commandsMu.RUnlock()
		if registered {
			continue
		}
		if def, ok := generatedCommand(id); ok {
			out = append(out, def)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Verb < out[j].Verb
	})
	return out
}
