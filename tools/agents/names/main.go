// Command names looks for names that whoever runs it keeps private, in what is
// about to become public. tools/agents/check runs it.
//
//	names [-base REF] DIR
//	names -text < body.md
//
// The list of names never stands in a public repository. It is the text of
// $NEOZP_PRIVATE_NAMES, which a repository's CI fills from a secret of that
// name, or else the file neozp/private-names in ~/.config or in the folder
// where the system keeps a user's settings. Each line is a word and a regular expression (Go's):
//
//	always (?i)acme
//	find (?i)\bac\b
//	skip (?i)ac\.example
//
// always is for a name that turns up nowhere by chance: every line is read for
// it, whole. find is for a short one, which data and other words hold too: what
// a skip matches is taken out of a line first, and a very long line is passed
// over. Empty lines and lines that start with # are left out. Without a list it says that
// it didn't look, and passes: someone who has no private app has nothing to
// look for.
//
// In DIR it reads the files, but for the ignored ones, and their paths, the
// branch's name, and with -base the commits that REF doesn't have: their
// messages, who made them, and what each adds, because a push makes that public
// even where a later commit takes it out again. In a GitHub workflow for a pull
// request it also reads the request's title, text and branch. It exits 1 when it
// finds a name and 2 when it can't look. It says where a name is and never
// repeats it, because a workflow's log is public.
package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf16"
)

const variable = "NEOZP_PRIVATE_NAMES"

// longest is the longest line that is read for a short name. A longer one is
// data, such as an encoded file, where a short name turns up by chance.
const longest = 4000

// checksum is a hash as go.sum and package-lock.json write it, where one does
// too. It is as long as such a hash is: what only begins like one is read.
var checksum = regexp.MustCompile(`\b(h1:[A-Za-z0-9+/]{43}=|sha1-[A-Za-z0-9+/]{27}=|sha256-[A-Za-z0-9+/]{43}=|sha384-[A-Za-z0-9+/]{64}|sha512-[A-Za-z0-9+/]{86}==)`)

type list struct{ always, find, skip []*regexp.Regexp }

// parse reads a list. Its errors give a line's number and not its text.
func parse(text string) (list, error) {
	var l list
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		word, expr, _ := strings.Cut(line, " ")
		expr = strings.TrimSpace(expr) // a form's paste leaves spaces, which match no name
		re, err := regexp.Compile(expr)
		if err != nil || expr == "" {
			return list{}, fmt.Errorf("line %d of the list isn't a word and a regular expression", i+1)
		}
		if re.MatchString("") {
			return list{}, fmt.Errorf("line %d of the list matches an empty text, so it would match everywhere", i+1)
		}
		switch word {
		case "always":
			l.always = append(l.always, re)
		case "find":
			l.find = append(l.find, re)
		case "skip":
			l.skip = append(l.skip, re)
		default:
			return list{}, fmt.Errorf("line %d of the list starts with none of always, find and skip", i+1)
		}
	}
	if len(l.skip) > 0 && len(l.always)+len(l.find) == 0 {
		return list{}, errors.New("the list has nothing to find")
	}
	return l, nil
}

func (l list) in(line string) bool {
	line = checksum.ReplaceAllString(line, " ")
	if matches(l.always, line) {
		return true
	}
	if len(line) > longest {
		return false
	}
	for _, re := range l.skip {
		line = re.ReplaceAllString(line, " ")
	}
	return matches(l.find, line)
}

func matches(all []*regexp.Regexp, line string) bool {
	return slices.ContainsFunc(all, func(re *regexp.Regexp) bool { return re.MatchString(line) })
}

// shown is a path as a log may say it: with *** for the name in it.
func (l list) shown(path string) string {
	for _, re := range slices.Concat(l.always, l.find) {
		path = re.ReplaceAllStringFunc(path, func(m string) string {
			hidden := "***"
			if strings.HasPrefix(m, "/") {
				hidden = "/" + hidden
			}
			if strings.HasSuffix(m, "/") {
				hidden += "/"
			}
			return hidden
		})
	}
	return path
}

// scan gives the number of each line of text that holds a name.
func (l list) scan(text string) []int {
	var out []int
	for i, line := range strings.Split(text, "\n") {
		if l.in(strings.TrimSuffix(line, "\r")) {
			out = append(out, i+1)
		}
	}
	return out
}

func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var errs bytes.Buffer
	cmd.Stderr = &errs
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(errs.String()))
	}
	return string(out), nil
}

