package menu

import (
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
	"github.com/databeast/cyberhud/runtime/host"
)

type Policy = source.Policy

func DefaultPolicy() Policy { return source.DefaultPolicy() }
func SetPolicy(p Policy)    { policy.Set(p) }
func GetPolicy() Policy     { return policy.Get() }

// BuildView renders the menu of every registered mode with the selection on
// the first entry.
func BuildView(hints textlayout.TextHints) style.ViewData {
	services := listServices()
	entriesFor := func(sub string) []source.Entry { return source.EntriesFor(sub, nil, services) }
	vd, _ := buildView(hints, entriesFor, 0, 0, source.NoNote)
	return vd
}

// MenuRegistryEnumerate exposes the registered menu styles.
func MenuRegistryEnumerate() []style.Style[source.MenuSnapshot] { return menuRegistry.Enumerate() }

// NewInstanceForTest builds a menu instance for env.
func NewInstanceForTest(env modeapi.Env) modeapi.ModeInstance { return newInstance(env) }

// SetServicesForTest replaces the service lister instances are built with,
// and returns a restore func.
func SetServicesForTest(list source.ServiceLister) (restore func()) {
	prev := listServices
	listServices = list
	return func() { listServices = prev }
}

// ReadServicesForTest lists the instance's services now, as a poll would.
func ReadServicesForTest(inst modeapi.ModeInstance) { inst.(*instance).services.Read() }

// SetServiceForTest replaces the unit control call and returns a restore func.
func SetServiceForTest(f func(host.Unit, host.ServiceAction) error) (restore func()) {
	prev := service
	service = f
	return func() { service = prev }
}

// SetPowerForTest replaces the host power call and returns a restore func.
func SetPowerForTest(f func(host.PowerAction) error) (restore func()) {
	prev := power
	power = f
	return func() { power = prev }
}
