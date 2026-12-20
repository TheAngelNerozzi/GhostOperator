package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDeriveKeyGolden(t *testing.T) {
	// Golden values from the spec:
	// SHA256("GHOSTOPERATOR_V2_LOCK:8F3A")[:4] = 7E98
	// SHA256("GHOSTOPERATOR_V2_LOCK:ABCD")[:4] = 1D89
	if got := deriveKey("8F3A"); got != "GHOST-8F3A-7E98" {
		t.Fatalf("deriveKey(8F3A) = %q, want GHOST-8F3A-7E98", got)
	}
	if got := deriveKey("ABCD"); got != "GHOST-ABCD-1D89" {
		t.Fatalf("deriveKey(ABCD) = %q, want GHOST-ABCD-1D89", got)
	}
}

func TestGetMachineCodeShape(t *testing.T) {
	mc := getMachineCode()
	if len(mc) != 4 {
		t.Fatalf("machine code %q must be 4 chars", mc)
	}
	for _, c := range mc {
		if !strings.ContainsRune(hexDigits, c) {
			t.Fatalf("machine code %q must be uppercase hex", mc)
		}
	}
}

func TestValidateKeyRoundTrip(t *testing.T) {
	key := deriveKey(getMachineCode())
	if !validateKey(key) {
		t.Fatalf("expected this PC's key %q to validate", key)
	}
	if !validateKey(strings.ToLower(key)) { // pasted in lowercase must work too
		t.Fatalf("expected lowercase %q to validate", key)
	}
	if !validateKey("  " + key + "  ") { // pasted with whitespace
		t.Fatalf("expected padded %q to validate", key)
	}
}

func TestValidateKeyMachineLock(t *testing.T) {
	// A key derived for a foreign machine code can never validate here:
	// "XXXX" is not hex, so it can never equal getMachineCode().
	if validateKey(deriveKey("XXXX")) {
		t.Fatal("a foreign machine's key must be rejected on this PC")
	}
	// The legacy pre-machine-lock golden key must be rejected too.
	if validateKey("GHOST-ABCD-648C") {
		t.Fatal("legacy non-locked keys must be rejected")
	}
}

func TestValidateKeyRejects(t *testing.T) {
	good := deriveKey(getMachineCode())
	broken := good[:14]
	if good[14] == '0' {
		broken += "1" // corrupt the signature deterministically
	} else {
		broken += "0"
	}
	for _, bad := range []string{
		"",
		"GHOST-8F3A",
		broken,                       // wrong signature
		"GHOST-ABCDE-" + good[11:15], // seed too long
		"GHOST-AB-" + good[11:15],    // seed too short
		good + "C",                   // suffix too long
		"PIZZA-" + good[6:15],        // wrong prefix
		"GHOST_" + good[6:10] + "_" + good[11:15], // wrong separator
	} {
		if validateKey(bad) {
			t.Fatalf("expected %q to be rejected", bad)
		}
	}
}

func TestLicenseMachineBinding(t *testing.T) {
	p := filepath.Join(t.TempDir(), "state.json")
	statePathOverride = p
	defer func() { statePathOverride = "" }()
	defer func() { license.Unlocked, license.PC, license.Skin = false, "", "classic" }()
	license.Unlocked, license.PC = false, ""
	if err := unlockPack(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte(`"pc":"`+getMachineCode()+`"`)) {
		t.Fatalf("state.json must record this PC's machine code, got %s", data)
	}
	// Same PC: the unlock survives a restart.
	license.Unlocked = false
	loadLicense()
	if !license.Unlocked {
		t.Fatal("expected the unlock to survive a restart on the same PC")
	}
	// Foreign PC: the same file must NOT unlock.
	os.WriteFile(p, []byte(`{"unlocked":true,"skin":"matrix","pc":"XXXX"}`), 0o600)
	license.Unlocked = true
	loadLicense()
	if license.Unlocked {
		t.Fatal("state.json copied from another PC must not unlock")
	}
	if license.Skin != "matrix" {
		t.Fatalf("skin should still load from a foreign file, got %q", license.Skin)
	}
	// Legacy file without a pc field: locked as well.
	os.WriteFile(p, []byte(`{"unlocked":true,"skin":"classic"}`), 0o600)
	license.Unlocked = true
	loadLicense()
	if license.Unlocked {
		t.Fatal("legacy state without a machine binding must not unlock")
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
