// Package telnet is the terminal's Telnet transport (TERM-43): RFC 854 commands and the NVT
// rules for CR, RFC 855 option negotiation (with RFC 1143's states, so no request loops),
// BINARY (856), ECHO (857), SGA (858), TTYPE (1091) and NAWS (1073). Byte 255 is doubled both
// ways. The codec does no I/O: it takes device bytes apart and builds what is sent, so it is
// tested byte for byte and fuzzed; conn.go moves the bytes.
package telnet

// Commands (RFC 854) and options.
const (
	cmdSE   byte = 240
	cmdNOP  byte = 241
	cmdBRK  byte = 243
	cmdSB   byte = 250
	cmdWILL byte = 251
	cmdWONT byte = 252
	cmdDO   byte = 253
	cmdDONT byte = 254
	cmdIAC  byte = 255

	optBinary byte = 0
	optEcho   byte = 1
	optSGA    byte = 3
	optTType  byte = 24
	optNAWS   byte = 31

	ttypeIs   byte = 0
	ttypeSend byte = 1
)

// maxSub bounds a kept subnegotiation; a longer one is read to its end and ignored.
const maxSub = 256

// Decoder states.
const (
	inData = iota
	inCR   // after a CR while the device is not binary: a NUL that follows is dropped
	inIAC
	inWill
	inWont
	inDo
	inDont
	inSB  // the subnegotiation's option byte comes next
	inSub // subnegotiation bytes
	inSubIAC
)

// Codec is the Telnet state of one connection. Its methods are not safe for concurrent use.
type Codec struct {
	term       []byte
	cols, rows int
	passive    bool
	started    bool // our opening requests are queued

	state   int
	option  byte
	sub     []byte
	subLong bool

	us, them [256]q // our options (the device's DO/DONT answer them) and the device's
	reply    []byte // commands waiting to be written
}

// NewCodec starts a connection's state: term is the TTYPE answer, cols and rows the NAWS size.
// Active mode queues the opening requests at once; passive mode waits for the device's first
// negotiation, as PuTTY's Passive mode does.
func NewCodec(term string, cols, rows int, passive bool) *Codec {
	c := &Codec{term: []byte(term), cols: cols, rows: rows, passive: passive}
	if !passive {
		c.start()
	}
	return c
}

// start asks for what a terminal wants: to send its window size and type, and for the
// device to echo and suppress go-ahead (PuTTY's opening requests without NEW-ENVIRON).
func (c *Codec) start() {
	c.started = true
	c.request(&c.us[optNAWS], cmdWILL, optNAWS)
	c.request(&c.us[optTType], cmdWILL, optTType)
	c.request(&c.them[optEcho], cmdDO, optEcho)
	c.request(&c.us[optSGA], cmdWILL, optSGA)
	c.request(&c.them[optSGA], cmdDO, optSGA)
}

// Decode takes device bytes in apart and writes the data among them to out, which must be
// at least len(in) long; it returns how many bytes it wrote. Commands are answered into the
// pending replies. State carries across calls, so a command split across reads is whole.
func (c *Codec) Decode(in, out []byte) int {
	n := 0
	for _, b := range in {
		if data, ok := c.step(b); ok {
			out[n] = data
			n++
		}
	}
	return n
}

// step takes one byte; it returns a data byte when there is one.
func (c *Codec) step(b byte) (byte, bool) {
	switch c.state {
	case inData, inCR:
		if c.state == inCR && b == 0 {
			c.state = inData
			return 0, false
		}
		if b == cmdIAC {
			c.state = inIAC
			return 0, false
		}
		c.state = inData
		if b == '\r' && c.them[optBinary] != qYes {
			c.state = inCR
		}
		return b, true
	case inIAC:
		return c.command(b)
	case inWill, inWont, inDo, inDont:
		c.negotiated(c.state, b)
		c.state = inData
	case inSB:
		c.option, c.sub, c.subLong = b, c.sub[:0], false
		c.state = inSub
	case inSub:
		if b == cmdIAC {
			c.state = inSubIAC
		} else {
			c.keep(b)
		}
	case inSubIAC:
		switch b {
		case cmdSE:
			c.state = inData
			c.subnegotiation()
		case cmdIAC:
			c.keep(cmdIAC)
			c.state = inSub
		default: // IAC and a command inside SB (RFC 855 says this is an error): end the SB here
			return c.command(b)
		}
	}
	return 0, false
}

