// Command names looks for names that whoever runs it keeps private, in what is
// about to become public. tools/agents/check runs it.
//
//	names [-base REF] DIR
//	names -text < body.md
//
// The list of names never stands in a public repository. It is the text of
// $NEOZP_PRIVATE_NAMES, which a repository's CI fills from a secret of that
// name, or else the file neozp/private-names in the user's configuration
// folder. Each line is a word and a regular expression (Go's):
//
//	find (?i)\bacme\b
//	skip (?i)acme\.example
//
// What a skip matches is taken out of a line before the finds look at it. Empty
// lines and lines that start with # are left out. Without a list it says that
// it didn't look, and passes: someone who has no private app has nothing to
// look for.
//
// In DIR it reads the files, but for the ignored ones, and their paths, the
// branch's name, and with -base the commits that REF doesn't have: their
// messages, and what each adds, because a push makes that public even where a
// later commit takes it out again. In a GitHub workflow for a pull request it
// also reads the request's title, text and branch. It exits 1 when it finds a name and 2 when it can't look. It says
// where a name is and never repeats it, a path aside, because a workflow's log
// is public.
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
	"strings"
	"unicode/utf16"
)

const variable = "NEOZP_PRIVATE_NAMES"

// longest is the longest line that is read as text. A longer one is data, such
// as an encoded file, where a short name turns up by chance.
const longest = 4000

// checksum is a hash as go.sum and package-lock.json write it, where one does too.
var checksum = regexp.MustCompile(`\b(h1:|sha[0-9]+-)[A-Za-z0-9+/]+=*`)

type list struct{ find, skip []*regexp.Regexp }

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
		case "find":
			l.find = append(l.find, re)
		case "skip":
			l.skip = append(l.skip, re)
		default:
			return list{}, fmt.Errorf("line %d of the list starts with neither find nor skip", i+1)
		}
	}
	if len(l.skip) > 0 && len(l.find) == 0 {
		return list{}, errors.New("the list has nothing to find")
	}
	return l, nil
}

func (l list) in(line string) bool {
	if len(line) > longest {
		return false
	}
	line = checksum.ReplaceAllString(line, "")
	for _, re := range l.skip {
		line = re.ReplaceAllString(line, "")
	}
	for _, re := range l.find {
		if re.MatchString(line) {
			return true
		}
	}
	return false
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
			out = append(out, fmt.Sprintf("the path %q", name))
		}
		path := filepath.Join(dir, filepath.FromSlash(name))
		info, err := os.Lstat(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue // deleted, and not committed yet
		}
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		text := decoded(data)
		if strings.Contains(text, "\x00") {
			continue // not text
		}
		for _, n := range l.scan(text) {
			out = append(out, fmt.Sprintf("%s:%d", name, n))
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
		added, err := l.added(dir, hash)
		if err != nil {
			return nil, err
		}
		out = append(out, added...)
	}
	return out, nil
}

// added gives each file in which a commit adds a name, or whose path it adds with
// one. Of a merge it takes what no parent has.
func (l list) added(dir, hash string) ([]string, error) {
	paths, err := git(dir, "diff-tree", "-r", "-c", "--root", "--no-commit-id", "--no-renames", "--name-only", "--diff-filter=d", "-z", hash)
	if err != nil {
		return nil, err
	}
	var out []string
	for name := range strings.SplitSeq(strings.TrimSuffix(paths, "\x00"), "\x00") {
		if name == "" {
			continue
		}
		if l.in(name) {
			out = append(out, fmt.Sprintf("the path %q of commit %s", name, hash[:12]))
		}
		diff, err := git(dir, "show", "--format=", "--cc", "-U0", "--no-color", "--no-renames", "--no-ext-diff", "--no-textconv", hash, "--", ":(top,literal)"+name)
		if err != nil {
			return nil, err
		}
		if l.adds(diff) {
			out = append(out, fmt.Sprintf("what commit %s adds in %q", hash[:12], name))
		}
	}
	return out, nil
}

// adds is whether a line that the diff of one file adds holds a name. A hunk
// begins with an @ more than the commit has parents, and each of its lines with
// a sign for each of them.
func (l list) adds(diff string) bool {
	parents := 0 // in no hunk yet
	for line := range strings.SplitSeq(diff, "\n") {
		if signs := len(line) - len(strings.TrimLeft(line, "@")); signs > 1 {
			parents = signs - 1
			continue
		}
		if parents == 0 || len(line) < parents || strings.Trim(line[:parents], "+") != "" {
			continue
		}
		if l.in(strings.TrimSuffix(line[parents:], "\r")) {
			return true
		}
	}
	return false
}

// decoded is what a file says: UTF-16 where it begins with that mark.
func decoded(b []byte) string {
	for mark, order := range map[string]binary.ByteOrder{"\xff\xfe": binary.LittleEndian, "\xfe\xff": binary.BigEndian} {
		if rest, ok := bytes.CutPrefix(b, []byte(mark)); ok {
			units := make([]uint16, len(rest)/2)
			for i := range units {
				units[i] = order.Uint16(rest[2*i:])
			}
			return string(utf16.Decode(units))
		}
	}
	return string(b)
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
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", nil // no such folder, so no list
	}
	data, err := os.ReadFile(filepath.Join(dir, "neozp", "private-names"))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	return string(data), err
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
	if len(l.find) == 0 {
		fmt.Fprintf(stdout, "::notice::no list of private names here ($%s), so nobody looked for one\n", variable)
		return 0
	}
	var places []string
	if *text {
		data, err := io.ReadAll(stdin)
		if err != nil {
			return broken(err)
		}
		for _, n := range l.scan(string(data)) {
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
