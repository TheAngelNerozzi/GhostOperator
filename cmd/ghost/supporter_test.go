package main

import (
	"strings"
	"testing"
)

func TestValidateKeyGolden(t *testing.T) {
	// Golden value from the spec: SHA256("GHOSTOPERATOR_V2_SALT:ABCD")[:4] = 648C.
	if !validateKey("GHOST-ABCD-648C") {
		t.Fatal("expected the golden key GHOST-ABCD-648C to validate")
	}
}

func TestValidateKeyRoundTrip(t *testing.T) {
	for _, xxxx := range []string{"0000", "ABCD", "DEAD", "BEEF", "1234", "FFFF"} {
		key := deriveKey(xxxx)
		if !validateKey(key) {
			t.Fatalf("expected derived key %q to validate", key)
		}
		if !validateKey(strings.ToLower(key)) { // pasted in lowercase must work too
			t.Fatalf("expected lowercase %q to validate", key)
		}
		if !validateKey("  " + key + "  ") { // pasted with whitespace
			t.Fatalf("expected padded %q to validate", key)
		}
	}
}

func TestValidateKeyRejects(t *testing.T) {
	for _, bad := range []string{
		"",
		"GHOST-ABCD",
		"GHOST-ABCD-648X",  // wrong suffix
		"GHOST-AB12-648C",  // right suffix for ABCD, wrong seed
		"GHOST-ABCDE-648C", // seed too long
		"GHOST-AB-648C",    // seed too short
		"GHOST-ABCD-648CC", // suffix too long
		"PIZZA-ABCD-648C",  // wrong prefix
		"GHOST_ABCD_648C",  // wrong separator
	} {
		if validateKey(bad) {
			t.Fatalf("expected %q to be rejected", bad)
		}
	}
}

func TestSkinRegistry(t *testing.T) {
	if len(skins) != 5 {
		t.Fatalf("expected 5 skins, got %d", len(skins))
	}
	if skins[0].supporter {
		t.Fatal("Classic Ghost must be free")
	}
	for _, s := range skins[1:] {
		if !s.supporter {
			t.Fatalf("expected %q to be supporter-only", s.id)
		}
	}
	if currentSkin().id != "classic" {
		t.Fatalf("expected default skin classic, got %q", license.Skin)
	}
}
