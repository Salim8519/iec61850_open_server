package session

import (
	"context"
	"errors"
	"testing"
	"time"

	"studio-engine/internal/terminal/wire"
)

// TERM-41: a question waits for the user however long they read; the connect limit is paused
// while it is open and starts again, in full, after the answer.
func TestAQuestionPausesTheConnectLimit(t *testing.T) {
	l := newLab()
	answers := make(chan Answer, 1)
	dial := func(ctx context.Context, size Size, ask Asker) (Transport, error) {
		answer, err := ask.Ask(ctx, Question{Kind: AskHostKeyNew, Title: "New device", Fingerprint: "SHA256:abc"})
		if err != nil {
			return nil, err
		}
		answers <- answer
		return l.dial(ctx, size, ask)
	}
	s := New("t1", Spec{Protocol: "ssh", Address: "10.0.0.2:22", Dial: dial}, Options{ConnectTimeout: 60 * time.Millisecond})
	defer s.Close(time.Second)
	p := attach(t, s, 0)
	_, _ = s.Connect()
	p.until("the question", func() bool { return p.state().Ask != nil })
	question := p.state().Ask
	if question.Kind != AskHostKeyNew || question.Fingerprint != "SHA256:abc" || question.ID == 0 {
		t.Fatalf("%+v", question)
	}
	time.Sleep(200 * time.Millisecond) // three connect limits pass while the user reads
	if info := s.Info(); info.State != Connecting || info.Ask == nil {
		t.Fatalf("timed out while asking: %+v", info)
	}
	_ = s.Control(p.a, wire.Control{Op: "answer", ID: question.ID + 7, Choice: "trust"}) // an old question
	_ = s.Control(p.a, wire.Control{Op: "answer", ID: question.ID, Choice: "trust", Remember: true})
	if answer := <-answers; answer.Choice != "trust" || !answer.Remember {
		t.Fatalf("%+v", answer)
	}
	_ = l.device(t)
	if info := p.untilState(Connected); info.Ask != nil {
		t.Fatalf("question left open: %+v", info)
	}
}

// Disconnect while a question is open ends the connection as the user's choice; the dialer's
// Ask returns at once.
func TestDisconnectWhileAskingEndsTheQuestion(t *testing.T) {
	returned := make(chan error, 1)
	dial := func(ctx context.Context, _ Size, ask Asker) (Transport, error) {
		_, err := ask.Ask(ctx, Question{Kind: AskSecret, Title: "Password", Prompts: []Prompt{{Text: "Password:"}}})
		returned <- err
		return nil, err
	}
	s := New("t2", Spec{Protocol: "ssh", Address: "10.0.0.2:22", Dial: dial}, Options{})
	defer s.Close(time.Second)
	p := attach(t, s, 0)
	_, _ = s.Connect()
	p.until("the question", func() bool { return p.state().Ask != nil })
	s.Disconnect()
	if err := <-returned; !errors.Is(err, ErrNotAsked) {
		t.Fatal(err)
	}
	if info := p.untilState(Closed); info.Reason != string(User) || info.Ask != nil {
		t.Fatalf("%+v", info)
	}
}

// Without a question the connect limit still applies.
func TestTheConnectLimitStillAppliesWithoutAQuestion(t *testing.T) {
	dial := func(ctx context.Context, _ Size, _ Asker) (Transport, error) {
		<-ctx.Done()
		return nil, errors.New("dial tcp: operation was canceled")
	}
	s := New("t3", Spec{Protocol: "ssh", Address: "10.0.0.2:22", Dial: dial}, Options{ConnectTimeout: 40 * time.Millisecond})
	defer s.Close(time.Second)
	p := attach(t, s, 0)
	_, _ = s.Connect()
	if info := p.untilState(Failed); info.Reason != string(ConnectTimeout) {
		t.Fatalf("%+v", info)
	}
}
