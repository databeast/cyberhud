package storage

import (
	"time"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

func init() {
	displaymodes.RegisterFactory("storage", newInstance)
}

// instance implements modeapi.ModeInstance for the storage mode.
// It manages the filesystem sampler lifecycle via Activate/Deactivate.
type instance struct {
	displaymodes.PanelHints
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: displaymodes.NewPanelHints(env)}
}

func (i *instance) ID() string { return "storage" }

// Activate starts the background filesystem sampling goroutine.
func (i *instance) Activate() {
	source.Activate(
		func() time.Duration { return GetPolicy().Refresh },
		func() bool { return GetPolicy().ShowAll },
	)
}

// Deactivate stops the background filesystem sampling goroutine.
func (i *instance) Deactivate() {
	source.Deactivate()
}

func (i *instance) ActionHandler() modeapi.Handler { return Handler{} }

func (i *instance) BuildView() style.ViewData {
	hints, _ := i.Hints()
	return buildView(hints)
}

func init() {
	catalog.Register(catalog.Definition{
		ID:       "storage",
		Title:    "Storage",
		Category: "System",
		Summary:  "Filesystem usage per mount with capacity bars and low-space alerts.",
		Order:    55,
		Options:  policy.Options(),
	})
}
