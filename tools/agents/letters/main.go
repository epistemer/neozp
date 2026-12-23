// Command letters reports every letter outside ASCII written by hand in a git
// repository, in any file and in the files' names. tools/agents/check runs it.
// It exits 1 when it finds one and 2 when it can't look.
//
//	letters DIR
//
// A letter is what Unicode calls one, and so is a mark that combines with one.
// Arabic digits and marks count too. Symbols pass: a dash, §, • or →, and the
// two that Unicode has among its letters, µ of the units and ℹ of the emoji.
//
// A letter may be written as an escape, such as \u00e9 in Go or &#233; in a
// page, for a test that needs one. An Arabic one may not: a test makes it.
//
// It reads the files git has, and those it would add. A picture, a font or
// another file that isn't text is skipped, and so is node_modules: npm
// installed what is in it. A fork says in .gitattributes which files it takes
// from upstream and doesn't change, as GitHub reads it (linguist-vendored); in
// those, only Arabic is reported.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// What to do about a letter, and about an Arabic one, its escape too.
const (
	adviceLetter = "a letter outside ASCII written by hand; a test writes an escape such as \\u00e9, a page &#233;, and people enter other languages in the running app"
	adviceArabic = "Arabic written by hand; a test makes the text it needs, and people enter the rest in the running app"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: letters DIR")
		os.Exit(2)
	}
	found, err := search(os.Args[1])
	if err != nil {
		fmt.Printf("::error::the check for letters outside ASCII can't run: %v\n", err)
		os.Exit(2)
	}
	for _, f := range found {
		fmt.Println(f)
	}
	if len(found) > 0 {
		os.Exit(1)
	}
}

// search reads the repository at dir.
func search(dir string) ([]string, error) {
	list := exec.Command("git", "-C", dir, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	out, err := list.Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files: %w", err)
	}
	upstream, err := vendored(dir, out)
	if err != nil {
		return nil, err
	}
	var found []string
	for path := range strings.SplitSeq(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		if path == "" || strings.Contains("/"+path, "/node_modules/") {
			continue
		}
		for _, f := range findings("", path, upstream[path]) {
			found = append(found, fmt.Sprintf("::error::the name of %s: %s", strconv.QuoteToASCII(path), f))
		}
		full := filepath.Join(dir, filepath.FromSlash(path))
		switch info, err := os.Lstat(full); {
		case os.IsNotExist(err): // deleted, and not staged yet
			continue
		case err != nil:
			return nil, err
		case !info.Mode().IsRegular(): // a submodule, a link, a socket
			continue
		}
		b, err := os.ReadFile(full)
		if err != nil {
			return nil, err
		}
		n := 0
		for line := range strings.Lines(text(b)) {
			n++
			for _, f := range findings(path, line, upstream[path]) {
				found = append(found, fmt.Sprintf("::error file=%s,line=%d::%s", path, n, f))
			}
		}
	}
	return found, nil
}

// vendored picks, of a list of paths that each end in a zero byte, those that
// .gitattributes marks linguist-vendored.
func vendored(dir string, paths []byte) (map[string]bool, error) {
	attr := exec.Command("git", "-C", dir, "check-attr", "-z", "--stdin", "linguist-vendored")
	attr.Stdin = bytes.NewReader(paths)
	out, err := attr.Output()
	if err != nil {
		return nil, fmt.Errorf("git check-attr: %w", err)
	}
	marked := map[string]bool{}
	// A path, the attribute's name and its value, for each.
	for f := range slices.Chunk(strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00"), 3) {
		if len(f) == 3 && (f[2] == "set" || f[2] == "true") {
			marked[f[0]] = true
		}
	}
	return marked, nil
}

