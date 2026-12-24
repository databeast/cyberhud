package audio

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"net"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// fakeServer is a one-connection stand-in for a PulseAudio server. It
// answers the commands this package sends and records what it was asked.
type fakeServer struct {
	t    *testing.T
	ln   net.Listener
	conn net.Conn
	wmu  sync.Mutex

	mu      sync.Mutex
	source  string
	uploads map[string][]byte // sample name -> uploaded bytes
	byIndex map[uint32]string // upload stream index -> sample name
	played  []playedSample
	removed []string
	deleted []uint32
}

type playedSample struct {
	name   string
	volume uint32
}

const (
	fakeRecordIndex = 7
	fakeUploadBase  = 100
)

func newFakeServer(t *testing.T) (*fakeServer, string) {
	t.Helper()
	sock := filepath.Join(t.TempDir(), "native")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Skipf("unix sockets unavailable: %v", err)
	}
	s := &fakeServer{
		t:       t,
		ln:      ln,
		uploads: map[string][]byte{},
		byIndex: map[uint32]string{},
	}
	go s.serve()
	t.Cleanup(func() { ln.Close() })
	return s, sock
}

func (s *fakeServer) serve() {
	conn, err := s.ln.Accept()
	if err != nil {
		return
	}
	s.conn = conn
	defer conn.Close()
	var hdr [frameHeaderLen]byte
	for {
		if _, err := io.ReadFull(conn, hdr[:]); err != nil {
			return
		}
		n := binary.BigEndian.Uint32(hdr[0:4])
		channel := binary.BigEndian.Uint32(hdr[4:8])
		body := make([]byte, n)
		if _, err := io.ReadFull(conn, body); err != nil {
			return
		}
		if channel == controlChannel {
			s.command(body)
			continue
		}
		s.mu.Lock()
		name := s.byIndex[channel]
		s.uploads[name] = append(s.uploads[name], body...)
		s.mu.Unlock()
	}
}

func (s *fakeServer) send(channel uint32, payload []byte) {
	s.wmu.Lock()
	defer s.wmu.Unlock()
	s.conn.Write(appendFrame(nil, channel, payload))
}

func (s *fakeServer) reply(tag uint32, build func(*encoder)) {
	e := newCommand(opReply, tag)
	if build != nil {
		build(e)
	}
	s.send(controlChannel, e.b)
}

func (s *fakeServer) fail(tag, code uint32) {
	e := newCommand(opError, tag)
	e.u32(code)
	s.send(controlChannel, e.b)
}

func skipChannelMap(d *decoder) {
	d.expect('m')
	if n := d.take(1); n != nil {
		d.take(int(n[0]))
	}
}

func (s *fakeServer) command(body []byte) {
	d := &decoder{b: body}
	op, tag := d.u32(), d.u32()
	switch op {
	case opAuth:
		s.reply(tag, func(e *encoder) { e.u32(protocolVersion) })
	case opSetClientName:
		s.reply(tag, func(e *encoder) { e.u32(1) })
	case opGetServerInfo:
		s.reply(tag, func(e *encoder) {
			for _, v := range []string{"pulseaudio", "17.0", "user", "host"} {
				e.str(v)
			}
			e.sampleSpec(FormatS16LE, 2, 44100)
			e.str("alsa_out")
			e.str("alsa_in")
			e.u32(0)
		})
	case opCreateRecordStream:
		d.skipSampleSpec()
		skipChannelMap(d)
		d.u32()
		src := d.str()
		s.mu.Lock()
		s.source = src
		s.mu.Unlock()
		s.reply(tag, func(e *encoder) { e.u32(fakeRecordIndex); e.u32(1) })
		// Two stereo readings: the meter keeps the per-channel maximum.
		frame := make([]byte, 0, 16)
		for _, v := range []float32{0.25, 0.1, 0.5, -0.2} {
			frame = binary.LittleEndian.AppendUint32(frame, math.Float32bits(v))
		}
		s.send(fakeRecordIndex, frame)
	case opDeleteRecordStream:
		idx := d.u32()
		s.mu.Lock()
		s.deleted = append(s.deleted, idx)
		s.mu.Unlock()
		s.reply(tag, nil)
	case opCreateUploadStream:
		name := d.str()
		s.mu.Lock()
		idx := uint32(fakeUploadBase + len(s.byIndex))
		s.byIndex[idx] = name
		s.mu.Unlock()
		s.reply(tag, func(e *encoder) { e.u32(idx); e.u32(0) })
	case opFinishUploadStream, opDeleteUploadStream:
		s.reply(tag, nil)
	case opPlaySample:
		d.u32()
		d.str()
		vol := d.u32()
		name := d.str()
		s.mu.Lock()
		_, ok := s.uploads[name]
		if ok {
			s.played = append(s.played, playedSample{name, vol})
		}
		s.mu.Unlock()
		if !ok {
			s.fail(tag, 5)
			return
		}
		s.reply(tag, func(e *encoder) { e.u32(1) })
	case opRemoveSample:
		name := d.str()
		s.mu.Lock()
		s.removed = append(s.removed, name)
		delete(s.uploads, name)
		s.mu.Unlock()
		s.reply(tag, nil)
	default:
		s.fail(tag, 2)
	}
}