// command is the byte after IAC.
func (c *Codec) command(b byte) (byte, bool) {
	c.state = inData
	switch b {
	case cmdIAC:
		return cmdIAC, true
	case cmdWILL:
		c.state = inWill
	case cmdWONT:
		c.state = inWont
	case cmdDO:
		c.state = inDo
	case cmdDONT:
		c.state = inDont
	case cmdSB:
		c.state = inSB
	} // NOP, DM, GA, AYT and the others carry nothing for a terminal
	return 0, false
}

func (c *Codec) keep(b byte) {
	if len(c.sub) < maxSub {
		c.sub = append(c.sub, b)
	} else {
		c.subLong = true
	}
}

// subnegotiation answers TTYPE SEND with the session's terminal type (RFC 1091). A device
// asking again gets the same type, which tells it the list has ended.
func (c *Codec) subnegotiation() {
	if c.subLong || c.option != optTType || len(c.sub) != 1 || c.sub[0] != ttypeSend || c.us[optTType] != qYes {
		return
	}
	c.reply = append(c.reply, cmdIAC, cmdSB, optTType, ttypeIs)
	c.reply = appendEscaped(c.reply, c.term)
	c.reply = append(c.reply, cmdIAC, cmdSE)
}

// Encode is data to send with byte 255 doubled and, while we are not binary, a CR that is
// not followed by LF sent as CR NUL (RFC 854). The session's Enter setting decides what CR
// and LF are typed; CR LF stays CR LF.
func (c *Codec) Encode(data []byte) []byte {
	out := make([]byte, 0, len(data)+8)
	binary := c.us[optBinary] == qYes
	for i, b := range data {
		switch {
		case b == cmdIAC:
			out = append(out, cmdIAC, cmdIAC)
		case b == '\r' && !binary && (i+1 == len(data) || data[i+1] != '\n'):
			out = append(out, '\r', 0)
		default:
			out = append(out, b)
		}
	}
	return out
}

// Resize records the window size and queues NAWS when the device agreed to it.
func (c *Codec) Resize(cols, rows int) {
	c.cols, c.rows = cols, rows
	if c.us[optNAWS] == qYes {
		c.queueSize()
	}
}

// queueSize queues the NAWS subnegotiation (RFC 1073), sizes held to 16 bits.
func (c *Codec) queueSize() {
	clamp := func(v int) int { return min(max(v, 0), 0xffff) }
	cols, rows := clamp(c.cols), clamp(c.rows)
	size := []byte{byte(cols >> 8), byte(cols), byte(rows >> 8), byte(rows)}
	c.reply = append(c.reply, cmdIAC, cmdSB, optNAWS)
	c.reply = appendEscaped(c.reply, size)
	c.reply = append(c.reply, cmdIAC, cmdSE)
}

// Break is IAC BRK; NOP is IAC NOP, the keep-alive.
func Break() []byte { return []byte{cmdIAC, cmdBRK} }
func NOP() []byte   { return []byte{cmdIAC, cmdNOP} }

// Pending takes the commands waiting to be written.
func (c *Codec) Pending() []byte {
	out := c.reply
	c.reply = nil
	return out
}

// HasPending says whether commands wait to be written.
func (c *Codec) HasPending() bool { return len(c.reply) > 0 }

// DeviceEchoes says whether the device agreed to echo what is typed (RFC 857).
func (c *Codec) DeviceEchoes() bool { return c.them[optEcho] == qYes }

func appendEscaped(out, data []byte) []byte {
	for _, b := range data {
		if b == cmdIAC {
			out = append(out, cmdIAC)
		}
		out = append(out, b)
	}
	return out
}
