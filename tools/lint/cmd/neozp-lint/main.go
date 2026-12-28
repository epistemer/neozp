// Command neozp-lint runs neozp's checks (enumlit, sqlwords, declkeys,
// mapkeys, idparams, strfields, plainconsts, i18ntext, faults, budget) over a
// module, against a baseline.
//
//	neozp-lint [-C dir] [-tests] [-baseline file] [-write] [-only list] [packages]
//
// Without -baseline every finding fails. With it, the findings the file
// lists are allowed, a new one fails the run, and so does a listed one that
// is gone, so the file only ever shrinks: run with -write to rewrite it
// after removing findings, and review its diff like code. A baseline line
// is file, check and message, separated by tabs, with how many times that
// message appears in that file; it holds no line numbers, so moving code
// does not touch it. The lines of a file that is there and that the run
// doesn't read, since its build leaves it out, are neither used nor gone, and
// -write keeps them: one file serves the builds with a tag and those without.
//
// Tests are left out. With -tests the run reads them and nothing else, by the
// checks where text in a test is as wrong as in the code (enumlit, sqlwords,
// declkeys, idparams, strfields), so it takes a baseline of its own.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/epistemer/neozp/tools/lint/budget"
	"github.com/epistemer/neozp/tools/lint/declkeys"
	"github.com/epistemer/neozp/tools/lint/enumlit"
	"github.com/epistemer/neozp/tools/lint/faults"
	"github.com/epistemer/neozp/tools/lint/i18ntext"
	"github.com/epistemer/neozp/tools/lint/idparams"
	"github.com/epistemer/neozp/tools/lint/internal/enums"
	"github.com/epistemer/neozp/tools/lint/mapkeys"
	"github.com/epistemer/neozp/tools/lint/plainconsts"
	"github.com/epistemer/neozp/tools/lint/sqlwords"
	"github.com/epistemer/neozp/tools/lint/strfields"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"
)

// Analyzers are the checks neozp-lint runs.
var Analyzers = []*analysis.Analyzer{enumlit.Analyzer, sqlwords.Analyzer, declkeys.Analyzer, mapkeys.Analyzer, idparams.Analyzer, strfields.Analyzer, plainconsts.Analyzer, i18ntext.Analyzer, faults.Analyzer, budget.Analyzer}

// ofTests are the checks that a run with -tests has. The others stay out: a
// test writes a request as a client writes it, or it proves nothing about the
// request, the names and reasons in it are what a person typed, and every
// other literal of a test is its own.
var ofTests = []*analysis.Analyzer{enumlit.Analyzer, sqlwords.Analyzer, declkeys.Analyzer, idparams.Analyzer, strfields.Analyzer}

func main() {
	dir := flag.String("C", ".", "run in this module directory")
	baseline := flag.String("baseline", "", "file listing the findings that are allowed")
	write := flag.Bool("write", false, "write the current findings to -baseline instead of checking")
	tests := flag.Bool("tests", false, "read the tests, and nothing else, by the checks that apply to them")
	only := flag.String("only", "", "comma-separated checks to run (default: all)")
	for _, a := range Analyzers {
		a.Flags.VisitAll(func(f *flag.Flag) {
			flag.Var(f.Value, a.Name+"."+f.Name, f.Usage)
		})
	}
	flag.Parse()
	patterns := flag.Args()
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}
	code, err := run(*dir, *baseline, *write, *only, *tests, patterns)
	if err != nil {
		fmt.Fprintln(os.Stderr, "neozp-lint:", err)
		os.Exit(2)
	}
	os.Exit(code)
}

// Finding is one diagnostic, with its file relative to the module.
type Finding struct {
	File    string
	Line    int
	Col     int
	Check   string
	Message string
	// Key is what the baseline counts: the diagnostic's category when it has
	// one, else its message. A category leaves out what changes with code
	// elsewhere, such as which packages declare a value, so a finding keeps
	// its baseline line while other packages change.
	Key string
	// pos and end are where the finding stands; end is pos for a check that
	// reports only a place.
	pos, end token.Pos
}

func (f Finding) key() string { return f.File + "\t" + f.Check + "\t" + f.Key }