// text is what a file says: UTF-32 or UTF-16 when it begins with that
// byte-order mark, and UTF-8 otherwise, whose wrong bytes spoil only
// themselves. A file with a zero byte is not text.
func text(b []byte) string {
	// UTF-32 first: one of its marks begins with one of UTF-16's.
	for mark, order := range map[string]binary.ByteOrder{"\xff\xfe\x00\x00": binary.LittleEndian, "\x00\x00\xfe\xff": binary.BigEndian} {
		if rest, ok := bytes.CutPrefix(b, []byte(mark)); ok {
			runes := make([]rune, len(rest)/4)
			for i := range runes {
				runes[i] = rune(order.Uint32(rest[4*i:]))
			}
			return string(runes)
		}
	}
	for mark, order := range map[string]binary.ByteOrder{"\xff\xfe": binary.LittleEndian, "\xfe\xff": binary.BigEndian} {
		if rest, ok := bytes.CutPrefix(b, []byte(mark)); ok {
			units := make([]uint16, len(rest)/2)
			for i := range units {
				units[i] = order.Uint16(rest[2*i:])
			}
			return string(utf16.Decode(units))
		}
	}
	if bytes.IndexByte(b[:min(len(b), 8000)], 0) >= 0 {
		return ""
	}
	return string(b)
}

// findings says what is wrong with a text, a line of the file at path: at most
// one finding for its Arabic and one for its other letters, which a file of
// upstream's may have.
func findings(path, s string, upstream bool) []string {
	var out []string
	if in := arabicIn(path, s); len(in) > 0 {
		out = append(out, adviceArabic+": "+strings.Join(in, " "))
	}
	if in := lettersIn(s); len(in) > 0 && !upstream {
		out = append(out, adviceLetter+": "+strings.Join(in, " "))
	}
	return out
}

// lettersIn lists the letters of a text that are neither ASCII nor Arabic,
// each by its number.
func lettersIn(s string) []string {
	var out []string
	for _, r := range s {
		if r > unicode.MaxASCII && unicode.In(r, unicode.L, unicode.M) && !unicode.Is(symbols, r) && !isArabic(r) {
			out = append(out, fmt.Sprintf("%U", r))
		}
	}
	return out
}

// symbols are what Unicode has among its letters and marks, and nobody reads
// as one: the sign of a unit, and the parts of an emoji.
var symbols = &unicode.RangeTable{
	R16: []unicode.Range16{
		{Lo: 0xb5, Hi: 0xb5, Stride: 1},     // µ, micro
		{Lo: 0x20e3, Hi: 0x20e3, Stride: 1}, // the frame of a key
		{Lo: 0x2139, Hi: 0x2139, Stride: 1}, // ℹ, information
		{Lo: 0xfe00, Hi: 0xfe0f, Stride: 1}, // which form of the symbol before it
	},
	LatinOffset: 1,
}

// arabicIn lists the Arabic characters of a text, a line of the file at path,
// each by its number, and the escapes that stand for one.
func arabicIn(path, s string) []string {
	var out []string
	for _, r := range s {
		if isArabic(r) {
			out = append(out, fmt.Sprintf("%U", r))
		}
	}
	for _, e := range escaped.FindAllString(s, -1) {
		if strings.ContainsFunc(unescape(e), isArabic) {
			out = append(out, e)
		}
	}
	sql := sqlEscapes.MatchString(s)
	if !sql && !styles.MatchString(path) && !strings.Contains(s, "content:") {
		return out
	}
	for _, e := range bare.FindAllString(s, -1) {
		digits := e[1:]
		if sql { // four digits each time; what follows them is text
			digits = digits[:min(len(digits), 4)]
		}
		if isArabic(number(digits, 16)) {
			out = append(out, e)
		}
	}
	return out
}

// bare is a character by its number alone, as a style sheet writes it, in up
// to six digits, and SQL's U& texts in four. Elsewhere the same text is a byte in
// octal, or a form feed and a word, so only these places are read for it.
var (
	bare       = regexp.MustCompile(`\\[0-9a-fA-F]{3,6}`)
	styles     = regexp.MustCompile(`\.(css|scss|sass|less|html?|svg|templ)$`)
	sqlEscapes = regexp.MustCompile(`(?i)\bu&['"]`)
)

