package toolsapi

import (
	"net/http"
	"strconv"

	"studio-engine/internal/apperr"
	"studio-engine/internal/pyjson"
	"studio-engine/internal/tools/scan"
)

// networks answers every network of every card for the Network list, the network chosen when the
// page opens (the last one, else the best guess), the cards for the typed addresses and the
// remembered settings. refresh reads the cards from Windows now instead of the 10 s list.
func (a *Area) networks(refresh bool) (any, error) {
	cards, err := a.cards(refresh)
	if err != nil {
		return nil, err
	}
	networks := scan.Networks(cards)
	items := []any{}
	for _, network := range networks {
		items = append(items, pyjson.NewObject().Set("key", network.Key).Set("card", network.Card).
			Set("card_name", network.CardName).Set("kind", network.Kind).Set("own", network.Own).
			Set("range", network.Range).Set("count", int64(network.Count)).Set("state", network.State).
			Set("note", network.Note))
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
	remembered, _ := value(settings.(*pyjson.Object), "network", "").(string)
	return pyjson.NewObject().Set("networks", items).Set("cards", list).
		Set("chosen", scan.Choose(networks, remembered)).Set("settings", settings), nil
}

// searchNetwork scans the one network the user chose, with the cards read from Windows now, so a
// station started a moment ago is seen. An unplugged card or a stopped lab network is refused in
// words; the choice and port are remembered.
func (a *Area) searchNetwork(r *http.Request) (any, error) {
	data, err := body(r)
	if err != nil {
		return nil, err
	}
	key, _ := value(data, "network", "").(string)
	port := value(data, "port", int64(102))
	if err := scan.CheckPort(port); err != nil {
		return nil, err
	}
	cards, err := a.cards(true)
	if err != nil {
		return nil, err
	}
	network, found := scan.Lookup(scan.Networks(cards), key)
	switch {
	case !found:
		return nil, apperr.ValueError("That network is no longer on this PC. Choose another network.")
	case network.State == scan.NetworkDown:
		return nil, apperr.ValueError(network.CardName + " is not connected. Plug in its cable, then press Search.")
	case network.State == scan.NetworkEmpty:
		return nil, apperr.ValueError("No IEDs are running on the ScadaBench Lab network. Press Run first, then Search.")
	}
	label := network.CardName + " " + network.Range
	if err := a.deps.Scanner.StartGroups("network", label, scan.GroupsOf([]scan.Network{network}), port); err != nil {
		return nil, err
	}
	if _, err := a.deps.Memory.Update("find", pyjson.NewObject().Set("network", key).Set("port", port)); err != nil {
		return nil, err
	}
	return a.deps.Scanner.Status(), nil
}
