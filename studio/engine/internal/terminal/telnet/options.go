package telnet

// q is RFC 1143's state of one side of one option. ScadaBench only ever asks to enable an
// option, never to disable one, so the WANTNO state and the queue bit are not needed: a
// refusal is always the answer to the device's own request.
type q uint8

const (
	qNo      q = iota // off
	qYes              // on
	qWantYes          // we asked for it and wait for the answer
)

// weAccept are the options ScadaBench agrees to do when the device sends DO; theyAccept are
// the options it agrees the device does when the device sends WILL. Anything else is
// refused, as RFC 855 asks. ScadaBench never echoes for the device.
func weAccept(option byte) bool {
	return option == optBinary || option == optSGA || option == optTType || option == optNAWS
}

func theyAccept(option byte) bool {
	return option == optBinary || option == optSGA || option == optEcho
}

// request asks for option once; a request already answered or waiting is not repeated.
func (c *Codec) request(state *q, cmd, option byte) {
	if *state == qNo {
		*state = qWantYes
		c.reply = append(c.reply, cmdIAC, cmd, option)
	}
}

// negotiated applies the device's WILL, WONT, DO or DONT for option. An answer is sent only
// where the state changes, which is what keeps two Telnet ends from looping (RFC 1143).
func (c *Codec) negotiated(state int, option byte) {
	switch state {
	case inWill:
		c.agree(&c.them[option], theyAccept(option), cmdDO, cmdDONT, option)
	case inWont:
		c.refused(&c.them[option], cmdDONT, option)
	case inDo:
		if c.agree(&c.us[option], weAccept(option), cmdWILL, cmdWONT, option) && option == optNAWS {
			c.queueSize() // RFC 1073: the size follows the agreement
		}
	case inDont:
		c.refused(&c.us[option], cmdWONT, option)
	}
	if c.passive && !c.started {
		c.start()
	}
}

// agree handles a request to enable; it reports whether the option just became on.
func (c *Codec) agree(state *q, accept bool, yes, no, option byte) bool {
	switch *state {
	case qNo:
		if !accept {
			c.reply = append(c.reply, cmdIAC, no, option)
			return false
		}
		*state = qYes
		c.reply = append(c.reply, cmdIAC, yes, option)
		return true
	case qWantYes:
		*state = qYes
		return true
	}
	return false // already on: no answer
}

// refused handles a request to disable, or the refusal of our own request.
func (c *Codec) refused(state *q, no, option byte) {
	switch *state {
	case qYes:
		*state = qNo
		c.reply = append(c.reply, cmdIAC, no, option)
	case qWantYes:
		*state = qNo // our request was refused: no answer
	}
}
