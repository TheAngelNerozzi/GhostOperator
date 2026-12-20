package main

// Offline Supporter Pack: machine-locked, asymmetrically-signed license keys,
// persistent state and the skin registry. Pure stdlib — no network, no DLLs.
// A key is GHOST-<MC>-<SIG> where MC is the PC's 4-hex machine code (SHA256
// over the Windows MachineGuid) and SIG is the issuer's Ed25519 signature
// (128 uppercase hex chars) over "GHOST_V2:"+MC. Only the PUBLIC half of the
// issuer key ships in this repo; the private half lives solely in the
// api/verify-tx serverless function's environment, so nobody reading this
// public source can forge a key — and verification works fully offline.
//
// Deliberately dependency-light: no encoding/json, strings, hex or filepath —
// the helpers below are a few bytes of hand-rolled ASCII work so the exe
// stays ~2MB (bytes, strconv and crypto/ed25519 are already linked).

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"image"
	"os"
	"strconv"
)

const (
	signPrefix = "GHOST_V2:"
	hexDigits  = "0123456789ABCDEF"
	keyLen     = 139 // "GHOST-" + 4 hex MC + "-" + 128 hex signature
)

// edPubHex is the license issuer's Ed25519 PUBLIC key (32 bytes). The private
// half exists only as GHOST_ED25519_PRIVATE_KEY in the api/verify-tx Vercel
// environment — keys cannot be forged from this public source code.
const edPubHex = "D9D73DFC21D85F8D0DEAF9BAADD87EA7DE48AE9CEDC0911BF6B7B2BEA48C3E1A"

// edPub is parsed once at init; a malformed constant fails fast on startup.
var edPub = mustPub(edPubHex)

func mustPub(h string) ed25519.PublicKey {
	b := hexBytes(h)
	if len(b) != ed25519.PublicKeySize {
		panic("bad embedded license public key")
	}
	return ed25519.PublicKey(b)
}

type licenseState struct {
	Unlocked bool
	Skin     string
	PC       string // machine code the pack was unlocked on
}

var license = licenseState{Skin: "classic"}

type skinDef struct {
	id, label string
	supporter bool
}

// skins is the right-click menu order; supporter entries need an unlocked pack.
var skins = []skinDef{
	{"classic", "Classic Ghost (Free)", false},
	{"matrix", "Matrix Hacker", true},
	{"cyberpunk", "Cyberpunk Neon", true},
	{"gold", "24K Gold", true},
	{"ninja", "Shadow Ninja", true},
}

func currentSkin() skinDef {
	for _, s := range skins {
		if s.id == license.Skin {
			return s
		}
	}
	return skins[0] // unknown skin in state.json: fall back to classic
}

func packUnlocked() bool { return license.Unlocked }

// getMachineCode returns the 4-hex machine fingerprint (e.g. 8F3A): the first
// four uppercase hex chars of SHA256 over the Windows MachineGuid (hostname
// fallback). Supporter keys are locked to it, so a key pasted on X.com only
// ever unlocks the one PC it was generated for.
func getMachineCode() string {
	return hexUpper4(sha256.Sum256([]byte(machineGUID())))
}

// validateKey checks GHOST-<MC>-<SIG> (any case): MC must equal this PC's
// machine code and SIG must be a valid Ed25519 signature (128 hex chars)
// over "GHOST_V2:"+MC from the embedded issuer public key. Keys are issued
// only by api/verify-tx after a verified $7 Solana payment — a truncated
// signature could never be verified offline, so the full 64-byte signature
// rides inside the key and makes forgery impossible without the private key.
func validateKey(key string) bool {
	k := asciiUpper(asciiTrim(key))
	if len(k) != keyLen || !asciiHasPrefix(k, "GHOST") || k[5] != '-' || k[10] != '-' {
		return false
	}
	mc := k[6:10]
	if mc != getMachineCode() { // another PC's key: worthless here
		return false
	}
	sig := hexBytes(k[11:])
	return sig != nil && ed25519.Verify(edPub, []byte(signPrefix+mc), sig)
}

// hexVal maps one ASCII hex char to its nibble (255: not hex).
func hexVal(c byte) byte {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	}
	return 255
}

