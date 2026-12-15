package ssh

import (
	"bytes"
	"encoding/binary"
	"net"
	"strings"
	"sync"

	"studio-engine/internal/terminal/dial"
)

// watched is the TCP connection under SSH. It remembers the first read or write error as a
// session end reason (the SSH layer only reports that the channel closed), and keeps the
// first bytes the server sends so the agreed algorithms can be named: the server's version
// line and KEXINIT are sent in clear before encryption starts.
type watched struct {
	net.Conn

	mu      sync.Mutex
	first   error // the first connection error, as dial.ReadError names it
	head    []byte
	headCap int
}

func newWatched(conn net.Conn) *watched { return &watched{Conn: conn, headCap: 64 << 10} }

func (w *watched) Read(p []byte) (int, error) {
	n, err := w.Conn.Read(p)
	w.mu.Lock()
	if room := w.headCap - len(w.head); room > 0 && n > 0 {
		w.head = append(w.head, p[:min(n, room)]...)
	}
	w.mu.Unlock()
	if err != nil {
		w.note(err)
	}
	return n, err
}

func (w *watched) Write(p []byte) (int, error) {
	n, err := w.Conn.Write(p)
	if err != nil {
		w.note(err)
	}
	return n, err
}

func (w *watched) note(err error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.first == nil {
		w.first = dial.ReadError(err)
	}
}

// failure is the first connection error, or nil.
func (w *watched) failure() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.first
}

// stopKeeping drops the kept bytes once the handshake is over.
func (w *watched) stopKeeping() {
	w.mu.Lock()
	w.head, w.headCap = nil, 0
	w.mu.Unlock()
}

// serverLists are the server's algorithm name-lists from its KEXINIT.
type serverLists struct {
	kex, hostKeys, ciphers, macs []string
	found                        bool
}

// lists reads the server's KEXINIT from the kept bytes; found is false when it is not there.
func (w *watched) lists() serverLists {
	w.mu.Lock()
	head := append([]byte(nil), w.head...)
	w.mu.Unlock()
	return parseKexInit(head)
}

// parseKexInit skips the version line (and any lines a server may send before it), then reads
// the first binary packet; it never panics on short or odd input.
func parseKexInit(head []byte) serverLists {
	for {
		end := bytes.Index(head, []byte("\r\n"))
		if end < 0 {
			return serverLists{}
		}
		line := string(head[:end])
		head = head[end+2:]
		if strings.HasPrefix(line, "SSH-") {
			break
		}
	}
	if len(head) < 6 {
		return serverLists{}
	}
	length := int(binary.BigEndian.Uint32(head))
	padding := int(head[4])
	if length < padding+1 || len(head) < 4+length {
		return serverLists{}
	}
	payload := head[5 : 4+length-padding]
	if len(payload) < 17 || payload[0] != 20 { // SSH_MSG_KEXINIT, then a 16-byte cookie
		return serverLists{}
	}
	rest := payload[17:]
	var names [6][]string // kex, host key, cipher c2s, cipher s2c, mac c2s, mac s2c
	for index := range names {
		if len(rest) < 4 {
			return serverLists{}
		}
		size := int(binary.BigEndian.Uint32(rest))
		if size > len(rest)-4 {
			return serverLists{}
		}
		if size > 0 {
			names[index] = strings.Split(string(rest[4:4+size]), ",")
		}
		rest = rest[4+size:]
	}
	return serverLists{kex: names[0], hostKeys: names[1], ciphers: names[2], macs: names[4], found: true}
}
