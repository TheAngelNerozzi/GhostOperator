package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEmbeddedIssuerKeyShape(t *testing.T) {
	if len(edPub) != ed25519.PublicKeySize {
		t.Fatalf("embedded issuer key must be 32 bytes, got %d", len(edPub))
	}
	if !strings.EqualFold(hex.EncodeToString(edPub), edPubHex) {
		t.Fatal("edPub must decode exactly from edPubHex")
	}
}

func TestValidateKeyRoundTrip(t *testing.T) {
	// Tests sign with a throwaway keypair: the real private key is never
	// needed in this repo — swap the embedded public key for the test one.
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	edPub = pub
	t.Cleanup(func() { edPub = mustPub(edPubHex) })
	mc := getMachineCode()
	key := "GHOST-" + mc + "-" + strings.ToUpper(hex.EncodeToString(ed25519.Sign(priv, []byte(signPrefix+mc))))
	if !validateKey(key) {
		t.Fatalf("expected an issuer-signed key to validate")
	}
	if !validateKey(strings.ToLower(key)) { // pasted in lowercase must work too
		t.Fatalf("expected lowercase %q to validate", key[:32]+"…")
	}
	if !validateKey("  " + key + "  ") { // pasted with whitespace
		t.Fatalf("expected padded key to validate")
	}
}

func TestValidateKeyRejects(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	edPub = pub
	t.Cleanup(func() { edPub = mustPub(edPubHex) })
	mc := getMachineCode()
	sig := ed25519.Sign(priv, []byte(signPrefix+mc))
	h := strings.ToUpper(hex.EncodeToString(sig))
	bad := make([]byte, len(sig))
	copy(bad, sig)
	bad[0] ^= 1 // flip one signature bit
	for _, k := range []string{
		"",
		"GHOST-8F3A-7E98",            // legacy symmetric key
		"GHOST-ABCD-648C",            // legacy symmetric key
		"GHOST-" + mc + "-" + h[:16], // truncated prefix: only the FULL signature verifies offline
		"GHOST-" + mc + "-" + strings.ToUpper(hex.EncodeToString(bad)), // corrupted signature
		"GHOST-XXXX-" + h,                    // foreign machine code
		"GHOST-" + mc + "-" + h[:126] + "ZZ", // non-hex tail
		"PIZZA-" + mc + "-" + h,              // wrong prefix
		"GHOST_" + mc + "_" + h,              // wrong separators
	} {
		if validateKey(k) {
			t.Fatalf("expected %q to be rejected", k[:min(24, len(k))]+"…")
		}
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
