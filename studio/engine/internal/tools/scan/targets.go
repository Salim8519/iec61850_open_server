package scan

import (
	"strconv"
	"strings"

	"studio-engine/internal/apperr"
)

// MaxTargets is the most addresses one Find IEDs scan probes in the Go-only modes (a /20).
const MaxTargets = 4096

const (
	textListEmpty = "Type one address (172.26.0.38), a range (172.26.0.20-60), a network (172.26.0.0/24) " +
		"or a list of them separated by commas"
	textListLarge = "Scan at most 4096 addresses at once (a /20 network) so the scan stays quick and polite"
)

// PlanTargets reads the Specific range box (ADR-0152): one address, a range, a network up to a
// /20, or a comma-separated list of them. Addresses are kept in the typed order, each once.
func PlanTargets(text string) ([]string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, apperr.ValueError(textListEmpty)
	}
	seen := map[uint32]bool{}
	var hosts []string
	for _, part := range strings.FieldsFunc(text, func(r rune) bool { return r == ',' || r == ';' }) {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		first, last, err := wideBounds(part)
		if err != nil {
			return nil, err
		}
		if uint64(last)-uint64(first)+1 > MaxTargets {
			return nil, apperr.ValueError(textListLarge)
		}
		for address := first; ; address++ {
			if address>>28 == 0xe || address == 0 || address == ^uint32(0) {
				return nil, apperr.ValueError(textSpecial)
			}
			if !seen[address] {
				seen[address] = true
				hosts = append(hosts, format(address))
				if len(hosts) > MaxTargets {
					return nil, apperr.ValueError(textListLarge)
				}
			}
			if address == last {
				break
			}
		}
	}
	if len(hosts) == 0 {
		return nil, apperr.ValueError(textListEmpty)
	}
	return hosts, nil
}

// wideBounds is bounds for one part of the list, accepting networks down to a /20.
func wideBounds(text string) (uint32, uint32, error) {
	if strings.Contains(text, "-") {
		return bounds(text)
	}
	network, prefix, err := parseNetwork(text)
	if err != nil {
		return 0, 0, apperr.ValueError("'" + text + "' is not a valid address, range or network")
	}
	if prefix < WidestPrefix {
		return 0, 0, apperr.ValueError(textListLarge)
	}
	broadcast := network | ^mask(prefix)
	if prefix < 31 {
		return network + 1, broadcast - 1, nil
	}
	return network, broadcast, nil
}

// LocalFor is the address of card that a scan or a connection to host goes out from: its address
// on host's network when it has one, else its first usable address. "" card means Windows
// chooses. A card that is not connected, or has no usable address, is refused in words.
func LocalFor(cards []Card, card, host string) (string, error) {
	if card == "" || card == ThisPC {
		return "", nil
	}
	for _, item := range cards {
		if item.GUID != card {
			continue
		}
		if item.Status != "Up" {
			return "", apperr.ValueError(item.Name + " is not connected. Plug it in or choose another card.")
		}
		target, targetErr := parseAddress(host)
		fallback := ""
		for _, address := range item.Addresses {
			own, ok := usableAddress(address)
			if !ok {
				continue
			}
			if fallback == "" {
				fallback = address.IP
			}
			if targetErr == nil && own&mask(address.Prefix) == target&mask(address.Prefix) {
				return address.IP, nil
			}
		}
		if fallback == "" {
			return "", apperr.ValueError(item.Name + " has no address to scan from")
		}
		return fallback, nil
	}
	return "", apperr.ValueError("That network card is not on this PC any more; choose another one")
}

// HasUsableAddress says whether a card has an address a scan or a connection can go out from.
func HasUsableAddress(card Card) bool {
	for _, address := range card.Addresses {
		if _, ok := usableAddress(address); ok {
			return true
		}
	}
	return false
}

// countText is "4,094" style thousands for messages.
func countText(count int) string {
	text := strconv.Itoa(count)
	for index := len(text) - 3; index > 0; index -= 3 {
		text = text[:index] + "," + text[index:]
	}
	return text
}
