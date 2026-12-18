package ui

import (
	"github.com/databeast/cyberhud/display/region"
)

// Display is a panel's regions and the renderer that draws them. The daemon
// runs one and the snapshot harness captures one; both build it with
// NewDisplay, so a snapshot's region is constructed the way the daemon's is.
type Display struct {
	*region.PanelActivation
	Renderer *RegionRenderer
}

// NewDisplay activates the panel cfg describes (region.ActivatePanel), gives
// every region factory to construct its modes with, and builds the renderer
// the panel's render loop draws with.
func NewDisplay(cfg region.PanelActivationConfig, factory region.ModeFactory, inputMapper InputMapper, opts ...RegionRendererOption) (*Display, error) {
	activation, err := region.ActivatePanel(cfg)
	if err != nil {
		return nil, err
	}
	activation.RegionManager.SetModeFactory(factory)
	renderer := NewRegionRenderer(inputMapper, opts...)
	activation.RenderLoop.Apply(region.WithRenderer(renderer))
	return &Display{PanelActivation: activation, Renderer: renderer}, nil
}