func run(dir, baseline string, write bool, only string, tests bool, patterns []string) (int, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return 0, err
	}
	all := Analyzers
	if tests {
		all = ofTests
	}
	analyzers := all
	if only != "" {
		analyzers = nil
		for _, n := range strings.Split(only, ",") {
			found := false
			for _, a := range all {
				if a.Name == strings.TrimSpace(n) {
					analyzers, found = append(analyzers, a), true
				}
			}
			if !found {
				if tests && slices.ContainsFunc(Analyzers, func(a *analysis.Analyzer) bool { return a.Name == strings.TrimSpace(n) }) {
					return 0, fmt.Errorf("the check %q reads no tests", n)
				}
				return 0, fmt.Errorf("no check named %q", n)
			}
		}
	}
	findings, files, err := lint(abs, analyzers, tests, patterns)
	if err != nil {
		return 0, err
	}
	if write {
		if baseline == "" {
			return 0, fmt.Errorf("-write needs -baseline")
		}
		if only != "" {
			return 0, fmt.Errorf("-write with -only would drop the other checks' baseline lines; write with every check")
		}
		unread := map[string]int{}
		if _, err := os.Stat(baseline); err == nil {
			if unread, err = readBaseline(baseline); err != nil {
				return 0, err
			}
			maps.DeleteFunc(unread, func(k string, _ int) bool { return !leftOut(abs, files, k) })
		}
		return 0, writeBaseline(baseline, findings, unread)
	}
	allowed := map[string]int{}
	if baseline != "" {
		if allowed, err = readBaseline(baseline); err != nil {
			return 0, err
		}
		maps.DeleteFunc(allowed, func(k string, _ int) bool { return leftOut(abs, files, k) })
	}
	if only != "" {
		// Lines of the checks that did not run are neither stale nor used.
		ran := map[string]bool{}
		for _, a := range analyzers {
			ran[a.Name] = true
		}
		for k := range allowed {
			if parts := strings.SplitN(k, "\t", 3); len(parts) < 3 || !ran[parts[1]] {
				delete(allowed, k)
			}
		}
	}
	fresh, stale := Compare(findings, allowed)
	for _, f := range fresh {
		fmt.Printf("%s:%d:%d: %s: %s\n", f.File, f.Line, f.Col, f.Check, f.Message)
	}
	for i := 0; i < len(stale); {
		j := i
		for j < len(stale) && stale[j] == stale[i] {
			j++
		}
		fmt.Printf("%s: baseline lists it %d more time(s) than the code has it; run with -write to shrink the baseline\n", strings.ReplaceAll(stale[i], "\t", ": "), j-i)
		i = j
	}
	if len(fresh) > 0 || len(stale) > 0 {
		fmt.Fprintf(os.Stderr, "neozp-lint: %d new finding(s), %d baseline line(s) to remove\n", len(fresh), len(stale))
		return 1, nil
	}
	return 0, nil
}

// leftOut reports whether a line of the baseline is of a file that is there and
// that the run didn't read.
func leftOut(dir string, read map[string]bool, key string) bool {
	file, _, _ := strings.Cut(key, "\t")
	if read[file] {
		return false
	}
	_, err := os.Stat(filepath.Join(dir, filepath.FromSlash(file)))
	return err == nil
}

// Lint runs the analyzers over the packages that patterns name in dir and
// returns their findings, sorted: those in the tests if tests, else those in
// the rest.
func Lint(dir string, analyzers []*analysis.Analyzer, tests bool, patterns []string) ([]Finding, error) {
	findings, _, err := lint(dir, analyzers, tests, patterns)
	return findings, err
}

