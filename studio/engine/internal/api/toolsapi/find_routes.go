package toolsapi

import (
	"net/http"
	"strings"

	"studio-engine/internal/api"
	"studio-engine/internal/apperr"
	"studio-engine/internal/pyjson"
	"studio-engine/internal/tools/pytext"
	"studio-engine/internal/tools/scan"
)

// FindRoutes are the Find IEDs routes only the Go engine serves (ADR-0152, change 0248); the classic
// /tools/scan/preview and /start stay the Python ones.
var FindRoutes = map[string]bool{"GET /api/v1/tools/scan/networks": true, "POST /api/v1/tools/scan/network": true,
	"POST /api/v1/tools/scan/plan": true, "POST /api/v1/tools/scan/range": true}

// findRoutes are the Go-only Find IEDs routes (change 0248): the user chooses one network of one card
// and presses Search; nothing is scanned by itself. Typed addresses go out from a chosen card. The
// classic /tools/scan/preview and /start stay byte-identical to the frozen Python engine.
func (a *Area) findRoutes() []api.Route {
	return []api.Route{
		route("GET", "/tools/scan/networks", false, func(r *http.Request) (any, error) {
			return a.networks(r.URL.Query().Get("refresh") == "1")
		}),
		route("POST", "/tools/scan/network", false, func(r *http.Request) (any, error) { return a.searchNetwork(r) }),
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
			if err := a.deps.Scanner.StartGroups("range", text, []scan.Group{group}, port); err != nil {
				return nil, err
			}
			_, err = a.deps.Memory.Update("find", pyjson.NewObject().Set("network", scan.TypedChoice).Set("specific", text).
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


func (a *Area) cards(refresh bool) ([]scan.Card, error) {
	if a.deps.Cards == nil {
		return nil, nil
	}
	return a.deps.Cards(refresh)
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
