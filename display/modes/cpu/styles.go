package cpu

import (
	"fmt"
	"regexp"

	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// styleNamePattern is the regex every registered cpu style name must match:
// <capability>-<WxH>[-<sub-style>]. The plain name builds the default
// sub-style.
var styleNamePattern = regexp.MustCompile(`^(mono-fast-|mono-slow-|grayscale-fast-|grayscale-slow-|color-fast-|color-slow-)\d+x\d+(-(cores-bars|combined-gauge))?$`)

func init() {
	for _, s := range cpuRegistry.Enumerate() {
		if !styleNamePattern.MatchString(s.Name()) {
			panic(fmt.Sprintf("cpu: invalid style name %q does not match expected pattern %s", s.Name(), styleNamePattern.String()))
		}
	}
}

// RegistryEnumerate exposes registered cpu styles for snapshot tests.
func RegistryEnumerate() []style.Style[source.Snapshot, source.Policy] {
	return cpuRegistry.Enumerate()
}
