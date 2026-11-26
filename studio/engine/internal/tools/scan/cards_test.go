package scan

import (
	"strings"
	"testing"
)

func testCards() []Card {
	return []Card{
		{GUID: "eth", Name: "Ethernet", Kind: "ethernet", Status: "Up", Addresses: []CardAddress{
			{"172.26.0.251", 24}, {"192.168.235.251", 24}, {"172.26.0.9", 24}}},
		{GUID: "wifi", Name: "Wi-Fi", Kind: "wifi", Status: "Up", Addresses: []CardAddress{{"172.20.9.238", 16}}},
		{GUID: "vm", Name: "VMware VMnet1", Kind: "virtual", Status: "Up", Addresses: []CardAddress{{"192.168.240.1", 24}}},
		{GUID: "lab", Name: "ScadaBench Lab", Kind: "virtual_lab", Status: "Up", Addresses: []CardAddress{{"169.254.127.148", 16}}},
		{GUID: "usb", Name: "USB Ethernet", Kind: "ethernet", Status: "Disconnected", Addresses: []CardAddress{{"10.0.0.5", 24}}},
	}
}

func TestNetworksScanPhysicalCardsAndEveryNetworkOfACard(t *testing.T) {
	networks := Networks(testCards())
	var got []string
	for _, network := range networks {
		got = append(got, network.CardName+" "+network.Range+" "+network.State)
	}
	want := []string{
		"Ethernet 172.26.0.0/24 scan",        // two addresses in one /24 count once
		"Ethernet 192.168.235.0/24 scan",     // a card on two networks: both scanned
		"Wi-Fi 172.20.0.0/20 scan",           // a /16 narrowed to the /20 around this PC
		"VMware VMnet1 192.168.240.0/24 scan", // virtual: listed, the user may choose it
		"ScadaBench Lab  empty",              // stopped station: listed, says press Run
		"USB Ethernet 10.0.0.0/24 down",      // not connected: listed, refused with a reason
		"This PC: simulated IEDs 127.50.0.0/24 scan",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("networks\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if networks[2].Count != 4094 || !strings.Contains(networks[2].Note, "/16") {
		t.Fatalf("a /20 has 4094 hosts, this PC's own address included: %d %q", networks[2].Count, networks[2].Note)
	}
	if groups := GroupsOf(networks); len(groups) != 5 || groups[2].Local != "172.20.9.238" {
		t.Fatalf("groups %v", groups)
	}
}

func TestHostsStartNearThisPC(t *testing.T) {
	wifi := Networks(testCards())[2]
	hosts := wifi.Hosts()
	if len(hosts) != 4094 || hosts[0] != "172.20.9.0" || hosts[238] != "172.20.9.238" || hosts[255] != "172.20.9.255" {
		t.Fatalf("the /24 around this PC comes first, its own address too: %v ... %v", hosts[:3], hosts[250:258])
	}
	if hosts[256] != "172.20.0.1" || hosts[len(hosts)-1] != "172.20.15.254" {
		t.Fatalf("then the rest in order: %v %v", hosts[256], hosts[len(hosts)-1])
	}
	local := Networks(nil)[0].Hosts()
	if len(local) != 254 || local[0] != "127.50.0.1" {
		t.Fatalf("this PC %v", local[:2])
	}
}

func TestPlanTargetsReadsListsUpToAFullSlash20(t *testing.T) {
	hosts, err := PlanTargets("172.26.0.38, 172.26.0.40-42; 172.26.0.38")
	if err != nil || strings.Join(hosts, " ") != "172.26.0.38 172.26.0.40 172.26.0.41 172.26.0.42" {
		t.Fatalf("list %v %v", hosts, err)
	}
	if hosts, err = PlanTargets("10.1.0.0/20"); err != nil || len(hosts) != 4094 {
		t.Fatalf("a /20 is allowed: %d %v", len(hosts), err)
	}
	for text, want := range map[string]string{
		"":                         "Type one address",
		"10.1.0.0/19":              "at most 4096",
		"10.1.0.0/20, 10.2.0.0/24": "at most 4096",
		"224.0.0.1":                "Multicast",
		"10.0.0.300":               "not a valid",
		"10.0.0.9-3":               "lower to the higher",
	} {
		if _, err := PlanTargets(text); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%q: want %q, got %v", text, want, err)
		}
	}
}

