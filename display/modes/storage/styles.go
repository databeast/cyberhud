package storage

import (
	"fmt"
	"regexp"
)

// styleNamePattern is the regex every registered storage style name must match:
// <capability>-<WxH>[-<variant>] where variant is bars|focus. The plain name
// builds the default variant for its panel.
var styleNamePattern = regexp.MustCompile(`^(mono-fast-|mono-slow-|grayscale-fast-|grayscale-slow-|color-fast-|color-slow-)\d+x\d+(-(bars|focus))?$`)

func init() {
	for _, s := range storageRegistry.Enumerate() {
		if !styleNamePattern.MatchString(s.Name()) {
			panic(fmt.Sprintf("storage: invalid style name %q does not match expected pattern %s", s.Name(), styleNamePattern.String()))
		}
	}
}
