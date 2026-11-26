package scan

import (
	"net"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"studio-engine/internal/pyjson"
	"studio-engine/internal/tools/memory"
	"studio-engine/internal/tools/worker"
)

// recordingLive answers identify and keeps each request's fields.
type recordingLive struct {
	mu     sync.Mutex
	fields []*pyjson.Object
}

func (r *recordingLive) Request(_ string, _ time.Duration, fields *pyjson.Object) (any, error) {
	r.mu.Lock()
	r.fields = append(r.fields, fields)
	r.mu.Unlock()
	return pyjson.NewObject().Set("identified", true).Set("vendor", "V").Set("devices", []any{"LD0"}), nil
}
func (r *recordingLive) Alive() bool { return true }
func (r *recordingLive) Close()      {}

func groupService(t *testing.T) (*Service, *recordingLive, *sync.Map) {
	folder := t.TempDir()
	exe := filepath.Join(folder, "studio_live.exe")
	os.WriteFile(exe, nil, 0o644)
	live := &recordingLive{}
	spawn := func(string, func(*pyjson.Object)) (worker.Process, error) { return live, nil }
	service := NewService(exe, memory.New(folder), func(string, int64) (float64, bool) { return 0, false }, spawn)
	from := &sync.Map{} // host -> local it was probed from
	service.probeFrom = func(local, host string, _ int64) (float64, bool) {
		from.Store(host, local)
		return 2, host == "172.26.0.38" || host == "192.168.235.7"
	}
	return service, live, from
}

func waitDone(t *testing.T, service *Service) *pyjson.Object {
	deadline := time.Now().Add(10 * time.Second)
	for service.Scanning() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	return service.Status()
}

func TestAutomaticScanProbesEachNetworkFromItsCard(t *testing.T) {
	service, live, from := groupService(t)
	cards := testCards()[:1] // Ethernet on two networks
	groups := GroupsOf(Networks(cards, nil))[:2]
	if err := service.StartGroups("auto", "All connected networks", groups, int64(102), false); err != nil {
		t.Fatal(err)
	}
	status := waitDone(t, service)
	if mustGet(status, "mode") != "auto" || mustGet(status, "state") != "done" || mustGet(status, "total") != int64(508) {
		t.Fatalf("status %v", status)
	}
	if local, _ := from.Load("172.26.0.38"); local != "172.26.0.251" {
		t.Fatalf("172.26.0.38 was probed from %v", local)
	}
	if local, _ := from.Load("192.168.235.7"); local != "192.168.235.251" {
		t.Fatalf("192.168.235.7 was probed from %v", local)
	}
	grouped := mustGet(status, "groups").([]any)
	first := grouped[0].(*pyjson.Object)
	if mustGet(first, "probed") != int64(254) || mustGet(first, "found") != int64(1) || mustGet(first, "checked_at") == nil {
		t.Fatalf("first network %v", first)
	}
	found := mustGet(status, "found").([]any)
	device := found[1].(*pyjson.Object)
	if mustGet(device, "card_name") != "Ethernet" || mustGet(device, "range") != "192.168.235.0/24" ||
		mustGet(device, "local") != "192.168.235.251" || mustGet(device, "vendor") != "V" {
		t.Fatalf("found device %v", device)
	}
	wantLocal := map[any]string{"172.26.0.38": "172.26.0.251", "192.168.235.7": "192.168.235.251"}
	for _, fields := range live.fields { // devices are identified as they answer, in any order
		if mustGet(fields, "local") != wantLocal[mustGet(fields, "ip")] {
			t.Fatalf("identify goes out from the same card: %v", fields)
		}
	}
	if len(live.fields) != 2 {
		t.Fatalf("each answering device is identified once: %d", len(live.fields))
	}
}

func TestNewOnlyScansJustTheNetworksThatAppeared(t *testing.T) {
	service, _, from := groupService(t)
	all := GroupsOf(Networks(testCards()[:1], nil))[:2]
	if err := service.StartGroups("auto", "All", all[:1], int64(102), false); err != nil {
		t.Fatal(err)
	}
	waitDone(t, service)
	from.Delete("172.26.0.38")
	if err := service.StartGroups("auto", "All", all, int64(102), true); err != nil {
		t.Fatal(err)
	}
	status := waitDone(t, service)
	if _, again := from.Load("172.26.0.38"); again {
		t.Fatal("the network already scanned is not probed again")
	}
	if len(mustGet(status, "groups").([]any)) != 2 || len(mustGet(status, "found").([]any)) != 2 ||
		mustGet(status, "total") != int64(254) {
		t.Fatalf("earlier results stay, only the new network is probed: %v", status)
	}
	if err := service.StartGroups("auto", "All", all, int64(102), true); err != nil || service.Scanning() {
		t.Fatalf("nothing new starts nothing: %v", err)
	}
}

func TestClassicScanStatusHasNoGroups(t *testing.T) {
	service, _, _ := groupService(t)
	if _, err := service.Start("127.65.0.1-2", int64(102)); err != nil {
		t.Fatal(err)
	}
	status := waitDone(t, service)
	if _, has := status.Get("groups"); has {
		t.Fatal("the classic scan keeps Python's answer")
	}
}

// TestPortOpenFromUsesTheCardAddress probes a real listener from a chosen local address; an
// address this PC does not have cannot carry the probe.
func TestPortOpenFromUsesTheCardAddress(t *testing.T) {
	listener, err := net.Listen("tcp", "127.65.0.41:20141")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		for {
			connection, err := listener.Accept()
			if err != nil {
				return
			}
			connection.Close()
		}
	}()
	if _, open := PortOpenFrom("127.0.0.1", "127.65.0.41", 20141); !open {
		t.Fatal("the listener answers a probe from 127.0.0.1")
	}
	if _, open := PortOpenFrom("203.0.113.9", "127.65.0.41", 20141); open {
		t.Fatal("a probe from an address this PC does not have fails")
	}
}

// TestNearbyAddressesAreProbedFirst: workers take the plan in order, so every address of the /24
// around this PC starts before the far part of a /20 (at most two rounds of workers overlap).
func TestNearbyAddressesAreProbedFirst(t *testing.T) {
	service, _, _ := groupService(t)
	var mu sync.Mutex
	started := map[string]int{}
	service.probeFrom = func(_, host string, _ int64) (float64, bool) {
		mu.Lock()
		started[host] = len(started)
		mu.Unlock()
		time.Sleep(time.Millisecond) // a probe waits on the network, so workers stay in step
		return 0, false
	}
	wifi := GroupsOf(Networks(testCards()[1:2], nil))[:1]
	if err := service.StartGroups("auto", "All", wifi, int64(102), false); err != nil {
		t.Fatal(err)
	}
	waitDone(t, service)
	near := wifi[0].Hosts[:255]
	for _, host := range near {
		if started[host] >= 255+2*Parallel {
			t.Fatalf("%s started as number %d", host, started[host])
		}
	}
	if started["172.20.15.254"] < 255 {
		t.Fatal("the far end of the /20 comes after the nearby /24")
	}
}
