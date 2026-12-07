package systemd

import (
	"fmt"
	"regexp"
)

// styleNamePattern is the regex every registered systemd style name must
// match: <capability>-<WxH>. Style names are user-visible (policy values,
// panel aliases), so a typo is caught at startup rather than shipped.
var styleNamePattern = regexp.MustCompile(`^(mono-fast-|mono-slow-|grayscale-fast-|grayscale-slow-|color-fast-|color-slow-)\d+x\d+$`)

func init() {
	for _, s := range systemdRegistry.Enumerate() {
		if !styleNamePattern.MatchString(s.Name()) {
			panic(fmt.Sprintf("systemd: invalid style name %q does not match expected pattern %s", s.Name(), styleNamePattern.String()))
		}
	}
}
