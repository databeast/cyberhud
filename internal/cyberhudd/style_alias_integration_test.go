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
		products := []string{panel.Name}
		for _, screen := range panel.Screens {
			products = append(products, panel.Name+"/"+screen.Name)
		}
		for _, product := range products {
			for _, alias := range style.AliasesForProduct(product) {
				def, ok := catalog.Describe(alias.Mode)
				if !ok {
					t.Errorf("%s: alias references unknown mode %q", product, alias.Mode)
					continue
				}
				var subs []string
				for _, option := range def.Options {
					if option.Key == "substyle" {
						subs = option.Allowed
						break
					}
				}
				if m := aliasSubstyle.FindStringSubmatch(alias.Style); m != nil && !slices.Contains(subs, m[1]) {
					t.Errorf("%s: mode %q alias %q has sub-style %q, not one of %v", product, alias.Mode, alias.Style, m[1], subs)
				}
			}
		}
	}
}