// repository gives each place in the checkout at dir that holds a name.
func (l list) repository(dir, base string) ([]string, error) {
	files, err := git(dir, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	var out []string
	for name := range strings.SplitSeq(strings.TrimSuffix(files, "\x00"), "\x00") {
		if name == "" {
			return nil, errors.New("git knows no files there")
		}
		if l.in(name) {
			out = append(out, fmt.Sprintf("the path %q", l.shown(name)))
		}
		path := filepath.Join(dir, filepath.FromSlash(name))
		info, err := os.Lstat(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue // deleted, and not committed yet
		}
		if err != nil {
			return nil, err
		}
		var data []byte
		switch {
		case info.Mode().IsRegular():
			data, err = os.ReadFile(path)
		case info.Mode()&fs.ModeSymlink != 0: // git keeps where it leads
			var to string
			to, err = os.Readlink(path)
			data = []byte(to)
		}
		if err != nil {
			return nil, err
		}
		for _, n := range l.scan(decoded(data)) {
			out = append(out, fmt.Sprintf("%s:%d", l.shown(name), n))
		}
	}
	branch, err := git(dir, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return nil, err
	}
	if l.in(strings.TrimSpace(branch)) {
		out = append(out, "the branch's name")
	}
	if base == "" {
		return out, nil
	}
	hashes, err := git(dir, "rev-list", base+"..HEAD")
	if err != nil {
		return nil, err
	}
	for _, hash := range strings.Fields(hashes) {
		message, err := git(dir, "show", "-s", "--format=%B", hash)
		if err != nil {
			return nil, err
		}
		if len(l.scan(message)) > 0 {
			out = append(out, "the message of commit "+hash[:12])
		}
		who, err := git(dir, "show", "-s", "--format=%an %ae%n%cn %ce", hash)
		if err != nil {
			return nil, err
		}
		if len(l.scan(who)) > 0 {
			out = append(out, "who made commit "+hash[:12])
		}
		added, err := l.added(dir, hash)
		if err != nil {
			return nil, err
		}
		out = append(out, added...)
	}
	return out, nil
}

// added gives each file in which a commit adds a name, or that it adds under a
// path with one. Of a merge it takes what no parent has. It reads the files
// themselves: a diff leaves out those that git takes for data, by what they hold
// or by an attribute.
func (l list) added(dir, hash string) ([]string, error) {
	raw, err := git(dir, "diff-tree", "-r", "-c", "--root", "--no-commit-id", "--no-renames", "--raw", "--no-abbrev", "-z", hash)
	if err != nil {
		return nil, err
	}
	var out []string
	// For each file a line and its path. The line has a colon, a mode and an
	// object for each parent, then the commit's own.
	for f := range slices.Chunk(strings.Split(strings.TrimSuffix(raw, "\x00"), "\x00"), 2) {
		if len(f) != 2 {
			continue // the commit changes nothing
		}
		name, line := f[1], strings.TrimLeft(f[0], ":")
		parents, fields := len(f[0])-len(line), strings.Fields(line)
		if len(fields) != 2*parents+3 {
			return nil, fmt.Errorf("git diff-tree: %q", f[0])
		}
		modes, objects := fields[:parents+1], fields[parents+1:]
		if modes[parents] == "000000" {
			continue // deleted
		}
		before := map[string]bool{}
		isNew := true
		for i := range parents {
			if modes[i] == "000000" || modes[i] == "160000" {
				isNew = isNew && modes[i] == "000000"
				continue
			}
			isNew = false
			text, err := git(dir, "cat-file", "blob", objects[i])
			if err != nil {
				return nil, err
			}
			for line := range strings.SplitSeq(decoded([]byte(text)), "\n") {
				before[strings.TrimSuffix(line, "\r")] = true
			}
		}
		if isNew && l.in(name) {
			out = append(out, fmt.Sprintf("the path %q of commit %s", l.shown(name), hash[:12]))
		}
		if modes[parents] == "160000" {
			continue // another repository's commit, whose files aren't here
		}
		text, err := git(dir, "cat-file", "blob", objects[parents])
		if err != nil {
			return nil, err
		}
		for line := range strings.SplitSeq(decoded([]byte(text)), "\n") {
			if line = strings.TrimSuffix(line, "\r"); !before[line] && l.in(line) {
				out = append(out, fmt.Sprintf("what commit %s adds in %q", hash[:12], l.shown(name)))
				break
			}
		}
	}
	return out, nil
}

// decoded is what a file says: UTF-32 or UTF-16 where it begins with such a
// mark. It is empty for a file with a zero byte, which is no text.
func decoded(b []byte) string {
	var text string
	switch {
	// UTF-32 first: one of its marks begins with one of UTF-16's.
	case bytes.HasPrefix(b, []byte("\xff\xfe\x00\x00")):
		text = wide(b, binary.LittleEndian)
	case bytes.HasPrefix(b, []byte("\x00\x00\xfe\xff")):
		text = wide(b, binary.BigEndian)
	case bytes.HasPrefix(b, []byte("\xff\xfe")):
		text = pairs(b, binary.LittleEndian)
	case bytes.HasPrefix(b, []byte("\xfe\xff")):
		text = pairs(b, binary.BigEndian)
	default:
		text = string(b)
	}
	if strings.Contains(text, "\x00") {
		return ""
	}
	return text
}

func wide(b []byte, order binary.ByteOrder) string {
	runes := make([]rune, len(b)/4)
	for i := range runes {
		runes[i] = rune(order.Uint32(b[4*i:]))
	}
	return string(runes[1:]) // without the mark
}

func pairs(b []byte, order binary.ByteOrder) string {
	units := make([]uint16, len(b)/2)
	for i := range units {
		units[i] = order.Uint16(b[2*i:])
	}
	return string(utf16.Decode(units[1:]))
}

// request gives each part of the pull request in a GitHub event that holds a
// name. Another event has no such parts.
func (l list) request(event string) ([]string, error) {
	data, err := os.ReadFile(event)
	if err != nil {
		return nil, err
	}
	var e struct {
		Request struct {
			Title string
			Body  string
			Head  struct{ Ref string }
		} `json:"pull_request"`
	}
	if err := json.Unmarshal(data, &e); err != nil {
		return nil, fmt.Errorf("the workflow's event: %w", err)
	}
	var out []string
	if l.in(e.Request.Title) {
		out = append(out, "the pull request's title")
	}
	for _, n := range l.scan(e.Request.Body) {
		out = append(out, fmt.Sprintf("line %d of the pull request's text", n))
	}
	if l.in(e.Request.Head.Ref) {
		out = append(out, "the pull request's branch")
	}
	return out, nil
}

// private gives the list's text, empty when there is none.
func private() (string, error) {
	if text, ok := os.LookupEnv(variable); ok {
		return text, nil
	}
	var dirs []string
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(home, ".config"))
	}
	if dir, err := os.UserConfigDir(); err == nil {
		dirs = append(dirs, dir)
	}
	for _, dir := range dirs {
		data, err := os.ReadFile(filepath.Join(dir, "neozp", "private-names"))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		return string(data), err
	}
	return "", nil
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("names", flag.ContinueOnError)
	flags.SetOutput(stderr)
	base := flags.String("base", "", "also read the commits that this one doesn't have")
	text := flags.Bool("text", false, "read a text from standard input instead of a checkout")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if (*text && (flags.NArg() != 0 || *base != "")) || (!*text && flags.NArg() != 1) {
		fmt.Fprintln(stderr, "usage: names [-base REF] DIR, or names -text < FILE")
		return 2
	}
	broken := func(err error) int {
		fmt.Fprintf(stdout, "::error::the check for private names can't run: %v\n", err)
		return 2
	}
	written, err := private()
	if err != nil {
		return broken(err)
	}
	l, err := parse(written)
	if err != nil {
		return broken(err)
	}
	if len(l.always)+len(l.find) == 0 {
		fmt.Fprintf(stdout, "::notice::no list of private names here ($%s), so nobody looked for one\n", variable)
		return 0
	}
	var places []string
	if *text {
		data, err := io.ReadAll(stdin)
		if err != nil {
			return broken(err)
		}
		for _, n := range l.scan(decoded(data)) {
			places = append(places, fmt.Sprintf("line %d of the text", n))
		}
	} else {
		if places, err = l.repository(flags.Arg(0), *base); err != nil {
			return broken(err)
		}
		if event := os.Getenv("GITHUB_EVENT_PATH"); event != "" {
			more, err := l.request(event)
			if err != nil {
				return broken(err)
			}
			places = append(places, more...)
		}
	}
	for _, p := range places {
		fmt.Fprintf(stdout, "::error::%s holds a private app's name (rule 8); write it as a toy shop's, or say \"an app\"\n", p)
	}
	if len(places) > 0 {
		return 1
	}
	return 0
}

func main() { os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }
