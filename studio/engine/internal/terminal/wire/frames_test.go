package wire

import (
	"bytes"
	"encoding/binary"
	"errors"
	"reflect"
	"testing"
)

func TestEngineFramesHaveTheDocumentedLayout(t *testing.T) {
	output := Output(0x0102030405060708, []byte("ok"))
	if !bytes.Equal(output, []byte{0x01, 1, 2, 3, 4, 5, 6, 7, 8, 'o', 'k'}) {
		t.Fatalf("output %x", output)
	}
	if ack := Ack(3, 258); !bytes.Equal(ack, []byte{0x03, 0, 0, 0, 3, 0, 0, 1, 2}) {
		t.Fatalf("ack %x", ack)
	}
	if skipped := Skipped(5); !bytes.Equal(skipped, []byte{0x04, 0, 0, 0, 0, 0, 0, 0, 5}) {
		t.Fatalf("skipped %x", skipped)
	}
	if refused := Refused(1, 2, "old"); !bytes.Equal(refused, []byte{0x05, 0, 0, 0, 1, 0, 0, 0, 2, 'o', 'l', 'd'}) {
		t.Fatalf("refused %x", refused)
	}
	if state := State([]byte(`{}`)); !bytes.Equal(state, []byte{0x02, '{', '}'}) {
		t.Fatalf("state %x", state)
	}
}

func pageFrame(kind byte, parts ...[]byte) []byte {
	return append([]byte{kind}, bytes.Join(parts, nil)...)
}

func u32(value uint32) []byte { return binary.BigEndian.AppendUint32(nil, value) }

func TestPageFramesDecode(t *testing.T) {
	decoded, err := Decode(pageFrame(TypeInput, u32(7), u32(9), []byte("ls\r")))
	if err != nil || decoded.(Input).Epoch != 7 || decoded.(Input).Seq != 9 || string(decoded.(Input).Data) != "ls\r" {
		t.Fatalf("input %#v %v", decoded, err)
	}
	decoded, err = Decode([]byte{TypeResize, 0, 120, 0, 40})
	if err != nil || decoded.(Resize) != (Resize{Cols: 120, Rows: 40}) {
		t.Fatalf("resize %#v %v", decoded, err)
	}
	decoded, err = Decode(pageFrame(TypeFlow, binary.BigEndian.AppendUint64(nil, 1<<40)))
	if err != nil || decoded.(Flow).Drawn != 1<<40 {
		t.Fatalf("flow %#v %v", decoded, err)
	}
	decoded, err = Decode(pageFrame(TypeControl, []byte(`{"op":"view_only","on":true}`)))
	if err != nil || !reflect.DeepEqual(decoded, Control{Op: "view_only", On: true}) {
		t.Fatalf("control %#v %v", decoded, err)
	}
	decoded, err = Decode(pageFrame(TypeControl, []byte(`{"op":"answer","id":3,"choice":"send","answers":["pw"],"remember":true}`)))
	want := Control{Op: "answer", ID: 3, Choice: "send", Answers: []string{"pw"}, Remember: true}
	if err != nil || !reflect.DeepEqual(decoded, want) {
		t.Fatalf("answer %#v %v", decoded, err)
	}
}

func TestInputDataIsACopy(t *testing.T) {
	frame := pageFrame(TypeInput, u32(1), u32(1), []byte("a"))
	decoded, _ := Decode(frame)
	frame[9] = 'b'
	if string(decoded.(Input).Data) != "a" {
		t.Fatal("decoded input shares the socket buffer")
	}
}

func TestMalformedFramesAreRefusedWithoutPanic(t *testing.T) {
	cases := [][]byte{nil, {}, {0x99}, {TypeOutput, 0}, {TypeInput, 0, 0, 0, 1, 0, 0, 0, 1},
		{TypeResize, 0, 1, 0}, {TypeResize, 0, 0, 0, 1}, {TypeFlow, 1, 2, 3}, {TypeControl, '{'},
		pageFrame(TypeControl, []byte(`{"op":"format_disk"}`)), pageFrame(TypeFlow, make([]byte, 9))}
	for _, frame := range cases {
		if _, err := Decode(frame); !errors.Is(err, ErrMalformed) {
			t.Fatalf("frame %x: %v", frame, err)
		}
	}
}

// FuzzDecode feeds any page frame: Decode never panics, refuses with ErrMalformed, and what
// it accepts keeps the frame's promises (phase-3 proof).
func FuzzDecode(f *testing.F) {
	f.Add([]byte{TypeInput, 0, 0, 0, 1, 0, 0, 0, 1, 'x'})
	f.Add([]byte{TypeControl, '{', '}'})
	f.Add([]byte{TypeResize, 0, 80, 0, 24})
	f.Add([]byte{TypeFlow, 0, 0, 0, 0, 0, 0, 1, 0})
	f.Add(append([]byte{TypeControl}, `{"op":"answer","id":"q1","choice":"trust","answers":["x"],"remember":true}`...))
	f.Fuzz(func(t *testing.T, frame []byte) {
		decoded, err := Decode(frame)
		if err != nil {
			if !errors.Is(err, ErrMalformed) {
				t.Fatalf("error %v is not ErrMalformed", err)
			}
			return
		}
		switch value := decoded.(type) {
		case Input:
			if len(value.Data) == 0 || len(value.Data) != len(frame)-9 {
				t.Fatalf("input of %d bytes from a %d-byte frame", len(value.Data), len(frame))
			}
		case Resize:
			if value.Cols == 0 || value.Rows == 0 {
				t.Fatal("zero size accepted")
			}
		case Control:
			if !controls[value.Op] {
				t.Fatalf("unknown control %q accepted", value.Op)
			}
		case Flow:
		default:
			t.Fatalf("decoded %T", decoded)
		}
	})
}
