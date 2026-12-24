package cycle

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/cmdutil"
)

// The scene list is edited through a sub-command, so it reaches the policy
// state and is added here rather than in the Spec.
func init() {
	policy.Subcommand("scene", handleScene)
}

const sceneUsage = "ERR usage: cycle scene add <name> modes=<id,id,...> [interval=<duration>] | scene remove <name> | scene use <name|default> | scene list"

// applied fires the policy-change bridge, so `freeze policy` captures the edit
// the same way it captures a key=value one, and returns reply.
func applied(reply string) string {
	if cmdutil.OnApplied != nil {
		cmdutil.OnApplied(ModeID)
	}
	return reply
}

func handleScene(args []string) string {
	if len(args) == 0 {
		return sceneUsage
	}
	rest := args[1:]
	switch strings.ToLower(args[0]) {
	case "add":
		return handleSceneAdd(rest)
	case "remove":
		return handleSceneRemove(rest)
	case "use":
		return handleSceneUse(rest)
	case "list":
		return handleSceneList()
	}
	return sceneUsage
}

func handleSceneAdd(args []string) string {
	if len(args) == 0 {
		return sceneUsage
	}
	sc := Scene{Name: args[0]}
	if !validSceneName(sc.Name) {
		return fmt.Sprintf("ERR bad scene name %q: use letters, digits, - and _ (not %q)", sc.Name, defaultSceneName)
	}
	for _, tok := range args[1:] {
		key, value, ok := strings.Cut(tok, "=")
		if !ok {
			return fmt.Sprintf("ERR expected key=value, got %q", tok)
		}
		switch strings.ToLower(key) {
		case "modes":
			sc.Modes = dedup(splitModes(value))
			for _, m := range sc.Modes {
				if _, known := catalog.Describe(m); !known || strings.EqualFold(m, ModeID) {
					return fmt.Sprintf("ERR modes: %q is not a mode a scene can hold", m)
				}
			}
		case "interval":
			d, err := time.ParseDuration(strings.TrimSpace(value))
			if err != nil || d < MinInterval {
				return fmt.Sprintf("ERR interval: must be a duration of at least %v", MinInterval)
			}
			sc.Interval = d
		default:
			return fmt.Sprintf("ERR unknown key %q (modes, interval)", key)
		}
	}
	policy.Update(func(p *Policy) {
		scenes := slices.Clone(p.Scenes)
		for i, s := range scenes {
			if strings.EqualFold(s.Name, sc.Name) {
				scenes[i] = sc
				p.Scenes = scenes
				return
			}
		}
		p.Scenes = append(scenes, sc)
	})
	if _, ok := GetPolicy().scene(sc.Name); !ok {
		return fmt.Sprintf("ERR scene %q was not kept: at most %d scenes", sc.Name, maxScenes)
	}
	return applied(fmt.Sprintf("OK cycle scenes=%d", len(GetPolicy().Scenes)))
}

func handleSceneRemove(args []string) string {
	if len(args) != 1 {
		return sceneUsage
	}
	removed := false
	policy.Update(func(p *Policy) {
		scenes := slices.DeleteFunc(slices.Clone(p.Scenes), func(s Scene) bool {
			if strings.EqualFold(s.Name, args[0]) {
				removed = true
				return true
			}
			return false
		})
		p.Scenes = scenes
	})
	if !removed {
		return fmt.Sprintf("ERR no scene %q", args[0])
	}
	return applied(fmt.Sprintf("OK cycle scenes=%d", len(GetPolicy().Scenes)))
}

func handleSceneUse(args []string) string {
	if len(args) != 1 {
		return sceneUsage
	}
	name := args[0]
	if strings.EqualFold(name, defaultSceneName) {
		name = ""
	} else if _, ok := GetPolicy().scene(name); !ok {
		return fmt.Sprintf("ERR no scene %q", name)
	}
	policy.Update(func(p *Policy) { p.Scene = name })
	return applied(fmt.Sprintf("OK cycle scene=%s", sceneLabel(GetPolicy().Scene)))
}

func handleSceneList() string {
	p := GetPolicy()
	var b strings.Builder
	fmt.Fprintf(&b, "OK cycle scene=%s scenes=%d", sceneLabel(p.Scene), len(p.Scenes))
	for _, s := range p.Scenes {
		fmt.Fprintf(&b, " [%s] modes=%s", s.Name, strings.Join(s.Modes, ","))
		if s.Interval > 0 {
			fmt.Fprintf(&b, " interval=%s", s.Interval)
		}
	}
	return b.String()
}

// sceneLabel is the active scene as the console shows it.
func sceneLabel(scene string) string {
	if scene == "" {
		return defaultSceneName
	}
	return scene
}
