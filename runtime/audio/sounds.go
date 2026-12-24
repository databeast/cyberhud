package audio

import (
	"errors"
	"fmt"
	"math"
)

// Format is a PCM sample format.
type Format uint8

// Sample formats. Values are the protocol's sample format numbers.
const (
	FormatU8    Format = 0
	FormatS16LE Format = 3
	FormatF32LE Format = 5
	FormatS32LE Format = 7
)

// width is the size of one sample in bytes, or 0 for an unsupported format.
func (f Format) width() int {
	switch f {
	case FormatU8:
		return 1
	case FormatS16LE:
		return 2
	case FormatF32LE, FormatS32LE:
		return 4
	}
	return 0
}

// Volume is a linear playback gain: 0 is silent, 1 is the sound as recorded.
type Volume float64

// wire converts the gain to the protocol's cubic volume scale.
func (v Volume) wire() uint32 {
	const norm = 0x10000
	v = max(0, min(1, v))
	return uint32(math.Round(math.Cbrt(float64(v)) * norm))
}

// Sound is a short block of raw PCM audio, typically a UI sound effect
// embedded in the binary with go:embed.
type Sound struct {
	Format   Format
	Channels int // 1 or 2
	Rate     int // frames per second
	Data     []byte
}

const (
	maxSoundRate = 384000
	// uploadChunk is the size of each data frame sent for an upload.
	uploadChunk = 32 << 10
	// samplePrefix keeps registered names clear of the server's own samples.
	samplePrefix = "cyberhud."
)

func (s Sound) validate() error {
	w := s.Format.width()
	switch {
	case w == 0:
		return fmt.Errorf("audio: unsupported sound format %d", s.Format)
	case s.Channels < 1 || s.Channels > 2:
		return fmt.Errorf("audio: sound channels %d, want 1 or 2", s.Channels)
	case s.Rate < 1 || s.Rate > maxSoundRate:
		return fmt.Errorf("audio: sound rate %d out of range", s.Rate)
	case len(s.Data) == 0:
		return errors.New("audio: sound has no data")
	case len(s.Data)%(w*s.Channels) != 0:
		return fmt.Errorf("audio: sound data length %d is not a whole number of frames", len(s.Data))
	}
	return nil
}

// Register uploads s to the server's sample cache under name, replacing any
// sound this client registered with that name. Playing it afterwards costs
// one small request, whatever the sound's length.
func (c *Conn) Register(name string, s Sound) error {
	if name == "" {
		return errors.New("audio: empty sound name")
	}
	if err := s.validate(); err != nil {
		return err
	}
	full := samplePrefix + name

	d, err := c.request(opCreateUploadStream, func(e *encoder) {
		e.str(full)
		e.sampleSpec(s.Format, s.Channels, s.Rate)
		e.channelMap(channelMap(s.Channels))
		e.u32(uint32(len(s.Data)))
		e.propList(map[string]string{"media.name": name})
	})
	if err != nil {
		return err
	}
	index := d.u32()
	if d.err != nil {
		return d.err
	}

	for off := 0; off < len(s.Data); off += uploadChunk {
		end := min(off+uploadChunk, len(s.Data))
		if err := c.write(index, s.Data[off:end]); err != nil {
			return err
		}
	}
	if _, err := c.request(opFinishUploadStream, func(e *encoder) { e.u32(index) }); err != nil {
		_, _ = c.request(opDeleteUploadStream, func(e *encoder) { e.u32(index) })
		return err
	}

	c.mu.Lock()
	c.samples[name] = struct{}{}
	c.mu.Unlock()
	return nil
}

// Play plays a registered sound at its recorded volume on the default sink.
// It returns once the server has accepted the request, not when the sound
// ends.
func (c *Conn) Play(name string) error {
	return c.play(name, undefinedIndex)
}

// PlayVolume is [Conn.Play] at the given gain.
func (c *Conn) PlayVolume(name string, v Volume) error {
	return c.play(name, v.wire())
}

func (c *Conn) play(name string, volume uint32) error {
	_, err := c.request(opPlaySample, func(e *encoder) {
		e.u32(undefinedIndex) // sink index: by name
		e.str("")             // sink name: default
		e.u32(volume)
		e.str(samplePrefix + name)
		e.propList(map[string]string{"media.role": "event"})
	})
	return err
}

// Unregister removes a sound registered by this connection.
func (c *Conn) Unregister(name string) error {
	_, err := c.request(opRemoveSample, func(e *encoder) { e.str(samplePrefix + name) })
	c.mu.Lock()
	delete(c.samples, name)
	c.mu.Unlock()
	return err
}
