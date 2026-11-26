package toolsapi

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"studio-engine/internal/tools/memory"
	"studio-engine/internal/tools/nativetest"
	"studio-engine/internal/tools/scan"
)

// findDeps has a loopback-only card (nothing to scan), a virtual card and an unplugged card (ADR-0152).
func findDeps(t *testing.T) Deps {
	deps := newDeps(&fakeProjects{}, &fakeRuntime{state: "stopped"},
		map[string]string{"live": nativetest.Program(t, "studio_live.exe")})
	deps.Memory = memory.New(t.TempDir())
	deps.Cards = func(bool) ([]scan.Card, error) {
		return []scan.Card{
			{GUID: "eth", Name: "Ethernet", Kind: "ethernet", Status: "Up",
				Addresses: []scan.CardAddress{{IP: "127.0.0.1", Prefix: 8}}},
			{GUID: "vm", Name: "VMware VMnet1", Kind: "virtual", Status: "Up",
				Addresses: []scan.CardAddress{{IP: "192.168.240.1", Prefix: 24}}},
			{GUID: "usb", Name: "USB Ethernet", Kind: "ethernet", Status: "Disconnected",
				Addresses: []scan.CardAddress{{IP: "10.0.0.5", Prefix: 24}}},
		}, nil
	}
	return deps
}

func jsonOf(t *testing.T, text string) map[string]any {
	var result map[string]any
	if err := json.Unmarshal([]byte(text), &result); err != nil {
		t.Fatalf("%v: %s", err, text)
	}
	return result
}

func TestFindRoutesPlanIncludeAndRemember(t *testing.T) {
	srv := server(t, findDeps(t))
	status, body := call(t, srv, "GET", "/tools/scan/networks", "")
	answer := jsonOf(t, body)
	if status != 200 || answer["signature"] != "this-pc" {
		t.Fatalf("127.0.0.1 is loopback, so only this PC is scanned: %d %s", status, body)
	}
	states := []string{}
	for _, item := range answer["networks"].([]any) {
		network := item.(map[string]any)
		states = append(states, network["card_name"].(string)+":"+network["state"].(string))
	}
	if strings.Join(states, " ") != "VMware VMnet1:off USB Ethernet:down This PC: simulated IEDs:scan" {
		t.Fatalf("states %v", states)
	}
	_, body = call(t, srv, "PUT", "/tools/scan/include", `{"card": "vm", "include": true}`)
	if !strings.Contains(jsonOf(t, body)["signature"].(string), "vm|192.168.240.0/24") {
		t.Fatalf("an included virtual card is scanned: %s", body)
	}
	status, body = call(t, srv, "POST", "/tools/scan/plan", `{"range": "192.168.240.10-12, 192.168.240.20", "port": 102, "card": "vm"}`)
	plan := jsonOf(t, body)
	if status != 200 || plan["count"] != 4.0 || plan["local"] != "192.168.240.1" || plan["card_name"] != "VMware VMnet1" {
		t.Fatalf("plan %d %s", status, body)
	}
	status, body = call(t, srv, "POST", "/tools/scan/plan", `{"range": "10.0.0.0/24", "card": "usb"}`)
	if status != 400 || !strings.Contains(body, "not connected") {
		t.Fatalf("an unplugged card is refused in words: %d %s", status, body)
	}
	status, body = call(t, srv, "POST", "/tools/scan/plan", `{"range": "10.0.0.0/19"}`)
	if status != 400 || !strings.Contains(body, "4096") {
		t.Fatalf("more than a /20 is refused: %d %s", status, body)
	}
}

func TestFindRoutesScanARangeThroughACard(t *testing.T) {
	deps := findDeps(t)
	srv := server(t, deps)
	status, body := call(t, srv, "POST", "/tools/scan/range", `{"range": "127.65.0.51-52", "port": 20151, "card": ""}`)
	if status != 200 || jsonOf(t, body)["mode"] != "range" {
		t.Fatalf("start %d %s", status, body)
	}
	deadline := time.Now().Add(10 * time.Second)
	for deps.Scanner.Scanning() && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	_, body = call(t, srv, "GET", "/tools/scan", "")
	result := jsonOf(t, body)
	group := result["groups"].([]any)[0].(map[string]any)
	if result["state"] != "done" || group["local"] != "" || group["probed"] != 2.0 ||
		group["card_name"] != "Specific range" {
		t.Fatalf("result %s", body)
	}
	_, body = call(t, srv, "GET", "/tools/memory", "")
	find := jsonOf(t, body)["find"].(map[string]any)
	if find["mode"] != "range" || find["specific"] != "127.65.0.51-52" || find["card"] != "" || find["port"] != 20151.0 {
		t.Fatalf("remembered %v", find)
	}
}
