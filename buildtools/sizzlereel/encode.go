package main

import (
	"fmt"
	"image"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"sync"
	"time"
)

// fps is the video's frame rate; frameInterval one frame. The snapshot GIFs
// step at 33 ms, so 30 fps shows every GIF frame.
const (
	fps           = 30
	frameInterval = time.Second / fps
)

// encoder streams raw RGBA frames into FFmpeg, which encodes the video.
type encoder struct {
	cmd *exec.Cmd
	in  io.WriteCloser
	w   image.Point
}

// newEncoder starts FFmpeg writing an H.264 MP4 of w x h frames to path. The
// encode is tuned for flat, hard-edged pixel art; yuv420p keeps the video
// playable in every browser.
func newEncoder(path string, w, h int) (*encoder, error) {
	cmd := exec.Command("ffmpeg", "-hide_banner", "-loglevel", "error", "-y",
		"-f", "rawvideo", "-pix_fmt", "rgba",
		"-s", fmt.Sprintf("%dx%d", w, h), "-r", strconv.Itoa(fps), "-i", "-",
		"-c:v", "libx264", "-preset", "slow", "-crf", "16", "-tune", "animation",
		"-pix_fmt", "yuv420p", "-movflags", "+faststart",
		path)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start ffmpeg: %w", err)
	}
	return &encoder{cmd: cmd, in: in, w: image.Pt(w, h)}, nil
}

func (e *encoder) write(img *image.RGBA) error {
	if img.Rect.Size() != e.w || img.Stride != e.w.X*4 {
		return fmt.Errorf("frame is %v, video is %v", img.Rect.Size(), e.w)
	}
	_, err := e.in.Write(img.Pix)
	return err
}

func (e *encoder) close() error {
	if err := e.in.Close(); err != nil {
		return err
	}
	return e.cmd.Wait()
}

func (e *encoder) abort() {
	_ = e.in.Close()
	_ = e.cmd.Process.Kill()
	_ = e.cmd.Wait()
}

// segment is a run of frames, each a pure function of its index, so frames
// render in parallel and are written in order.
type segment struct {
	frames int
	render func(i int) *image.RGBA
}

// renderer writes segments to the encoder, rendering a window of frames at a
// time across every CPU. The first error stops all further work.
type renderer struct {
	enc    *encoder
	frames int
	err    error
}

func newRenderer(enc *encoder) *renderer { return &renderer{enc: enc} }

func (r *renderer) segment(name string, s segment) {
	if r.err != nil {
		return
	}
	window := runtime.NumCPU() * 2
	buf := make([]*image.RGBA, window)
	for base := 0; base < s.frames; base += window {
		n := min(window, s.frames-base)
		var wg sync.WaitGroup
		for k := 0; k < n; k++ {
			wg.Add(1)
			go func(k int) {
				defer wg.Done()
				buf[k] = s.render(base + k)
			}(k)
		}
		wg.Wait()
		for k := 0; k < n; k++ {
			if err := r.enc.write(buf[k]); err != nil {
				r.err = fmt.Errorf("%s frame %d: %w", name, base+k, err)
				return
			}
		}
	}
	r.frames += s.frames
}
