package session

import (
	"context"
	"errors"
)

// Question is something the user must answer before connecting can go on: a host key to trust
// (TERM-41) or a secret to type (TERM-40). It travels in STATE as "ask"; while it is open the
// connect timer is paused, so a person reading a fingerprint is never timed out.
type Question struct {
	ID          uint32   `json:"id"`
	Kind        string   `json:"kind"` // hostkey_new, hostkey_changed, secret
	Title       string   `json:"title"`
	Text        string   `json:"text,omitempty"`
	KeyType     string   `json:"key_type,omitempty"`
	Fingerprint string   `json:"fingerprint,omitempty"`
	Known       []string `json:"known,omitempty"` // fingerprints trusted before (a changed key)
	Prompts     []Prompt `json:"prompts,omitempty"`
	CanRemember bool     `json:"can_remember,omitempty"`
}

// Kinds of question.
const (
	AskHostKeyNew     = "hostkey_new"
	AskHostKeyChanged = "hostkey_changed"
	AskSecret         = "secret"
)

// Prompt is one line to type; Echo false hides what is typed.
type Prompt struct {
	Text string `json:"text"`
	Echo bool   `json:"echo"`
}

// Answer is the page's reply. Choice is trust, once, replace, send or cancel. Answers hold
// typed secrets: they are passed on and never logged or kept by the session.
type Answer struct {
	Choice   string
	Answers  []string
	Remember bool
}

// Asker lets a dialer ask the user while it connects. Ask blocks until the answer, the end of
// the connection (Disconnect, Close) or ctx.
type Asker interface {
	Ask(ctx context.Context, q Question) (Answer, error)
}

// ErrNotAsked is returned when a question cannot be put: the connection already ended.
var ErrNotAsked = errors.New("the connection ended before the question was answered")

type connectionAsker struct {
	s *Session
	c *connection
}

func (a connectionAsker) Ask(ctx context.Context, q Question) (Answer, error) {
	return a.s.ask(ctx, a.c, q)
}

func (s *Session) ask(ctx context.Context, c *connection, q Question) (Answer, error) {
	s.mu.Lock()
	if c.ended || s.conn != c {
		s.mu.Unlock()
		return Answer{}, ErrNotAsked
	}
	s.asked++
	q.ID = s.asked
	reply := make(chan Answer, 1)
	c.question, c.reply = &q, reply
	c.timer.Stop()
	s.version++
	s.wakeLocked()
	s.mu.Unlock()
	s.logf("waiting for the user: %s (connection %d)", q.Kind, c.epoch)

	var answer Answer
	var err error
	select {
	case answer = <-reply:
	case <-ctx.Done():
		err = ErrNotAsked
	case <-c.done:
		err = ErrNotAsked
	}
	s.mu.Lock()
	c.question, c.reply = nil, nil
	if err == nil && !c.ended {
		c.timer.Reset(s.opt.ConnectTimeout) // a fresh limit for the rest of connecting
	}
	s.version++
	s.wakeLocked()
	s.mu.Unlock()
	return answer, err
}

// answer passes the page's reply to question id; a reply to a question no longer open (a
// second window answered first, the connection ended) is ignored.
func (s *Session) answer(id uint32, answer Answer) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.conn
	if c == nil || c.question == nil || c.question.ID != id {
		return
	}
	select {
	case c.reply <- answer:
	default:
	}
}

// question is the open question of the current connection, or nil.
func (s *Session) questionLocked() *Question {
	if s.conn == nil || s.conn.epoch != s.epoch || s.conn.ended {
		return nil
	}
	return s.conn.question
}
