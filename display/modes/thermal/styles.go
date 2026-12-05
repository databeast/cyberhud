package thermal

import (
	"fmt"
	"regexp"
)

// styleNamePattern is the regex that all registered thermal style names must match.
// Format: <category_prefix><WxH>[-<variant>]
var styleNamePattern = regexp.MustCompile(`^(mono-fast-|mono-slow-|grayscale-fast-|grayscale-slow-|color-fast-|color-slow-)\d+x\d+(-[a-z0-9-]+)?$`)

func init() {
	for _, s := range thermalRegistry.Enumerate() {
		if !styleNamePattern.MatchString(s.Name()) {
			panic(fmt.Sprintf("thermal: invalid style name %q does not match expected pattern %s", s.Name(), styleNamePattern.String()))
		}
	}
}

// allowedStyleNames returns the list of registered style names for use in validators.
func allowedStyleNames() []string {
	styles := thermalRegistry.Enumerate()
	names := make([]string, len(styles))
	for i, s := range styles {
		names[i] = s.Name()
	}
	return names
}
