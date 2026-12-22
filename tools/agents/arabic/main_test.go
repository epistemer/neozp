package main

import (
	"encoding/binary"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"unicode"
	"unicode/utf16"
)

// letter is the first letter of the Arabic block, and mathematical one of a
// block past U+FFFF: a test can't write either.
var letter, mathematical = func() (rune, rune) {
	r := rune(unicode.Arabic.R16[0].Lo)
	for !unicode.IsLetter(r) {
		r++
	}
	return r, rune(blocks.R32[2].Lo)
}()

// Every way to write a letter is found, and what only looks like one isn't.
func TestForms(t *testing.T) {
	high, low := utf16.EncodeRune(mathematical)
	forms := map[string]string{
		"itself":              string(letter),
		"past U+FFFF":         string(mathematical),
		"a digit":             string(rune(letter + 0x40)),
		`\u`:                  fmt.Sprintf(`\u%04x`, letter),
		`\u and a hex letter`: fmt.Sprintf(`\u%04Xa`, letter),
		`\u{}`:                fmt.Sprintf(`\u{%x}`, letter),
		`\x{}`:                fmt.Sprintf(`\x{%04X}`, letter),
		`\U`:                  fmt.Sprintf(`\U%08X`, letter),
		`\U past U+FFFF`:      fmt.Sprintf(`\U%08X`, mathematical),
		"two halves":          fmt.Sprintf(`\u%04X\u%04X`, high, low),
		"SQL":                 fmt.Sprintf(`U&'\%04X'`, letter),
		"SQL, six digits":     fmt.Sprintf(`U&'\+%06X'`, letter),
		"SQL, then text":      fmt.Sprintf(`U&'\%04Xab'`, letter),
		"CSS":                 fmt.Sprintf(`"\%x "`, letter),
		"CSS, six digits":     fmt.Sprintf(`"\%06x"`, letter),
		"decimal":             fmt.Sprintf(`&#%d;`, letter),
		"decimal, padded":     fmt.Sprintf(`&#0%d;`, letter),
		"decimal, a form":     fmt.Sprintf(`&#%d;`, blocks.R16[3].Lo),
		"hex":                 fmt.Sprintf(`&#x%x;`, letter),
		"address":             url.QueryEscape(string(letter)),
	}
	var x, o strings.Builder
	for _, b := range []byte(string(letter)) {
		fmt.Fprintf(&x, `\x%02x`, b)
		fmt.Fprintf(&o, `\%03o`, b)
	}
	forms[`\x`], forms["octal"] = x.String(), o.String()
	for name, s := range forms {
		if len(arabicIn("a "+s+" b")) == 0 {
			t.Errorf("%s isn't found: %q", name, s)
		}
	}
	for _, s := range []string{
		"plain", `\u00e9`, "\u00e9", "50%", "&#39;", "&#1500;", `\x00\x01`, "0x0654", `\d{3}`, "commit 0628ab",
		`\u6280`, `\u0060`, `\ufeff`, "\ufeff", `\033[0m`, `\fbac`, "100%25",
	} {
		if found := arabicIn(s); len(found) > 0 {
			t.Errorf("%q is taken for Arabic: %q", s, found)
		}
	}
}

// The files of a repository are read whatever they are called and however they
// are encoded.
func TestSearch(t *testing.T) {
	dir := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", dir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	wide := func(order binary.AppendByteOrder, mark string) string {
		b := []byte(mark)
		for _, u := range utf16.Encode([]rune("a line\n" + string(letter))) {
			b = order.AppendUint16(b, u)
		}
		return string(b)
	}
	bad := map[string]string{
		"plain.md":                           "one\ntwo " + string(letter) + "\n",
		"-v":                                 string(letter),
		"latin1.txt":                         "caf\xe9\n" + string(letter) + "\n",
		"little.txt":                         wide(binary.LittleEndian, "\xff\xfe"),
		"big.txt":                            wide(binary.BigEndian, "\xfe\xff"),
		"my_node_modules/a.txt":              string(letter),
		"a folder/" + string(letter) + ".md": "nothing",
	}
	good := map[string]string{
		"README.md":                  "nothing\n",
		"picture.png":                "\x00" + string(letter),
		"web/node_modules/chai/a.js": string(letter),
	}
	for _, files := range []map[string]string{bad, good} {
		for path, content := range files {
			full := filepath.Join(dir, path)
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	found, err := search(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != len(bad) {
		t.Errorf("%d findings, want %d:\n%s", len(found), len(bad), strings.Join(found, "\n"))
	}
	if all := strings.Join(found, "\n"); !strings.Contains(all, "file=plain.md,line=2::") {
		t.Errorf("no file and line in:\n%s", all)
	}
	if _, err := search(filepath.Join(dir, "none")); err == nil {
		t.Error("a folder that isn't there passes")
	}
}
