package qrcode

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/databeast/cyberhud/display/catalog/cmdutil"
	"github.com/databeast/cyberhud/display/modes/qrcode/source"
)

// cmdHandler is the shared CmdHandler for the "qrcode" command verb's
// key=value options. The code list is edited by the add, remove and clear
// sub-verbs, which HandleCommand peels off first.
var cmdHandler = &cmdutil.CmdHandler{
	Verb: "qrcode",
	Keys: []cmdutil.KeyDef{
		{Name: "style", Validate: cmdutil.AllowedValidator(qrRegistry.RegisteredNames())},
		{Name: "dwell_ms", Validate: func(v string) string {
			if _, err := source.ParseDwellMS(v); err != nil {
				return err.Error()
			}
			return ""
		}},
		{Name: "ec_level", Validate: cmdutil.AllowedValidator(source.AllowedECLevels)},
	},
	PostApply: fitnessNotesPostApply,
	Get: func(key string) string {
		p := GetPolicy()
		switch key {
		case "style":
			return p.Style
		case "dwell_ms":
			return strconv.FormatInt(p.Dwell.Milliseconds(), 10)
		case "ec_level":
			return string(p.ECLevel)
		}
		return ""
	},
	Apply: func(key, value string) {
		updatePolicy(func(p *source.Policy) {
			switch key {
			case "style":
				p.Style = strings.ToLower(strings.TrimSpace(value))
			case "dwell_ms":
				if d, err := source.ParseDwellMS(value); err == nil {
					p.Dwell = d
				}
			case "ec_level":
				p.ECLevel = source.ECLevel(strings.ToLower(strings.TrimSpace(value)))
			}
		})
	},
}

// commandUsage is the usage line for the verb.
func commandUsage() string {
	return "qrcode [style=<name>] [dwell_ms=<2000-600000>] [ec_level=<low|medium|quartile|high>] | " +
		"qrcode add <kind> label=<text> [field=value ...] | qrcode remove <number|label> | " +
		"qrcode clear | qrcode list | qrcode kinds"
}

// HandleCommand is the catalog command handler for the "qrcode" verb.
func HandleCommand(args []string) string {
	if len(args) == 0 {
		return cmdHandler.Handle(args)
	}
	switch strings.ToLower(args[0]) {
	case "add":
		return handleAdd(args[1:])
	case "remove":
		return handleRemove(args[1:])
	case "clear":
		updatePolicy(func(p *source.Policy) { p.Codes = nil })
		return applied("OK qrcode codes=0")
	case "list":
		return handleList()
	case "kinds":
		return handleKinds()
	}
	return cmdHandler.Handle(args)
}

// applied fires the policy-change bridge, so `freeze policy` captures the edit
// the same way it captures a key=value one, and returns reply.
func applied(reply string) string {
	if cmdutil.OnApplied != nil {
		cmdutil.OnApplied("qrcode")
	}
	return reply
}

// parseFields reads key=value tokens. The console splits its line on spaces
// with no quoting, so a token with no "=" continues the previous value:
// `label=Guest WiFi ssid=Guest Net` has label "Guest WiFi" and ssid "Guest Net".
func parseFields(tokens []string) (map[string]string, error) {
	fields := map[string]string{}
	last := ""
	for _, tok := range tokens {
		if k, v, ok := strings.Cut(tok, "="); ok && k != "" && !strings.ContainsAny(k, " ") {
			last = strings.ToLower(k)
			fields[last] = v
			continue
		}
		if last == "" {
			return nil, fmt.Errorf("expected key=value, got %q", tok)
		}
		fields[last] += " " + tok
	}
	return fields, nil
}

func handleAdd(args []string) string {
	if len(args) == 0 {
		return "ERR usage: qrcode add <kind> label=<text> [field=value ...]"
	}
	kind := source.Kind(strings.ToLower(args[0]))
	fields, err := parseFields(args[1:])
	if err != nil {
		return "ERR " + err.Error()
	}
	label := fields["label"]
	delete(fields, "label")
	code := source.Code{Label: source.Label(strings.TrimSpace(label)), Kind: kind, Fields: fields}
	if err := source.ValidateCode(code); err != nil {
		return "ERR " + err.Error()
	}
	// A fixed kind can be checked now. An auto kind reads the host, which may
	// legitimately not be ready yet (no WiFi at boot), so it is checked when shown.
	if spec, _ := source.LookupKind(kind); !spec.Auto {
		if _, err := spec.Build(fields); err != nil {
			return "ERR " + err.Error()
		}
	}
	updatePolicy(func(p *source.Policy) { p.Codes = append(p.Codes, code) })
	return applied(fmt.Sprintf("OK qrcode codes=%d", len(GetPolicy().Codes)))
}

func handleRemove(args []string) string {
	if len(args) == 0 {
		return "ERR usage: qrcode remove <number|label>"
	}
	target := strings.TrimSpace(strings.Join(args, " "))
	removed := false
	updatePolicy(func(p *source.Policy) {
		at := -1
		if n, err := strconv.Atoi(target); err == nil && n >= 1 && n <= len(p.Codes) {
			at = n - 1
		} else {
			for i, c := range p.Codes {
				if strings.EqualFold(string(c.Label), target) {
					at = i
					break
				}
			}
		}
		if at >= 0 {
			p.Codes = append(p.Codes[:at], p.Codes[at+1:]...)
			removed = true
		}
	})
	if !removed {
		return fmt.Sprintf("ERR no code %q", target)
	}
	return applied(fmt.Sprintf("OK qrcode codes=%d", len(GetPolicy().Codes)))
}

func handleList() string {
	codes := GetPolicy().Codes
	var b strings.Builder
	fmt.Fprintf(&b, "OK qrcode codes=%d", len(codes))
	for i, c := range codes {
		fmt.Fprintf(&b, " [%d] %s (%s)", i+1, c.Label, c.Kind)
	}
	return b.String()
}

func handleKinds() string {
	var b strings.Builder
	b.WriteString("OK qrcode kinds (* required, auto kinds read the device):")
	for _, k := range source.Kinds {
		fmt.Fprintf(&b, " %s", k.Kind)
		if k.Auto {
			b.WriteString("(auto)")
		}
		b.WriteString("[")
		for i, f := range k.Fields {
			if i > 0 {
				b.WriteString(",")
			}
			b.WriteString(f.Name)
			if f.Required {
				b.WriteString("*")
			}
		}
		b.WriteString("]")
	}
	return b.String()
}