func openFake(t *testing.T) (*fakeServer, *Conn) {
	t.Helper()
	t.Setenv("PULSE_COOKIE", filepath.Join(t.TempDir(), "absent"))
	s, sock := newFakeServer(t)
	c, err := Open(Options{Socket: sock, Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { c.Close() })
	return s, c
}

func waitLevels(t *testing.T, m *Meter) []float32 {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if l := m.Levels(); l[0] != 0 || l[1] != 0 {
			return l
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("meter never reported a level")
	return nil
}

func TestMeterReadsPeaksFromDefaultMonitor(t *testing.T) {
	s, c := openFake(t)
	m, err := c.OpenMeter(MeterOptions{})
	if err != nil {
		t.Fatalf("OpenMeter: %v", err)
	}
	levels := waitLevels(t, m)
	if levels[0] != 0.5 || levels[1] != 0.2 {
		t.Fatalf("levels = %v, want [0.5 0.2]", levels)
	}
	s.mu.Lock()
	src := s.source
	s.mu.Unlock()
	if src != "alsa_out.monitor" {
		t.Fatalf("metered source %q, want alsa_out.monitor", src)
	}

	time.Sleep(staleAfter + 100*time.Millisecond)
	if l := m.Levels(); l[0] != 0 || l[1] != 0 {
		t.Fatalf("stale levels = %v, want zeroes", l)
	}

	if err := m.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	select {
	case <-m.Done():
	default:
		t.Fatal("Done not closed after Close")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.deleted) != 1 || s.deleted[0] != fakeRecordIndex {
		t.Fatalf("deleted streams = %v", s.deleted)
	}
}

func TestMeterStoppedWhenServerKillsStream(t *testing.T) {
	s, c := openFake(t)
	m, err := c.OpenMeter(MeterOptions{Channels: 1, Source: "custom"})
	if err != nil {
		t.Fatalf("OpenMeter: %v", err)
	}
	e := newCommand(opRecordStreamKilled, 0xFFFFFFFF)
	e.u32(fakeRecordIndex)
	s.send(controlChannel, e.b)
	select {
	case <-m.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("meter not stopped by killed-stream message")
	}
	if !errors.Is(m.Err(), Error(12)) {
		t.Fatalf("Err = %v, want entity killed", m.Err())
	}
}

func TestSoundsRegisterPlayAndCleanUp(t *testing.T) {
	s, c := openFake(t)

	small := Sound{Format: FormatS16LE, Channels: 2, Rate: 48000, Data: bytes.Repeat([]byte{1, 2, 3, 4}, 100)}
	big := Sound{Format: FormatU8, Channels: 1, Rate: 22050, Data: bytes.Repeat([]byte{9}, uploadChunk*2+17)}
	if err := c.Register("blip", small); err != nil {
		t.Fatalf("Register small: %v", err)
	}
	if err := c.Register("long", big); err != nil {
		t.Fatalf("Register big: %v", err)
	}

	s.mu.Lock()
	gotSmall := s.uploads[samplePrefix+"blip"]
	gotBig := s.uploads[samplePrefix+"long"]
	s.mu.Unlock()
	if !bytes.Equal(gotSmall, small.Data) || !bytes.Equal(gotBig, big.Data) {
		t.Fatalf("uploaded data differs: small %d/%d bytes, big %d/%d bytes",
			len(gotSmall), len(small.Data), len(gotBig), len(big.Data))
	}

	if err := c.Play("blip"); err != nil {
		t.Fatalf("Play: %v", err)
	}
	if err := c.PlayVolume("blip", 0.5); err != nil {
		t.Fatalf("PlayVolume: %v", err)
	}
	s.mu.Lock()
	played := append([]playedSample(nil), s.played...)
	s.mu.Unlock()
	if len(played) != 2 || played[0].volume != undefinedIndex || played[1].volume != Volume(0.5).wire() {
		t.Fatalf("played = %+v", played)
	}

	var se Error
	if err := c.Play("missing"); !errors.As(err, &se) || se != 5 {
		t.Fatalf("Play(missing) = %v, want server error 5", err)
	}

	if err := c.Unregister("blip"); err != nil {
		t.Fatalf("Unregister: %v", err)
	}
	if err := c.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	want := []string{samplePrefix + "blip", samplePrefix + "long"}
	if len(s.removed) != 2 || s.removed[0] != want[0] || s.removed[1] != want[1] {
		t.Fatalf("removed = %v, want %v", s.removed, want)
	}
	if err := c.Play("blip"); !errors.Is(err, ErrClosed) {
		t.Fatalf("Play after Close = %v, want ErrClosed", err)
	}
}

func TestSoundValidate(t *testing.T) {
	ok := Sound{Format: FormatS16LE, Channels: 2, Rate: 44100, Data: make([]byte, 8)}
	if err := ok.validate(); err != nil {
		t.Fatalf("valid sound rejected: %v", err)
	}
	bad := map[string]Sound{
		"format":   {Format: 99, Channels: 2, Rate: 44100, Data: make([]byte, 8)},
		"channels": {Format: FormatS16LE, Channels: 3, Rate: 44100, Data: make([]byte, 8)},
		"rate":     {Format: FormatS16LE, Channels: 2, Rate: 0, Data: make([]byte, 8)},
		"empty":    {Format: FormatS16LE, Channels: 2, Rate: 44100},
		"partial":  {Format: FormatS16LE, Channels: 2, Rate: 44100, Data: make([]byte, 6)},
	}
	for name, s := range bad {
		if s.validate() == nil {
			t.Errorf("%s: invalid sound accepted", name)
		}
	}
}

func TestVolumeWire(t *testing.T) {
	if got := Volume(1).wire(); got != 0x10000 {
		t.Fatalf("full volume = %#x", got)
	}
	if got := Volume(0).wire(); got != 0 {
		t.Fatalf("zero volume = %#x", got)
	}
	if Volume(2).wire() != Volume(1).wire() {
		t.Fatal("volume above 1 not clamped")
	}
}

func TestSocketCandidates(t *testing.T) {
	t.Setenv("PULSE_SERVER", "unix:/a/native tcp:host:4713 /b/native")
	got := socketCandidates("")
	if len(got) != 2 || got[0] != "/a/native" || got[1] != "/b/native" {
		t.Fatalf("PULSE_SERVER candidates = %v", got)
	}
	if got := socketCandidates("/x"); len(got) != 1 || got[0] != "/x" {
		t.Fatalf("explicit candidates = %v", got)
	}
	t.Setenv("PULSE_SERVER", "")
	t.Setenv("XDG_RUNTIME_DIR", "/run/user/1000")
	got = socketCandidates("")
	if len(got) != 2 || got[0] != "/run/user/1000/pulse/native" || got[1] != "/run/pulse/native" {
		t.Fatalf("default candidates = %v", got)
	}
}

func TestOpenWithoutServer(t *testing.T) {
	_, err := Open(Options{Socket: filepath.Join(t.TempDir(), "none")})
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("Open = %v, want ErrUnavailable", err)
	}
}
