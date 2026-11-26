package toolsapi

import (
	"net/http"
	"strconv"
	"strings"

	"studio-engine/internal/api"
	"studio-engine/internal/apperr"
	"studio-engine/internal/pyjson"
	"studio-engine/internal/tools/pytext"
	"studio-engine/internal/tools/scan"
)

// FindRoutes are the Find IEDs routes only the Go engine serves (ADR-0152); the classic
// /tools/scan/preview and /start stay the Python ones.
var FindRoutes = map[string]bool{"GET /api/v1/tools/scan/networks": true, "PUT /api/v1/tools/scan/include": true,
	"PUT /api/v1/tools/scan/mode": true, "POST /api/v1/tools/scan/auto": true, "POST /api/v1/tools/scan/plan": true,
	"POST /api/v1/tools/scan/range": true}

// findRoutes are the Go-only Find IEDs modes (ADR-0152): Automatic scans every network of the
// connected cards, Specific range scans a typed list through a chosen card. The classic
// /tools/scan/preview and /start stay byte-identical to the frozen Python engine.
func (a *Area) findRoutes() []api.Route {
	return []api.Route{
		route("GET", "/tools/scan/networks", false, func(r *http.Request) (any, error) {
			return a.networks(r.URL.Query().Get("refresh") == "1")
		}),
		route("PUT", "/tools/scan/include", false, func(r *http.Request) (any, error) {
			data, err := body(r)
			if err != nil {
				return nil, err
			}
			card, isText := value(data, "card", nil).(string)
			on, isBool := value(data, "include", nil).(bool)
			if !isText || card == "" || !isBool {
				return nil, apperr.ValueError("Send the card and whether to include it")
			}
			if err := a.setIncluded(card, on); err != nil {
				return nil, err
			}
			return a.networks(false)
		}),
		route("PUT", "/tools/scan/mode", false, func(r *http.Request) (any, error) {
			data, err := body(r)
			if err != nil {
				return nil, err
			}
			mode := value(data, "mode", nil)
			if mode != "auto" && mode != "range" {
				return nil, apperr.ValueError("Mode is auto or range")
			}
			return a.deps.Memory.Update("find", pyjson.NewObject().Set("mode", mode))
		}),
		route("POST", "/tools/scan/auto", false, func(r *http.Request) (any, error) { return a.startAuto(r) }),
		route("POST", "/tools/scan/plan", false, func(r *http.Request) (any, error) {
			text, port, card, err := rangeRequest(r)
			if err != nil {
				return nil, err
			}
			group, err := a.rangeGroup(text, card)
			if err != nil {
				return nil, err
			}
			if err := scan.CheckPort(port); err != nil {
				return nil, err
			}
			return pyjson.NewObject().Set("count", int64(len(group.Hosts))).Set("first", group.Hosts[0]).
				Set("last", group.Hosts[len(group.Hosts)-1]).Set("port", port).Set("local", group.Local).
				Set("card_name", group.CardName), nil
		}),
		route("POST", "/tools/scan/range", false, func(r *http.Request) (any, error) {
			text, port, card, err := rangeRequest(r)
			if err != nil {
				return nil, err
			}
			group, err := a.rangeGroup(text, card)
			if err != nil {
				return nil, err
			}
			if err := a.deps.Scanner.StartGroups("range", text, []scan.Group{group}, port, false); err != nil {
				return nil, err
			}
			_, err = a.deps.Memory.Update("find", pyjson.NewObject().Set("mode", "range").Set("specific", text).
				Set("card", card).Set("port", port))
			return a.deps.Scanner.Status(), err
		}),
	}
}

func rangeRequest(r *http.Request) (string, any, string, error) {
	data, err := body(r)
	if err != nil {
		return "", nil, "", err
	}
	text, _ := value(data, "range", "").(string)
	card, _ := value(data, "card", "").(string)
	return strings.TrimSpace(text), value(data, "port", int64(102)), card, nil
}

// rangeGroup is the Specific range as one group, going out from the chosen card.
func (a *Area) rangeGroup(text, card string) (scan.Group, error) {
	hosts, err := scan.PlanTargets(text)
	if err != nil {
		return scan.Group{}, err
	}
	cards, err := a.cards(false)
	if err != nil {
		return scan.Group{}, err
	}
	local, err := scan.LocalFor(cards, card, hosts[0])
	if err != nil {
		return scan.Group{}, err
	}
	name := "Specific range" // Windows chooses the card
	for _, item := range cards {
		if item.GUID == card {
			name = item.Name
		}
	}
	return scan.Group{Key: "range", Card: card, CardName: name, Range: text, Local: local, Hosts: hosts}, nil
}