// hexBytes decodes an even-length hex string into bytes (nil: bad input).
func hexBytes(s string) []byte {
	if len(s)%2 != 0 {
		return nil
	}
	b := make([]byte, len(s)/2)
	for i := 0; i < len(s); i++ {
		v := hexVal(s[i])
		if v == 255 {
			return nil
		}
		if i%2 == 0 {
			b[i/2] = v << 4
		} else {
			b[i/2] |= v
		}
	}
	return b
}

// hexUpper4 renders the first two digest bytes as 4 uppercase hex chars.
func hexUpper4(sum [32]byte) string {
	return string([]byte{
		hexDigits[sum[0]>>4], hexDigits[sum[0]&15],
		hexDigits[sum[1]>>4], hexDigits[sum[1]&15],
	})
}

func asciiUpper(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - 32
		}
	}
	return string(b)
}

func asciiTrim(s string) string {
	for len(s) > 0 {
		if c := s[0]; c != ' ' && c != '\t' && c != '\r' && c != '\n' {
			break
		}
		s = s[1:]
	}
	for len(s) > 0 {
		if c := s[len(s)-1]; c != ' ' && c != '\t' && c != '\r' && c != '\n' {
			break
		}
		s = s[:len(s)-1]
	}
	return s
}

func asciiHasPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

// statePathOverride redirects state.json in tests (t.TempDir); empty in prod.
var statePathOverride string

// statePath resolves %APPDATA%\GhostOperator\state.json (os.UserConfigDir is
// %AppData% on Windows).
func statePath() (string, error) {
	if statePathOverride != "" {
		return statePathOverride, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	sep := string(os.PathSeparator)
	return dir + sep + "GhostOperator" + sep + "state.json", nil
}

// loadLicense restores the persisted unlock state and selected skin. The
// state file is written by saveLicense below:
// {"unlocked":true,"skin":"…","pc":"8F3A"}.
func loadLicense() {
	p, err := statePath()
	if err != nil {
		return
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return // first run: defaults
	}
	if bytes.Contains(data, []byte(`"unlocked":true`)) {
		license.Unlocked = true
	}
	if i := bytes.Index(data, []byte(`"skin":"`)); i >= 0 {
		rest := data[i+8:]
		if j := bytes.IndexByte(rest, '"'); j > 0 {
			license.Skin = string(rest[:j])
		}
	}
	if i := bytes.Index(data, []byte(`"pc":"`)); i >= 0 {
		rest := data[i+6:]
		if j := bytes.IndexByte(rest, '"'); j > 0 {
			license.PC = string(rest[:j])
		}
	}
	if license.Unlocked && license.PC != getMachineCode() {
		// Machine binding: a state.json copied from another PC (or a legacy
		// pre-lock file without a pc field) must not unlock this machine.
		license.Unlocked = false
	}
}

// saveLicense persists the state with owner-only permissions (0600).
func saveLicense() error {
	p, err := statePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dirName(p), 0o755); err != nil {
		return err
	}
	data := []byte(`{"unlocked":` + strconv.FormatBool(license.Unlocked) +
		`,"skin":"` + license.Skin + `","pc":"` + license.PC + `"}` + "\n")
	return os.WriteFile(p, data, 0o600)
}

// dirName returns everything before the last path separator (filepath.Dir
// without linking path/filepath).
func dirName(p string) string {
	for i := len(p) - 1; i > 0; i-- {
		if os.IsPathSeparator(p[i]) {
			return p[:i]
		}
	}
	return p
}

// unlockPack flips the pack on, binds it to this PC and persists it.
func unlockPack() error {
	license.Unlocked = true
	license.PC = getMachineCode() // the pack does not travel with the file
	return saveLicense()
}

// cliUnlock implements `GhostOperator.exe --unlock GHOST-XXXX-YYYY`: the same
// offline validation as the clipboard path, persisted straight to state.json —
// one-second Supporter activation from PowerShell or Win+R.
func cliUnlock(key string) {
	if !validateKey(key) {
		cliNotify(false, "Invalid key: "+asciiUpper(asciiTrim(key))+
			"\n\nKeys look like GHOST-<PC>-<SIGNATURE> — get yours at ghostoperator.vercel.app/#supporter after your $7 Solana payment, then run:\n\n  GhostOperator.exe --unlock GHOST-<PC>-<SIGNATURE>")
		return
	}
	if err := unlockPack(); err != nil {
		cliNotify(false, "Unlock failed: "+err.Error())
		return
	}
	cliNotify(true, "👻 Supporter Pack Unlocked!\n\nAll Skins & the Heart Trick are enabled — right-click the ghost (or press Ctrl+Alt+G / use the tray icon) and enjoy.")
}

