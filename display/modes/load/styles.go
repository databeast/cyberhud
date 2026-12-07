package load

import (
	"fmt"
	"regexp"

	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/style"
)

// styleNamePattern is the regex every registered load style name must match:
// <capability>-<WxH>. The mode has one look, so there is no variant suffix.
var styleNamePattern = regexp.MustCompile(`^(mono-fast-|mono-slow-|grayscale-fast-|grayscale-slow-|color-fast-|color-slow-)\d+x\d+$`)

func init() {
	for _, s := range loadRegistry.Enumerate() {
		if !styleNamePattern.MatchString(s.Name()) {
			panic(fmt.Sprintf("load: invalid style name %q does not match expected pattern %s", s.Name(), styleNamePattern.String()))
		}
	}
}

// RegistryEnumerate exposes registered load styles for snapshot tests.
func RegistryEnumerate() []style.Style[source.Snapshot, source.Policy] {
	return loadRegistry.Enumerate()
}
