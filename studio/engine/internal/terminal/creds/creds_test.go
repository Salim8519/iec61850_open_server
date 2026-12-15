package creds

import (
	"errors"
	"runtime"
	"strings"
	"testing"
)

// Entry names are fixed per project and session; ids that are not plain cannot be remembered.
func TestNamesAndTheMemoryStore(t *testing.T) {
	if name := Name("p-1", "s0a1b2c3d4e"); name != "ScadaBench/terminal/p-1/s0a1b2c3d4e" {
		t.Fatal(name)
	}
	for _, bad := range [][2]string{{"", "s1"}, {"p1", ""}, {"p/1", "s1"}, {"p1", "s 1"}, {"p1", strings.Repeat("s", 81)}} {
		if Name(bad[0], bad[1]) != "" {
			t.Fatalf("%q accepted", bad)
		}
	}
	store := NewMemory()
	if err := store.Put("a", "admin", "pw"); err != nil {
		t.Fatal(err)
	}
	if secret, found, _ := store.Get("a"); !found || secret != "pw" {
		t.Fatal("not kept")
	}
	if err := store.Put("b", "admin", strings.Repeat("x", MaxSecret+1)); !errors.Is(err, ErrTooLong) {
		t.Fatal(err)
	}
	_ = store.Delete("a")
	_ = store.Delete("never there")
	if _, found, _ := store.Get("a"); found || len(store.Names()) != 0 {
		t.Fatal("not deleted")
	}
}

// Outside Windows nothing is remembered: every password is asked for.
func TestOtherSystemsRememberNothing(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has Credential Manager")
	}
	store := System()
	if store.Available() || !errors.Is(store.Put("a", "u", "pw"), ErrUnavailable) {
		t.Fatal("a store outside Windows")
	}
	if _, found, err := store.Get("a"); found || err != nil || store.Delete("a") != nil {
		t.Fatal("unexpected answer")
	}
}
