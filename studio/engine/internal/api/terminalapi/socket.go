package terminalapi

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/coder/websocket"

	"studio-engine/internal/httpapi"
	"studio-engine/internal/terminal/manager"
	"studio-engine/internal/terminal/session"
	"studio-engine/internal/terminal/wire"
)

// Socket limits: a page frame carries at most 64 KB of input (the page splits pastes), and a
// page that takes no frame for sendTimeout is detached (its tab stays connected).
const (
	maxPageFrame = 64<<10 + 16
	sendTimeout  = 10 * time.Second
)

// socket is GET /api/v1/terminal/socket?tab=&token=&after=: the tab's WebSocket.
func (a *Area) socket(w http.ResponseWriter, r *http.Request) {
	if !a.sameOrigin(r) {
		httpapi.WriteError(w, &httpapi.HTTPError{Code: http.StatusForbidden,
			Description: "Cross-origin terminal connections are not permitted"})
		return
	}
	query := r.URL.Query()
	after, err := strconv.ParseUint(query.Get("after"), 10, 64)
	if query.Get("after") == "" {
		after, err = 0, nil
	}
	if err != nil {
		httpapi.WriteError(w, &httpapi.HTTPError{Code: http.StatusBadRequest, Description: "after must be an output offset"})
		return
	}
	tab, err := a.tabs.Claim(query.Get("tab"), query.Get("token"))
	if err != nil {
		code := http.StatusForbidden
		if errors.Is(err, manager.ErrNoTab) {
			code = http.StatusNotFound
		}
		httpapi.WriteError(w, &httpapi.HTTPError{Code: code, Description: err.Error()})
		return
	}
	// The origin was checked above and by the shared gate, so the library's own check is off.
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true,
		CompressionMode: websocket.CompressionDisabled})
	if err != nil {
		return // Accept has answered
	}
	conn.SetReadLimit(maxPageFrame)
	sink := &socketSink{conn: conn}
	attachment, err := tab.Attach(sink, after)
	if err != nil {
		sink.Close(err.Error())
		return
	}
	pump(conn, tab, attachment, sink)
	tab.Detach(attachment, "")
}

// sameOrigin requires the browser's Origin: the dev page's origin in development, this
// server's own origin in the packaged app.
func (a *Area) sameOrigin(r *http.Request) bool {
	origin, _ := httpapi.Header(r, "Origin")
	if a.adminOrigin != "" {
		return origin == a.adminOrigin
	}
	return origin != "" && origin == "http://"+r.Host
}

// pump reads page frames until the socket ends or the page breaks the protocol.
func pump(conn *websocket.Conn, tab *session.Session, attachment *session.Attachment, sink *socketSink) {
	for {
		kind, data, err := conn.Read(context.Background())
		if err != nil {
			return
		}
		if kind != websocket.MessageBinary {
			sink.Close("binary frames only")
			return
		}
		frame, err := wire.Decode(data)
		if err != nil {
			sink.Close("bad frame")
			return
		}
		switch f := frame.(type) {
		case wire.Input:
			err = tab.Input(attachment, f.Epoch, f.Seq, f.Data)
		case wire.Flow:
			err = tab.Flow(attachment, f.Drawn)
		case wire.Resize:
			if !tab.Current(attachment) {
				err = session.ErrDetached
			} else {
				_ = tab.Resize(int(f.Cols), int(f.Rows)) // a device that ignores sizes is not an error
			}
		case wire.Control:
			err = tab.Control(attachment, f)
			if err != nil && !errors.Is(err, session.ErrDetached) {
				err = nil // e.g. reconnect on a tab closing: the state frame tells the page
			}
		}
		switch {
		case errors.Is(err, session.ErrDetached):
			return
		case err != nil:
			sink.Close(err.Error())
			return
		}
	}
}

// socketSink is the session's view of the WebSocket.
type socketSink struct {
	conn *websocket.Conn
	once sync.Once
}

func (s *socketSink) Send(frame []byte) error {
	ctx, cancel := context.WithTimeout(context.Background(), sendTimeout)
	defer cancel()
	return s.conn.Write(ctx, websocket.MessageBinary, frame)
}

// Close ends the socket with a reason the page shows. The close handshake runs on its own
// goroutine (bounded by the library's 5 s), so no caller waits for a stuck page.
func (s *socketSink) Close(reason string) {
	s.once.Do(func() {
		go func() { _ = s.conn.Close(websocket.StatusNormalClosure, reason) }()
	})
}