// setSkin persists the selected skin id.
func setSkin(id string) error {
	license.Skin = id
	return saveLicense()
}

// ── Skins ─────────────────────────────────────────────────────────────────

// tintSkin remaps the sprite's straight-alpha pixels toward the selected
// skin palette and stamps the pixel-art overlays (shades, headband). Runs on
// a fully opaque body with antialiased edges, so a luminance ramp reads well.
func tintSkin(img *image.NRGBA) {
	var lo, mid, hi [3]uint8
	switch license.Skin {
	case "matrix":
		lo, mid, hi = [3]uint8{0x00, 0x1a, 0x05}, [3]uint8{0x00, 0xff, 0x41}, [3]uint8{0x7d, 0xff, 0x9e}
	case "cyberpunk":
		lo, mid, hi = [3]uint8{0x8a, 0x0f, 0x6d}, [3]uint8{0xff, 0x2e, 0xc4}, [3]uint8{0x35, 0xf0, 0xff}
	case "gold":
		lo, mid, hi = [3]uint8{0x5c, 0x3a, 0x00}, [3]uint8{0xff, 0xd7, 0x00}, [3]uint8{0xff, 0xf1, 0xa8}
	case "ninja":
		lo, mid, hi = [3]uint8{0x0a, 0x0a, 0x0f}, [3]uint8{0x26, 0x26, 0x33}, [3]uint8{0x55, 0x55, 0x66}
	default:
		return // classic: untouched
	}
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			i := img.PixOffset(x, y)
			if img.Pix[i+3] == 0 {
				continue
			}
			r, g, bl := img.Pix[i], img.Pix[i+1], img.Pix[i+2]
			lum := (uint32(r)*299 + uint32(g)*587 + uint32(bl)*114) / 1000
			var c [3]uint32
			if lum < 128 {
				c = mix(lo, mid, uint32(lum)*2)
			} else {
				c = mix(mid, hi, (uint32(lum)-128)*2)
			}
			img.Pix[i], img.Pix[i+1], img.Pix[i+2] = byte(c[0]), byte(c[1]), byte(c[2])
		}
	}
	if license.Skin == "matrix" { // pixel shades over the eye line
		shades := [3]uint8{0x10, 0x10, 0x18}
		stamp(img, shades, 20, 20, 42, 34) // left lens (open eye)
		stamp(img, shades, 46, 20, 66, 34) // right lens (wink)
		stamp(img, shades, 40, 24, 48, 28) // bridge
		stamp(img, shades, 12, 22, 22, 26) // left arm
		stamp(img, shades, 64, 22, 74, 26) // right arm
	}
	if license.Skin == "ninja" { // crimson headband + knot tails
		stamp(img, [3]uint8{0xc8, 0x1e, 0x2e}, 14, 14, 74, 24)
		stamp(img, [3]uint8{0xa0, 0x14, 0x22}, 66, 24, 72, 38)
	}
}

// mix lerps two RGB triples (t: 0..255).
func mix(a, b [3]uint8, t uint32) [3]uint32 {
	return [3]uint32{
		(uint32(a[0])*(255-t) + uint32(b[0])*t) / 255,
		(uint32(a[1])*(255-t) + uint32(b[1])*t) / 255,
		(uint32(a[2])*(255-t) + uint32(b[2])*t) / 255,
	}
}

// stamp fills opaque sprite pixels in the rect with the given RGB.
func stamp(img *image.NRGBA, c [3]uint8, x0, y0, x1, y1 int) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			i := img.PixOffset(x, y)
			if img.Pix[i+3] == 0 {
				continue
			}
			img.Pix[i], img.Pix[i+1], img.Pix[i+2] = c[0], c[1], c[2]
		}
	}
}
