package cyberhudd

import (
	"regexp"
	"slices"
	"testing"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/hardware/panels"
)

// aliasSubstyle is the sub-style a grid style name carries
// ("color-fast-240x240-overview" -> "overview"), or "" for none.
var aliasSubstyle = regexp.MustCompile(`^(?:mono|grayscale|color)-(?:slow|fast)-[0-9]+x[0-9]+-(.+)$`)

// Every panel alias names a registered mode, and a sub-style that mode
// publishes. Each mode's own tests check its aliases resolve and fit.
func TestPanelStyleAliases(t *testing.T) {
	for _, panel := range panels.All() {
		screens := []string{""}
		for _, screen := range panel.Screens {
			screens = append(screens, screen.Name)
		}
		for _, screen := range screens {
			for _, def := range catalog.Definitions() {
				aliasStyle, ok := style.LookupCompound(panel.Name, screen, def.ID)
				if !ok {
					continue
				}
				var subs []string
				for _, option := range def.Options {
					if option.Key == "substyle" {
						subs = option.Allowed
						break
					}
				}
				if m := aliasSubstyle.FindStringSubmatch(aliasStyle); m != nil && !slices.Contains(subs, m[1]) {
					t.Errorf("%s/%s: mode %q alias %q has sub-style %q, not one of %v", panel.Name, screen, def.ID, aliasStyle, m[1], subs)
				}
			}
		}
	}
}
