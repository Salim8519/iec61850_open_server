// Package wire is the terminal's binary frame format between the engine and the page
// (ADR-0154, docs/architecture/terminal.md). Byte 0 is the frame type; integers are
// big-endian unsigned. It encodes and decodes frames and does nothing else.
package wire

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
)

// Frame types sent by the engine.
const (
	TypeOutput  byte = 0x01 // offset u64, device bytes
	TypeState   byte = 0x02 // JSON state
	TypeAck     byte = 0x03 // epoch u32, seq u32: input up to seq was written
	TypeSkipped byte = 0x04 // count u64: output not kept or not drawn
	TypeRefused byte = 0x05 // epoch u32, seq u32, reason text: input not sent
)

// Frame types sent by the page.
const (
	TypeInput   byte = 0x11 // epoch u32, seq u32, bytes
	TypeResize  byte = 0x12 // cols u16, rows u16
	TypeFlow    byte = 0x13 // drawn offset u64
	TypeControl byte = 0x14 // JSON control
)

// ErrMalformed is any page frame that does not follow the format.
var ErrMalformed = errors.New("terminal frame is malformed")

// Output is an OUTPUT frame: device output that starts at offset in the tab's stream.
func Output(offset uint64, data []byte) []byte {
	frame := make([]byte, 9, 9+len(data))
	frame[0] = TypeOutput
	binary.BigEndian.PutUint64(frame[1:], offset)
	return append(frame, data...)
}

// State is a STATE frame carrying a JSON document.
func State(document []byte) []byte {
	return append([]byte{TypeState}, document...)
}

// Ack is an ACK frame: input of epoch up to seq was written to the device.
func Ack(epoch, seq uint32) []byte {
	frame := make([]byte, 9)
	frame[0] = TypeAck
	binary.BigEndian.PutUint32(frame[1:], epoch)
	binary.BigEndian.PutUint32(frame[5:], seq)
	return frame
}

// Skipped is a SKIPPED frame: count output bytes are gone before the page drew them.
func Skipped(count uint64) []byte {
	frame := make([]byte, 9)
	frame[0] = TypeSkipped
	binary.BigEndian.PutUint64(frame[1:], count)
	return frame
}

// Refused is a REFUSED frame: input seq of epoch was not sent, with a reason code.
func Refused(epoch, seq uint32, reason string) []byte {
	frame := make([]byte, 9, 9+len(reason))
	frame[0] = TypeRefused
	binary.BigEndian.PutUint32(frame[1:], epoch)
	binary.BigEndian.PutUint32(frame[5:], seq)
	return append(frame, reason...)
}

// Input is a decoded INPUT frame.
type Input struct {
	Epoch, Seq uint32
	Data       []byte
}

// Resize is a decoded RESIZE frame.
type Resize struct{ Cols, Rows uint16 }

// Flow is a decoded FLOW frame: the page has drawn the stream up to Drawn.
type Flow struct{ Drawn uint64 }

// Control is a decoded CONTROL frame.
type Control struct {
	// Op is disconnect, reconnect, view_only, break or answer.
	Op string `json:"op"`
	// On is the view-only switch.
	On bool `json:"on,omitempty"`
	// ID, Choice, Answers and Remember answer the open question (op answer). Answers can hold
	// a typed password: it is passed to the connection and never logged.
	ID       uint32   `json:"id,omitempty"`
	Choice   string   `json:"choice,omitempty"`
	Answers  []string `json:"answers,omitempty"`
	Remember bool     `json:"remember,omitempty"`
}

// Controls the engine understands.
var controls = map[string]bool{"disconnect": true, "reconnect": true, "view_only": true, "break": true, "answer": true}

// Decode reads one page frame and returns Input, Resize, Flow or Control. Anything else,
// short or with trailing bytes, is ErrMalformed; it never panics.
func Decode(frame []byte) (any, error) {
	if len(frame) == 0 {
		return nil, ErrMalformed
	}
	body := frame[1:]
	switch frame[0] {
	case TypeInput:
		if len(body) < 9 { // at least one byte of input
			return nil, ErrMalformed
		}
		data := append([]byte(nil), body[8:]...)
		return Input{Epoch: binary.BigEndian.Uint32(body), Seq: binary.BigEndian.Uint32(body[4:]), Data: data}, nil
	case TypeResize:
		if len(body) != 4 {
			return nil, ErrMalformed
		}
		cols, rows := binary.BigEndian.Uint16(body), binary.BigEndian.Uint16(body[2:])
		if cols == 0 || rows == 0 {
			return nil, ErrMalformed
		}
		return Resize{Cols: cols, Rows: rows}, nil
	case TypeFlow:
		if len(body) != 8 {
			return nil, ErrMalformed
		}
		return Flow{Drawn: binary.BigEndian.Uint64(body)}, nil
	case TypeControl:
		var control Control
		if json.Unmarshal(body, &control) != nil || !controls[control.Op] {
			return nil, fmt.Errorf("%w: unknown control", ErrMalformed)
		}
		return control, nil
	}
	return nil, ErrMalformed
}