// startAuto scans every network the automatic plan marks "scan"; new_only scans only networks
// that the last automatic scan did not have (a card that was just plugged in).
func (a *Area) startAuto(r *http.Request) (any, error) {
	data, err := body(r)
	if err != nil {
		return nil, err
	}
	port := value(data, "port", int64(102))
	newOnly, _ := value(data, "new_only", false).(bool)
	cards, err := a.cards(newOnly)
	if err != nil {
		return nil, err
	}
	groups := scan.GroupsOf(scan.Networks(cards, a.included()))
	if err := a.deps.Scanner.StartGroups("auto", "All connected networks", groups, port, newOnly); err != nil {
		return nil, err
	}
	if _, err := a.deps.Memory.Update("find", pyjson.NewObject().Set("mode", "auto").Set("port", port)); err != nil {
		return nil, err
	}
	return a.deps.Scanner.Status(), nil
}

func (a *Area) cards(refresh bool) ([]scan.Card, error) {
	if a.deps.Cards == nil {
		return nil, nil
	}
	return a.deps.Cards(refresh)
}

// included is the remembered set of virtual/VPN cards the user switched on.
func (a *Area) included() map[string]bool {
	result := map[string]bool{}
	find, _ := a.deps.Memory.Get().Get("find")
	list, _ := value(find.(*pyjson.Object), "include", nil).([]any)
	for _, item := range list {
		result[pytext.Str(item)] = true
	}
	return result
}

func (a *Area) setIncluded(card string, on bool) error {
	current := a.included()
	current[card] = on
	list := []any{}
	for guid, kept := range current {
		if kept {
			list = append(list, guid)
		}
	}
	_, err := a.deps.Memory.Update("find", pyjson.NewObject().Set("include", list))
	return err
}

// networks answers the automatic plan, the cards for the pickers and the remembered settings.
func (a *Area) networks(refresh bool) (any, error) {
	cards, err := a.cards(refresh)
	if err != nil {
		return nil, err
	}
	var signature []string
	items := []any{}
	for _, network := range scan.Networks(cards, a.included()) {
		if network.State == scan.NetworkScan {
			signature = append(signature, network.Key)
		}
		items = append(items, pyjson.NewObject().Set("key", network.Key).Set("card", network.Card).
			Set("card_name", network.CardName).Set("kind", network.Kind).Set("own", network.Own).
			Set("range", network.Range).Set("count", int64(network.Count)).Set("state", network.State).
			Set("note", network.Note).Set("optional", network.Optional))
	}
	list := []any{}
	for _, card := range cards {
		addresses := []any{}
		for _, address := range card.Addresses {
			addresses = append(addresses, address.IP+"/"+strconv.Itoa(address.Prefix))
		}
		list = append(list, pyjson.NewObject().Set("guid", card.GUID).Set("name", card.Name).
			Set("kind", card.Kind).Set("status", card.Status).Set("addresses", addresses).
			Set("usable", scan.HasUsableAddress(card)))
	}
	settings, _ := a.deps.Memory.Get().Get("find")
	return pyjson.NewObject().Set("networks", items).Set("cards", list).
		Set("signature", strings.Join(signature, ",")).Set("settings", settings), nil
}

// connectThrough connects IED Explorer through the chosen card ("" = Windows chooses) and
// remembers the card for the next visit (ADR-0152).
func (a *Area) connectThrough(data *pyjson.Object, card any) (any, error) {
	guid, isText := card.(string)
	if !isText {
		return nil, apperr.ValueError("Send the network card as text")
	}
	host := value(data, "host", "")
	cards, err := a.cards(false)
	if err != nil {
		return nil, err
	}
	local, err := scan.LocalFor(cards, guid, pytext.Str(host))
	if err != nil {
		return nil, err
	}
	if _, err := a.deps.Memory.Update("explorer", pyjson.NewObject().Set("card", guid)); err != nil {
		return nil, err
	}
	return a.deps.Explorer.ConnectThrough(host, value(data, "port", int64(102)), local)
}