// lint is Lint, with the files that it read, relative to dir.
func lint(dir string, analyzers []*analysis.Analyzer, tests bool, patterns []string) ([]Finding, map[string]bool, error) {
	enums.Tests = tests
	asked := analyzers
	if slices.Contains(asked, budget.Analyzer) {
		// budget reports what no other check does, so the others run too.
		analyzers = Analyzers
	}
	cfg := &packages.Config{Mode: packages.LoadAllSyntax, Dir: dir, Tests: tests}
	pkgs, err := packages.Load(cfg, patterns...)
	if err != nil {
		return nil, nil, err
	}
	var loadErrs []string
	packages.Visit(pkgs, nil, func(p *packages.Package) {
		for _, e := range p.Errors {
			loadErrs = append(loadErrs, e.Error())
		}
	})
	if len(loadErrs) > 0 {
		return nil, nil, fmt.Errorf("packages do not load:\n%s", strings.Join(loadErrs, "\n"))
	}
	// Every package of the run declares values for every other, so
	// enumlit, sqlwords and strfields see a value declared in a package
	// that the checked package does not import.
	files := map[string]bool{}
	for _, root := range pkgs {
		for _, name := range root.GoFiles {
			files[within(dir, name)] = true
		}
		prefix := enums.ModulePrefix(root.PkgPath)
		packages.Visit([]*packages.Package{root}, nil, func(p *packages.Package) {
			if p.Types != nil && enums.InModule(p.PkgPath, prefix) {
				enums.AddKnown(p.Types)
			}
		})
	}
	if slices.Contains(analyzers, declkeys.Analyzer) {
		// A first run collects every package's declared keys, so the
		// second sees keys from packages a package does not import.
		first, err := checker.Analyze([]*analysis.Analyzer{declkeys.Analyzer}, pkgs, nil)
		if err != nil {
			return nil, nil, err
		}
		for act := range first.All() {
			for _, pf := range act.AllPackageFacts() {
				if k, ok := pf.Fact.(*declkeys.Keys); ok {
					maps.Copy(declkeys.Known, k.M)
					maps.Copy(declkeys.KnownTexts, k.Texts)
				}
			}
		}
	}
	graph, err := checker.Analyze(analyzers, pkgs, nil)
	if err != nil {
		return nil, nil, err
	}
	var out []Finding
	for act := range graph.All() {
		if !act.IsRoot {
			continue
		}
		if act.Err != nil {
			return nil, nil, fmt.Errorf("%s on %s: %v", act.Analyzer.Name, act.Package.PkgPath, act.Err)
		}
		for _, d := range act.Diagnostics {
			pos := act.Package.Fset.Position(d.Pos)
			f := finding(dir, pos, act.Analyzer.Name, d.Message)
			if d.Category != "" {
				f.Key = d.Category
			}
			f.pos, f.end = d.Pos, max(d.Pos, d.End)
			out = append(out, f)
		}
	}
	out = slices.DeleteFunc(withoutCounted(out), func(f Finding) bool {
		return !slices.ContainsFunc(asked, func(a *analysis.Analyzer) bool { return a.Name == f.Check })
	})
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Col != b.Col {
			return a.Col < b.Col
		}
		return a.Check < b.Check
	})
	return out, files, nil
}

// withoutCounted leaves out budget's findings where another check reports the
// same literal, or text the literal is a piece of: one line for one literal.
func withoutCounted(all []Finding) []Finding {
	at := map[token.Pos]bool{}
	texts := map[string][]Finding{}
	for _, f := range all {
		if f.Check != budget.Name {
			at[f.pos] = true
			if f.end > f.pos {
				texts[f.File] = append(texts[f.File], f)
			}
		}
	}
	return slices.DeleteFunc(all, func(f Finding) bool {
		return f.Check == budget.Name && (at[f.pos] || slices.ContainsFunc(texts[f.File], func(o Finding) bool {
			return o.pos <= f.pos && f.pos < o.end
		}))
	})
}

// within is a file's name relative to dir.
func within(dir, name string) string {
	rel, err := filepath.Rel(dir, name)
	if err != nil {
		rel = name
	}
	return filepath.ToSlash(rel)
}

func finding(dir string, pos token.Position, check, msg string) Finding {
	return Finding{File: within(dir, pos.Filename), Line: pos.Line, Col: pos.Column, Check: check, Message: msg, Key: msg}
}

// Compare returns the findings the baseline does not allow, and the
// baseline keys that are listed more often than they occur.
func Compare(findings []Finding, allowed map[string]int) (fresh []Finding, stale []string) {
	left := map[string]int{}
	for k, n := range allowed {
		left[k] = n
	}
	for _, f := range findings {
		if left[f.key()] > 0 {
			left[f.key()]--
			continue
		}
		fresh = append(fresh, f)
	}
	for k, n := range left {
		for ; n > 0; n-- {
			stale = append(stale, k)
		}
	}
	sort.Strings(stale)
	return fresh, stale
}

func readBaseline(path string) (map[string]int, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := map[string]int{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		i := strings.LastIndexByte(line, '\t')
		if i < 0 || strings.Count(line[:i], "\t") < 2 {
			return nil, fmt.Errorf("%s:%d: want file, check, message and count separated by tabs", path, n)
		}
		count, err := strconv.Atoi(line[i+1:])
		if err != nil || count < 1 {
			return nil, fmt.Errorf("%s:%d: bad count %q", path, n, line[i+1:])
		}
		if _, dup := out[line[:i]]; dup {
			return nil, fmt.Errorf("%s:%d: the same finding is listed twice; write its count once", path, n)
		}
		out[line[:i]] = count
	}
	return out, sc.Err()
}

// writeBaseline writes the findings, and the lines that it is given.
func writeBaseline(path string, findings []Finding, counts map[string]int) error {
	for _, f := range findings {
		counts[f.key()]++
	}
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString("# neozp-lint baseline: findings allowed until they are fixed. Rewrite with -write; never add a line by hand.\n")
	for _, k := range keys {
		fmt.Fprintf(&b, "%s\t%d\n", k, counts[k])
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}
