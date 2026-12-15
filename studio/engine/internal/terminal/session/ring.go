package session

// ring keeps the newest output of a tab, up to max bytes, addressed by stream offset: it holds
// [start, end). It grows by doubling, so an idle tab holds little memory.
type ring struct {
	buf        []byte
	head       int // index of offset start in buf
	max        int
	start, end uint64
}

const ringFirst = 16 << 10

func newRing(max int) ring { return ring{max: max} }

func (r *ring) size() int { return int(r.end - r.start) }

// append adds bytes at end; the oldest bytes go when max is reached.
func (r *ring) append(p []byte) {
	if len(p) == 0 {
		return
	}
	newEnd := r.end + uint64(len(p))
	if len(p) >= r.max {
		if len(r.buf) < r.max {
			r.buf = make([]byte, r.max)
		}
		copy(r.buf, p[len(p)-r.max:])
		r.head, r.start, r.end = 0, newEnd-uint64(r.max), newEnd
		return
	}
	need := r.size() + len(p)
	if need > len(r.buf) && len(r.buf) < r.max {
		r.grow(need)
	}
	if over := need - len(r.buf); over > 0 {
		r.start += uint64(over)
		r.head = (r.head + over) % len(r.buf)
	}
	tail := (r.head + r.size()) % len(r.buf)
	copied := copy(r.buf[tail:], p)
	copy(r.buf, p[copied:])
	r.end = newEnd
}

func (r *ring) grow(need int) {
	capacity := max(len(r.buf), ringFirst)
	for capacity < need && capacity < r.max {
		capacity *= 2
	}
	capacity = min(capacity, r.max)
	grown := make([]byte, capacity)
	r.copyOut(grown, r.start)
	r.buf, r.head = grown, 0
}

// read copies up to limit bytes from offset from (start <= from <= end).
func (r *ring) read(from uint64, limit int) []byte {
	if from < r.start || from >= r.end {
		return nil
	}
	out := make([]byte, min(int(r.end-from), limit))
	r.copyOut(out, from)
	return out
}

func (r *ring) copyOut(out []byte, from uint64) {
	if len(r.buf) == 0 {
		return
	}
	at := (r.head + int(from-r.start)) % len(r.buf)
	copied := copy(out, r.buf[at:])
	copy(out[copied:], r.buf)
}
