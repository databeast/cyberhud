package source

import (
	"errors"
	"testing"

	"github.com/databeast/cyberhud/runtime/host"
)

type stubGauge struct {
	name   string
	closed bool
}

func (g *stubGauge) Name() string { return g.name }
func (g *stubGauge) Read() (GaugeReading, error) {
	return GaugeReading{Voltage: 3.9}, nil
}
func (g *stubGauge) Close() error { g.closed = true; return nil }

func TestSamplerOpensReplacesAndClosesGauge(t *testing.T) {
	var opened []*stubGauge
	oldOpen := openGauge
	openGauge = func(c GaugeConfig) (Gauge, error) {
		g := &stubGauge{name: string(c.Chip)}
		opened = append(opened, g)
		return g, nil
	}
	t.Cleanup(func() {
		openGauge = oldOpen
		Configure(DefaultGaugeConfig())
		SetSampler(func() Reading { return Reading{} })
	})

	SetSampler(func() Reading { return Reading{At: t0} })
	if Latest().Battery.Present {
		t.Fatal("a battery appeared with no gauge configured")
	}

	Configure(GaugeConfig{Chip: GaugeINA219, Divider: 1})
	Advance(1)
	if b := Latest().Battery; !b.Present || b.Name != "ina219" || b.Voltage != 3.9 {
		t.Fatalf("battery after configuring the INA219 = %+v", b)
	}

	Configure(GaugeConfig{Chip: GaugeADS1115, Divider: 2})
	Advance(1)
	if len(opened) != 2 || !opened[0].closed || opened[1].closed {
		t.Fatalf("replacing the gauge must close the old one only: %+v", opened)
	}
	if b := Latest().Battery; b.Name != "ads1115" {
		t.Errorf("battery name = %q, want the new chip's", b.Name)
	}

	Advance(3)
	if len(opened) != 2 {
		t.Errorf("an unchanged config reopened the gauge: %d opens", len(opened))
	}

	Configure(DefaultGaugeConfig())
	Advance(1)
	if !opened[1].closed || Latest().Battery.Present {
		t.Errorf("removing the gauge must close it and drop the battery: %+v", Latest().Battery)
	}
}

func TestSamplerRetriesGaugeThatFailedToOpen(t *testing.T) {
	attempts := 0
	oldOpen := openGauge
	openGauge = func(c GaugeConfig) (Gauge, error) {
		attempts++
		if attempts == 1 {
			return nil, errors.New("no such device")
		}
		return &stubGauge{name: string(c.Chip)}, nil
	}
	t.Cleanup(func() {
		openGauge = oldOpen
		Configure(DefaultGaugeConfig())
		SetSampler(func() Reading { return Reading{} })
	})

	SetSampler(func() Reading { return Reading{At: t0} })
	Configure(GaugeConfig{Chip: GaugeMAX17048})
	Advance(1)
	if attempts != 1 || Latest().Battery.Present {
		t.Fatalf("first open: attempts=%d battery=%+v", attempts, Latest().Battery)
	}

	Advance(gaugeRetrySamples - 2)
	if attempts != 1 {
		t.Fatalf("retried after %d samples, before the retry interval", gaugeRetrySamples-2)
	}
	Advance(2)
	if attempts != 2 || !Latest().Battery.Present {
		t.Errorf("retry: attempts=%d battery=%+v", attempts, Latest().Battery)
	}
}

func TestGaugeConfig(t *testing.T) {
	if DefaultGaugeConfig().Enabled() {
		t.Error("the default config must have no gauge")
	}
	if !(GaugeConfig{Chip: GaugeMCP3008}).Enabled() {
		t.Error("an MCP3008 config is a gauge")
	}
	if got := addrOr(0, 0x40); got != 0x40 {
		t.Errorf("addrOr default = %#x", got)
	}
	if got := addrOr(0x41, 0x40); got != 0x41 {
		t.Errorf("addrOr set = %#x", got)
	}
	if got := dividerOf(GaugeConfig{}); got != 1 {
		t.Errorf("unset divider = %v, want 1", got)
	}
	if got := volts(3_300_000_000); got != host.Volts(3.3) {
		t.Errorf("volts(3.3e9 nV) = %v", got)
	}
}
