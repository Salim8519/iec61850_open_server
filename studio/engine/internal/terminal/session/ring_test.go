package session

import (
	"bytes"
	"math/rand"
	"testing"
)

func TestRingKeepsTheNewestBytesByOffset(t *testing.T) {
	r := newRing(64 << 10)
	var all []byte
	random := rand.New(rand.NewSource(1))
	for i := 0; i < 2000; i++ {
		chunk := make([]byte, random.Intn(3000))
		random.Read(chunk)
		r.append(chunk)
		all = append(all, chunk...)
		if r.end != uint64(len(all)) || r.size() > 64<<10 {
			t.Fatalf("end %d size %d after %d bytes", r.end, r.size(), len(all))
		}
		from := r.start + uint64(random.Intn(r.size()+1))
		if got := r.read(from, 70<<10); !bytes.Equal(got, all[from:]) && from != r.end {
			t.Fatalf("read from %d differs", from)
		}
	}
	if r.size() != 64<<10 || len(r.buf) != 64<<10 {
		t.Fatalf("ring did not reach its limit: %d/%d", r.size(), len(r.buf))
	}
}

func TestRingTakesAChunkLargerThanItself(t *testing.T) {
	r := newRing(32 << 10)
	r.append([]byte("old"))
	big := bytes.Repeat([]byte("0123456789"), 5000)
	r.append(big)
	if r.start != uint64(3+len(big)-32<<10) || !bytes.Equal(r.read(r.start, 1<<20), big[len(big)-32<<10:]) {
		t.Fatalf("start %d", r.start)
	}
}

func TestIdleRingHoldsLittle(t *testing.T) {
	r := newRing(4 << 20)
	r.append([]byte("login: "))
	if len(r.buf) > ringFirst {
		t.Fatalf("idle ring holds %d bytes", len(r.buf))
	}
	if r.read(r.end, 10) != nil || r.read(0, 3) == nil {
		t.Fatal("read bounds")
	}
}
