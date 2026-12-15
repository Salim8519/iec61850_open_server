package serial

import (
	"errors"
	"sync"
	"testing"
	"time"

	"go.bug.st/serial"
	"go.bug.st/serial/enumerator"
)

// fakePort is one opened adapter: the test feeds what the device sends and reads what was
// written. Unplugging or closing ends its reads with an error.
type fakePort struct {
	name   string
	mode   *serial.Mode
	reads  chan []byte
	gone   chan struct{}
	once   sync.Once
	mu     sync.Mutex
	wrote  []byte
	breaks []time.Duration
}

func (p *fakePort) Read(b []byte) (int, error) {
	select {
	case data := <-p.reads:
		return copy(b, data), nil
	case <-p.gone:
		return 0, errors.New("the device was removed")
	}
}

func (p *fakePort) Write(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.wrote = append(p.wrote, b...)
	return len(b), nil
}

func (p *fakePort) Break(d time.Duration) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.breaks = append(p.breaks, d)
	return nil
}

func (p *fakePort) Close() error {
	p.once.Do(func() { close(p.gone) })
	return nil
}

func (p *fakePort) written() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return string(p.wrote)
}

// bench is this PC's adapters as the test plugs and unplugs them.
type bench struct {
	mu       sync.Mutex
	plugged  []*enumerator.PortDetails
	opened   []*fakePort
	openErr  error
	listErr  error
	openings chan *fakePort
}

func newBench(plugged ...*enumerator.PortDetails) *bench {
	return &bench{plugged: plugged, openings: make(chan *fakePort, 8)}
}

func (b *bench) options() Options {
	return Options{Poll: 5 * time.Millisecond, List: b.list, Open: b.open}
}

func (b *bench) list() ([]*enumerator.PortDetails, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]*enumerator.PortDetails(nil), b.plugged...), b.listErr
}

func (b *bench) open(name string, mode *serial.Mode) (Port, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.openErr != nil {
		return nil, b.openErr
	}
	port := &fakePort{name: name, mode: mode, reads: make(chan []byte, 16), gone: make(chan struct{})}
	b.opened = append(b.opened, port)
	b.openings <- port
	return port, nil
}

func (b *bench) plug(ports ...*enumerator.PortDetails) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.plugged = ports
}

func (b *bench) nextOpened(t *testing.T) *fakePort {
	t.Helper()
	select {
	case port := <-b.openings:
		return port
	case <-time.After(5 * time.Second):
		t.Fatal("no port was opened")
	}
	return nil
}

func until(t *testing.T, what string, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !done() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

var ftdi = &enumerator.PortDetails{Name: "COM3", IsUSB: true, VID: "0403", PID: "6001", SerialNumber: "FT1234",
	Product: "FT232R USB UART"}