func TestLocalForPicksTheCardAddressOnTheTargetNetwork(t *testing.T) {
	cards := testCards()
	for _, item := range []struct{ card, host, want string }{
		{"eth", "192.168.235.20", "192.168.235.251"},
		{"eth", "8.8.8.8", "172.26.0.251"},
		{"", "172.26.0.38", ""},
		{ThisPC, "127.50.0.2", ""},
	} {
		if got, err := LocalFor(cards, item.card, item.host); err != nil || got != item.want {
			t.Fatalf("%s %s: %q %v", item.card, item.host, got, err)
		}
	}
	for card, want := range map[string]string{"usb": "not connected", "lab": "no address", "gone": "not on this PC"} {
		if _, err := LocalFor(cards, card, "10.0.0.9"); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%s: want %q, got %v", card, want, err)
		}
	}
}

// The ScadaBench Lab card holds one /32 per simulated IED (measured on the owner's PC): it is
// listed with how many IEDs run and its own addresses are exactly the addresses probed (0246, 0248).
func TestLabCardScansItsIedAddresses(t *testing.T) {
	lab := Card{GUID: "lab", Name: "ScadaBench Lab", Kind: LabKind, Status: "Up", Addresses: []CardAddress{
		{"192.168.235.46", 32}, {"192.168.235.47", 32}, {"172.26.0.38", 32}, {"192.168.235.46", 32}, {"169.254.1.2", 16}}}
	networks := Networks([]Card{lab})
	if len(networks) != 2 || networks[0].State != NetworkScan || networks[0].Count != 3 ||
		networks[0].Range != "3 IEDs running" {
		t.Fatalf("lab network %+v", networks[0])
	}
	if hosts := networks[0].Hosts(); strings.Join(hosts, " ") != "192.168.235.46 192.168.235.47 172.26.0.38" {
		t.Fatalf("lab hosts %v", hosts)
	}
	if groups := GroupsOf(networks); groups[0].Local != "" {
		t.Fatalf("lab probes leave from the address Windows chooses: %q", groups[0].Local)
	}
	lab.Status = "Disconnected"
	if Networks([]Card{lab})[0].State != NetworkDown {
		t.Fatal("a lab card that is down is listed, not scanned")
	}
	lab.Status = "Up"
	if Networks([]Card{lab})[0].Key != "lab|lab" {
		t.Fatal("the lab key stays the same whatever IEDs run, so the choice is remembered")
	}
	lab.Addresses = []CardAddress{{"169.254.1.2", 16}}
	idle := Networks([]Card{lab})
	if len(idle) != 2 || idle[0].State != NetworkEmpty || idle[0].Count != 0 || !strings.Contains(idle[0].Note, "press Run") {
		t.Fatalf("a stopped station's lab card is listed and says why it is empty: %+v", idle[0])
	}
	if groups := GroupsOf(idle); len(groups) != 1 {
		t.Fatal("an empty lab card is not scanned")
	}
}

func TestNeighboursAreProbedFirst(t *testing.T) {
	targets := []target{{host: "10.0.0.1"}, {host: "10.0.0.2"}, {host: "10.0.0.3"}, {host: "10.0.0.4"}}
	ordered := neighboursFirst(targets, map[string]bool{"10.0.0.3": true, "10.0.0.9": true})
	var got []string
	for _, item := range ordered {
		got = append(got, item.host)
	}
	if strings.Join(got, " ") != "10.0.0.3 10.0.0.1 10.0.0.2 10.0.0.4" {
		t.Fatalf("known neighbours first, nothing added or lost: %v", got)
	}
	groups := []Group{{Key: "wifi|10.0.0.0/24", Hosts: []string{"10.0.0.1"}}, {Key: ThisPC, Hosts: []string{"127.50.0.2"}},
		{Key: "lab-guid|lab", Hosts: []string{"192.168.235.46"}}}
	if first := firstHosts(groups, map[string]bool{"10.0.0.3": true}); len(first) != 3 || !first["127.50.0.2"] ||
		!first["192.168.235.46"] || !first["10.0.0.3"] || first["10.0.0.1"] {
		t.Fatalf("this PC, the lab card and known neighbours go first: %v", first)
	}
	if len(neighboursFirst(targets, nil)) != 4 {
		t.Fatal("without a neighbour table the order stays")
	}
	if known := readNeighbours(); known == nil {
		t.Log("no neighbour table on this machine")
	}
}