// isArabic reports whether r belongs to the Arabic script, or to a block that
// Unicode sets aside for it: the script leaves out the marks and digits it
// shares with others.
func isArabic(r rune) bool { return unicode.In(r, unicode.Arabic, blocks) }

// blocks leave out U+FEFF, the byte-order mark, which stands at the end of
// Presentation Forms-B.
var blocks = &unicode.RangeTable{
	R16: []unicode.Range16{
		{Lo: 0x600, Hi: 0x6ff, Stride: 1},   // Arabic
		{Lo: 0x750, Hi: 0x77f, Stride: 1},   // Supplement
		{Lo: 0x870, Hi: 0x8ff, Stride: 1},   // Extended-B and -A
		{Lo: 0xfb50, Hi: 0xfdff, Stride: 1}, // Presentation Forms-A
		{Lo: 0xfe70, Hi: 0xfefe, Stride: 1}, // Presentation Forms-B
	},
	R32: []unicode.Range32{
		{Lo: 0x10e60, Hi: 0x10e7f, Stride: 1}, // Rumi numerals
		{Lo: 0x10ec0, Hi: 0x10eff, Stride: 1}, // Extended-C
		{Lo: 0x1ee00, Hi: 0x1eeff, Stride: 1}, // Mathematical
	},
}

// escaped finds what may stand for a character: runs of \u, \U, \x and octal
// bytes as Go, JSON and SQL write them; a character by its number as HTML
// does; and a run of %XX, as addresses do.
var escaped = regexp.MustCompile(strings.Join([]string{
	`(?:\\u[0-9a-fA-F]{4}|\\[ux]\{0*[0-9a-fA-F]{1,8}\}|\\U[0-9a-fA-F]{8}|\\\+[0-9a-fA-F]{6})+`,
	`(?:\\x[0-9a-fA-F]{2})+`,
	`(?:\\[0-3][0-7]{2})+`,
	`&#(?:[xX]0*[0-9a-fA-F]{1,8}|0*[0-9]{1,9});`,
	`(?:%[0-9a-fA-F]{2})+`,
}, "|"))

var hexNumber = regexp.MustCompile(`[0-9a-fA-F]+`)

func unescape(e string) string {
	switch low := strings.ToLower(e); {
	case strings.HasPrefix(low, "&#x"):
		return string(number(strings.Trim(low, "&#x;"), 16))
	case strings.HasPrefix(low, "&"):
		return string(number(strings.Trim(low, "&#;"), 10))
	case strings.HasPrefix(low, "%"):
		s, _ := url.PathUnescape(e)
		return s
	case strings.HasPrefix(low, `\u`), strings.HasPrefix(low, `\x{`), strings.HasPrefix(low, `\+`):
		var units []rune
		for _, h := range hexNumber.FindAllString(low, -1) {
			units = append(units, number(h, 16))
		}
		// JSON writes a character past U+FFFF as two halves.
		out := slices.Clone(units)
		for i := 1; i < len(units); i++ {
			if r := utf16.DecodeRune(units[i-1], units[i]); r != utf8.RuneError {
				out = append(out, r)
			}
		}
		return string(out)
	case strings.HasPrefix(low, `\x`):
		return octets(low[2:], `\x`, 16)
	}
	return octets(e[1:], `\`, 8)
}

func number(digits string, base int) rune {
	n, err := strconv.ParseUint(digits, base, 32)
	if err != nil || n > unicode.MaxRune {
		return utf8.RuneError
	}
	return rune(n)
}

func octets(s, sep string, base int) string {
	var out []byte
	for o := range strings.SplitSeq(s, sep) {
		n, _ := strconv.ParseUint(o, base, 8)
		out = append(out, byte(n))
	}
	return string(out)
}
