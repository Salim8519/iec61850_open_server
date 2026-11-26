package app

import (
	"studio-engine/internal/api"
	"studio-engine/internal/api/snmpapi"
	"studio-engine/internal/api/toolsapi"
	"studio-engine/internal/gateway"
	"studio-engine/internal/gateway/service"
	"studio-engine/internal/netcfg"
	"studio-engine/internal/pyjson"
	"studio-engine/internal/runtime/ports"
	"studio-engine/internal/scl"
	snmpservice "studio-engine/internal/snmp/service"
	"studio-engine/internal/tools/control"
	"studio-engine/internal/tools/explorer"
	"studio-engine/internal/tools/memory"
	"studio-engine/internal/tools/scan"
)

// wireTools builds create_app's tools: one studio_control client shared by the Explorer
// and the gateway, tool memory, the Explorer (bus-only events), Find IEDs, the station
// gateway on the value hub, the SCADA master (coordinator.emit) and the protocol converter.
func (e *Engine) wireTools() []api.Route {
	o := e.options
	bus := e.bus
	store := memory.New(o.DataDir)
	if e.Control == nil { // wireLive may have made it for Devices commands (ADR-0138)
		e.Control = control.NewClient(o.native("studio_control.exe"), nil)
	}
	e.Explorer = explorer.NewService(o.native("studio_live.exe"), nil, func(kind string, payload *pyjson.Object) {
		publish(bus, o.Logf, kind, payload)
	}, store, e.Control)
	e.Scanner = scan.NewService(o.native("studio_live.exe"), store, nil, nil)
	// The gateway reads ied["state"] (point values, command check): IEDs with the runtime overlay.
	e.Gateway = service.NewManager(gatewayProjects{e.Projects, e.Runtime}, ports.Gateway(e.Runtime), e.Control,
		o.native("studio_gateway.exe"), nil)
	e.Master = service.NewMaster(e.Projects, e.Runtime.Emit, o.native("studio_master.exe"), nil)
	e.Master.Adapters = func() ([]netcfg.Adapter, error) { // the Network lists (ADR-0123, ADR-0124)
		raw, err := netcfg.RawAdapters()
		return netcfg.Normalize(raw), err
	}
	e.Gateway.Adapters = e.Master.Adapters
	e.Gateway.HasAddress = netcfg.HasAddress // "Address gone" while running (change 0221)
	e.Gateway.Converter = &service.Converter{Master: e.Master}
	e.Gateway.Typed = ports.GatewayTyped(e.Runtime) // SCADA select / execute / cancel (ADR-0107)
	gateway.ExtendedControls = typedControlsOf      // BSC/APC/INC links and Add points (ADR-0104)
	// Python's gateway diffed every point each 100 ms and so saw converter values; the Go
	// gateway is change-driven, so new device values mark the converter's points.
	e.Master.OnValues = e.Gateway.MarkRemote
	// The Go-only SNMP devices tool (ADR-0092): studio_snmp runs only while SNMP is in use.
	e.SNMP = snmpservice.New(e.Projects, o.native("studio_snmp.exe"), o.DataDir, nil, o.Logf)
	routes := toolsapi.New(toolsapi.Deps{Explorer: e.Explorer, Scanner: e.Scanner, Memory: store,
		Gateway: e.Gateway, Master: e.Master, Projects: e.Projects, Runtime: e.Runtime, Cards: e.scanCards}).Routes()
	return append(routes, snmpapi.New(e.SNMP).Routes()...)
}

// typedControlsOf is an IED's typed control list from its stored SCL (ADR-0104); none when the
// SCL cannot be read, so a link to a typed control is refused in words instead.
func typedControlsOf(ied *pyjson.Object) []any {
	text := func(key string) string { value, _ := ied.Get(key); result, _ := value.(string); return result }
	list, err := scl.CachedExtendedControls(text("id"), text("name"), text("source"))
	if err != nil {
		return nil
	}
	return list
}

// scanCards lists the network cards for Find IEDs and IED Explorer (ADR-0152) from the Network
// service's 10 s adapter cache (wirePlatform sets it after the tools; before that, a fresh list).
func (e *Engine) scanCards(refresh bool) ([]scan.Card, error) {
	var adapters []netcfg.Adapter
	var err error
	if e.Network != nil {
		adapters, err = e.Network.Adapters(refresh)
	} else {
		raw, rawErr := netcfg.RawAdapters()
		adapters, err = netcfg.Normalize(raw), rawErr
	}
	cards := make([]scan.Card, 0, len(adapters))
	for _, adapter := range adapters {
		card := scan.Card{GUID: adapter.GUID, Name: adapter.Name, Kind: adapter.Kind, Status: adapter.Status}
		for _, address := range adapter.Addresses {
			card.Addresses = append(card.Addresses, scan.CardAddress{IP: address.IP, Prefix: int(address.Prefix)})
		}
		cards = append(cards, card)
	}
	return cards, err
}
