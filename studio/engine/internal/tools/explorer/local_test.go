package explorer

import (
	"testing"

	"studio-engine/internal/pyjson"
	"studio-engine/internal/tools/memory"
	"studio-engine/internal/tools/nativetest"
)

// recordingOperator keeps the options of each Operate (the wire is covered by tools/control).
type recordingOperator struct {
	typedFake
	options []any
}

func (r *recordingOperator) Operate(_ string, _ any, _ string, _ any, options any) (*pyjson.Object, error) {
	r.options = append(r.options, options)
	return pyjson.NewObject().Set("ok", true), nil
}

// TestCommandsGoOutFromTheConnectedCard: a connection made through a card (ADR-0152) sends its
// typed steps and its Operate through the same card address.
func TestCommandsGoOutFromTheConnectedCard(t *testing.T) {
	operator := &recordingOperator{typedFake: typedFake{reply: pyjson.NewObject().Set("ok", true)}}
	service := NewService("", nil, nil, nil, operator)
	service.state, service.host, service.port, service.local = "connected", "172.26.0.38", int64(102), "172.26.0.251"
	if _, err := service.Command("select", "LD/CSWI1.Pos", "bool", true, nil, true); err != nil {
		t.Fatal(err)
	}
	if local, _ := operator.fields[0].Get("local"); local != "172.26.0.251" {
		t.Fatalf("typed select goes out from the card: %v", operator.fields[0])
	}
	options := pyjson.NewObject().Set("test", true)
	if _, err := service.Operate("LD/CSWI1.Pos", true, options, true); err != nil {
		t.Fatal(err)
	}
	sent := operator.options[0].(*pyjson.Object)
	if local, _ := sent.Get("local"); local != "172.26.0.251" {
		t.Fatalf("operate goes out from the card: %v", sent)
	}
	if _, has := options.Get("local"); has {
		t.Fatal("the caller's options are not changed")
	}
	if status := service.Status(); get(status, "local") != "172.26.0.251" {
		t.Fatalf("status names the card address: %v", status)
	}
}

// TestConnectThroughACardAddressOnARealServer connects studio_live from a chosen local address
// to a running studio_ied, and is refused from an address this PC does not have.
func TestConnectThroughACardAddressOnARealServer(t *testing.T) {
	live := nativetest.Program(t, "studio_live.exe")
	startDevice(t)
	service := NewService(live, nil, nil, memory.New(t.TempDir()), nil)
	defer service.Close()
	status, err := service.ConnectThrough(deviceIP, devicePort, "127.0.0.1")
	if err != nil || get(status, "state") != "connected" || get(status, "local") != "127.0.0.1" {
		t.Fatalf("connect through 127.0.0.1: %v %v", status, err)
	}
	if names, err := service.Devices(); err != nil || len(names.([]any)) == 0 {
		t.Fatalf("reads work on that association: %v %v", names, err)
	}
	service.Disconnect()
	if _, err := service.ConnectThrough(deviceIP, devicePort, "203.0.113.9"); err == nil {
		t.Fatal("an address this PC does not have cannot carry the connection")
	}
}
