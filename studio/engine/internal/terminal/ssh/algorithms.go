package ssh

import (
	"slices"
	"strings"

	xssh "golang.org/x/crypto/ssh"
)

// Algorithm lists, best first. The old ones are offered only when a session allows them
// (TERM-42); a link that uses one shows "Weak encryption".
var (
	modernKex = []string{"curve25519-sha256", "curve25519-sha256@libssh.org", "ecdh-sha2-nistp256",
		"ecdh-sha2-nistp384", "ecdh-sha2-nistp521", "diffie-hellman-group14-sha256", "diffie-hellman-group16-sha512",
		"diffie-hellman-group-exchange-sha256"}
	oldKex = []string{"diffie-hellman-group14-sha1", "diffie-hellman-group-exchange-sha1", "diffie-hellman-group1-sha1"}

	modernCiphers = []string{"aes128-gcm@openssh.com", "aes256-gcm@openssh.com", "chacha20-poly1305@openssh.com",
		"aes128-ctr", "aes192-ctr", "aes256-ctr"}
	oldCiphers = []string{"aes128-cbc", "3des-cbc"}

	modernMACs = []string{"hmac-sha2-256-etm@openssh.com", "hmac-sha2-512-etm@openssh.com", "hmac-sha2-256", "hmac-sha2-512"}
	oldMACs    = []string{"hmac-sha1", "hmac-sha1-96"}

	modernHostKeys = []string{xssh.KeyAlgoED25519, xssh.KeyAlgoECDSA256, xssh.KeyAlgoECDSA384, xssh.KeyAlgoECDSA521,
		xssh.KeyAlgoRSASHA512, xssh.KeyAlgoRSASHA256}
	oldHostKeys = []string{xssh.KeyAlgoRSA, xssh.KeyAlgoDSA}
)

// offer is what the client proposes.
type offer struct {
	kex, ciphers, macs, hostKeys []string
}

func offerFor(legacy bool, known []string) offer {
	o := offer{kex: modernKex, ciphers: modernCiphers, macs: modernMACs, hostKeys: modernHostKeys}
	if legacy {
		o = offer{kex: concat(modernKex, oldKex), ciphers: concat(modernCiphers, oldCiphers),
			macs: concat(modernMACs, oldMACs), hostKeys: concat(modernHostKeys, oldHostKeys)}
	}
	if algorithms := hostKeyAlgorithms(known, o.hostKeys); len(algorithms) > 0 {
		o.hostKeys = algorithms // ask for the key type already trusted, so a second key is not taken for a change
	}
	return o
}

// hostKeyAlgorithms are the offered algorithms that can show a key of the known types.
func hostKeyAlgorithms(knownTypes, offered []string) []string {
	var out []string
	for _, algorithm := range offered {
		keyType := algorithm
		if algorithm == xssh.KeyAlgoRSASHA256 || algorithm == xssh.KeyAlgoRSASHA512 {
			keyType = xssh.KeyAlgoRSA
		}
		if slices.Contains(knownTypes, keyType) {
			out = append(out, algorithm)
		}
	}
	return out
}

func (o offer) apply(config *xssh.ClientConfig) {
	config.KeyExchanges, config.Ciphers, config.MACs = o.kex, o.ciphers, o.macs
	config.HostKeyAlgorithms = o.hostKeys
}

// chosen is what a handshake agreed on (RFC 4253 7.1: the client's first that the server has).
type chosen struct {
	kex, hostKey, cipher, mac string
	server                    string // the server's software, from its version line
}

// choose works out the agreed algorithms from the server's KEXINIT lists.
func choose(o offer, server serverLists) chosen {
	first := func(client, theirs []string) string {
		for _, name := range client {
			if slices.Contains(theirs, name) {
				return name
			}
		}
		return ""
	}
	c := chosen{kex: first(o.kex, server.kex), hostKey: first(o.hostKeys, server.hostKeys),
		cipher: first(o.ciphers, server.ciphers)}
	if !aead(c.cipher) {
		c.mac = first(o.macs, server.macs)
	}
	return c
}

func aead(cipher string) bool {
	return strings.Contains(cipher, "gcm") || strings.HasPrefix(cipher, "chacha20")
}

// weak reports whether any agreed algorithm is an old one.
func (c chosen) weak() bool {
	return slices.Contains(oldKex, c.kex) || slices.Contains(oldCiphers, c.cipher) ||
		slices.Contains(oldMACs, c.mac) || slices.Contains(oldHostKeys, c.hostKey)
}

// text is the link for the status bar: "OpenSSH_9.6 · aes128-gcm · curve25519-sha256".
func (c chosen) text() string {
	parts := []string{}
	for _, part := range []string{c.server, strings.TrimSuffix(c.cipher, "@openssh.com"), c.kex} {
		if part != "" {
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, " · ")
}

// onlyOld reports whether the server offers no modern choice in some list but an old one: the
// session must allow old algorithms to connect.
func onlyOld(server serverLists) bool {
	lists := []struct{ theirs, modern, old []string }{
		{server.kex, modernKex, oldKex}, {server.ciphers, modernCiphers, oldCiphers},
		{server.hostKeys, modernHostKeys, oldHostKeys},
	}
	if !slices.ContainsFunc(server.ciphers, func(name string) bool { return aead(name) && slices.Contains(modernCiphers, name) }) {
		lists = append(lists, struct{ theirs, modern, old []string }{server.macs, modernMACs, oldMACs})
	}
	for _, list := range lists {
		if !overlaps(list.theirs, list.modern) && overlaps(list.theirs, list.old) {
			return true
		}
	}
	return false
}

func overlaps(a, b []string) bool {
	return slices.ContainsFunc(a, func(name string) bool { return slices.Contains(b, name) })
}

func concat(lists ...[]string) []string {
	var out []string
	for _, list := range lists {
		out = append(out, list...)
	}
	return out
}
