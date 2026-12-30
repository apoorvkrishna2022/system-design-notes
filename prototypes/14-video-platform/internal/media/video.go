// Package media is a toy video format, so that splitting and transcoding have
// real bytes and real failure modes without a real codec.
//
//	header: "RAWV" | height uint16 | fps uint16
//	frame:  type 'I' or 'P' | payload length uint32 | payload
//
// An I-frame is a complete picture. A P-frame only stores changes from the
// previous frame, so it cannot be decoded on its own. A GOP (group of
// pictures) is one I-frame plus the P-frames that depend on it.
package media

import (
	"encoding/binary"
	"fmt"
	"time"

	"prototypes/14-video-platform/internal/domain"
)

type Frame struct {
	Type    byte
	Payload []byte
}

type Video struct {
	Height, FPS int
	Frames      []Frame
}

// Make generates a source "recording" with an I-frame every gop frames.
func Make(seconds, height, fps, gop int) Video {
	v := Video{Height: height, FPS: fps}
	for i := 0; i < seconds*fps; i++ {
		f := Frame{Type: 'P', Payload: make([]byte, 200)}
		if i%gop == 0 {
			f = Frame{Type: 'I', Payload: make([]byte, 900)}
		}
		for j := range f.Payload {
			f.Payload[j] = byte(i + j/7)
		}
		v.Frames = append(v.Frames, f)
	}
	return v
}

func (v Video) Seconds() float64 { return float64(len(v.Frames)) / float64(v.FPS) }

func (v Video) Encode() []byte {
	out := []byte("RAWV")
	out = binary.BigEndian.AppendUint16(out, uint16(v.Height))
	out = binary.BigEndian.AppendUint16(out, uint16(v.FPS))
	for _, f := range v.Frames {
		out = append(out, f.Type)
		out = binary.BigEndian.AppendUint32(out, uint32(len(f.Payload)))
		out = append(out, f.Payload...)
	}
	return out
}

// Decode validates everything. A bad file is a NON-recoverable error: retrying
// it would only waste workers.
func Decode(b []byte) (Video, error) {
	var v Video
	bad := func(why string) (Video, error) { return v, fmt.Errorf("%w: %s", domain.ErrMalformed, why) }
	if len(b) < 8 || string(b[:4]) != "RAWV" {
		return bad("bad header")
	}
	v.Height = int(binary.BigEndian.Uint16(b[4:]))
	v.FPS = int(binary.BigEndian.Uint16(b[6:]))
	for b = b[8:]; len(b) > 0; {
		if len(b) < 5 || (b[0] != 'I' && b[0] != 'P') {
			return bad("bad frame")
		}
		n := int(binary.BigEndian.Uint32(b[1:]))
		if n < 0 || n > len(b)-5 {
			return bad("truncated frame")
		}
		v.Frames = append(v.Frames, Frame{b[0], b[5 : 5+n]})
		b = b[5+n:]
	}
	if v.FPS == 0 || len(v.Frames) == 0 {
		return bad("empty")
	}
	return v, nil
}

// SplitGOP cuts only in front of I-frames, packing whole GOPs into segments of
// at least maxFrames. Every segment can then be decoded (transcoded, played)
// on its own, which makes parallel work and quality switching possible.
func SplitGOP(v Video, frames int) []Video {
	var out []Video
	start := 0
	for i := 1; i <= len(v.Frames); i++ {
		if i == len(v.Frames) || (v.Frames[i].Type == 'I' && i-start >= frames) {
			out = append(out, Video{v.Height, v.FPS, v.Frames[start:i]})
			start = i
		}
	}
	return out
}

// SplitNaive cuts every n frames regardless of GOP boundaries (the bad way).
func SplitNaive(v Video, n int) []Video {
	var out []Video
	for i := 0; i < len(v.Frames); i += n {
		out = append(out, Video{v.Height, v.FPS, v.Frames[i:min(i+n, len(v.Frames))]})
	}
	return out
}

// Undecodable counts frames that cannot be decoded with only their own
// segment: everything before the segment's first I-frame.
func Undecodable(segments []Video) (bad int) {
	for _, s := range segments {
		for _, f := range s.Frames {
			if f.Type == 'I' {
				break
			}
			bad++
		}
	}
	return bad
}

// Transcode SIMULATES an encoder: it shrinks each frame in proportion to the
// target bitrate and sleeps in proportion to the pixels produced.
func Transcode(src Video, height, kbps int, perFrame time.Duration) Video {
	out := Video{Height: height, FPS: src.FPS}
	for _, f := range src.Frames {
		n := min(max(1, len(f.Payload)*kbps/6000), len(f.Payload))
		out.Frames = append(out.Frames, Frame{f.Type, f.Payload[:n]})
	}
	time.Sleep(time.Duration(len(src.Frames)*height/360) * perFrame)
	return out
}
