package launch

import (
	"strconv"
	"strings"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/cmdutil"
	"github.com/databeast/cyberhud/display/modes/launch/source"
)

// cmdHandler is the CmdHandler for the "launch" command verb.
var cmdHandler = &cmdutil.CmdHandler{
	Verb: "launch",
	Keys: []cmdutil.KeyDef{
		{Name: "command", Validate: commandValidator},
		{Name: "on_exit", Validate: cmdutil.AllowedValidator(source.AllowedOnExit)},
		{Name: "restart_ms", Validate: cmdutil.IntValidator(1)},
		{Name: "lines", Validate: cmdutil.IntValidator(1)},
	},
	Get: func(key string) string {
		p := PolicySnapshot()
		switch key {
		case "command":
			return p.Command
		case "on_exit":
			return p.OnExit
		case "restart_ms":
			return strconv.Itoa(p.RestartMS)
		case "lines":
			return strconv.Itoa(p.MaxLines)
		}
		return ""
	},
	Apply: func(key, value string) {
		p := PolicySnapshot()
		switch key {
		case "command":
			p.Command = strings.TrimSpace(value)
		case "on_exit":
			p.OnExit = strings.ToLower(strings.TrimSpace(value))
		case "restart_ms":
			if n, err := strconv.Atoi(strings.TrimSpace(value)); err == nil {
				p.RestartMS = n
			}
		case "lines":
			if n, err := strconv.Atoi(strings.TrimSpace(value)); err == nil {
				p.MaxLines = n
			}
		}
		SetPolicy(p)
	},
}

// commandValidator accepts an empty command (nothing runs) or one that splits
// into an executable and arguments.
func commandValidator(value string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}
	if _, err := source.Split(value); err != nil {
		return "invalid command: " + err.Error()
	}
	return ""
}

func init() {
	catalog.Register(catalog.Definition{
		ID:       "launch",
		Title:    "Launch",
		Category: "Data",
		Scope:    "any",
		Summary:  "Runs a command while active and shows its stdout and stderr.",
		Order:    37,
		Options:  source.DefaultPolicy().Options(),
	})
	catalog.RegisterCommand(catalog.CommandDefinition{
		Verb:    "launch",
		Summary: "Inspect and configure the launched command.",
		Usage:   `launch [command="<path> [args...]"] [on_exit=<hold|restart>] [restart_ms=<n>] [lines=<n>] | launch clear`,
		Handle:  HandleCommand,
	})
}

// HandleCommand is the catalog command handler for the "launch" verb.
func HandleCommand(args []string) string {
	if len(args) > 0 && strings.ToLower(args[0]) == "clear" {
		source.Clear()
		return "OK launch cleared"
	}
	return cmdHandler.Handle(args)
}
