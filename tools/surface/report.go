package main

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

// Counts are the numbers of one package or module.
type Counts struct{ Total, Code, TestsOnly, Unused int }

func (c *Counts) add(u Use) {
	c.Total++
	switch u {
	case Code:
		c.Code++
	case TestsOnly:
		c.TestsOnly++
	default:
		c.Unused++
	}
}

func pct(n, total int) string {
	if total == 0 {
		return "-"
	}
	return fmt.Sprintf("%.1f%%", 100*float64(n)/float64(total))
}

func count(p *Package) Counts {
	var c Counts
	for _, id := range p.Idents {
		c.add(p.Use[id.Key()])
	}
	return c
}

// Write renders the report. Everything in it is sorted, so the same input
// gives the same bytes.
func Write(w io.Writer, r *Result, o Options, command string) {
	byMod := map[string][]*Package{}
	for _, p := range r.Packages {
		byMod[p.Module] = append(byMod[p.Module], p)
	}
	fmt.Fprintf(w, "## Summary\n\n")
	fmt.Fprintf(w, "| Module | Packages | Exported | Used in code | Used only in tests | Unused | In code | Code or tests |\n|---|---:|---:|---:|---:|---:|---:|---:|\n")
	var all Counts
	for _, m := range r.Modules {
		key := m.Path + "@" + m.Version
		var c Counts
		n := 0
		for _, p := range byMod[key] {
			if p.Catalogue {
				continue
			}
			n++
			pc := count(p)
			c.Total += pc.Total
			c.Code += pc.Code
			c.TestsOnly += pc.TestsOnly
			c.Unused += pc.Unused
		}
		if c.Total == 0 {
			continue
		}
		all.Total += c.Total
		all.Code += c.Code
		all.TestsOnly += c.TestsOnly
		all.Unused += c.Unused
		fmt.Fprintf(w, "| `%s` %s | %d | %d | %d | %d | %d | %s | %s |\n", m.Path, m.Version, n,
			c.Total, c.Code, c.TestsOnly, c.Unused, pct(c.Code, c.Total), pct(c.Code+c.TestsOnly, c.Total))
	}
	nonCat := 0
	for _, p := range r.Packages {
		if !p.Catalogue {
			nonCat++
		}
	}
	fmt.Fprintf(w, "| **all** | %d | %d | %d | %d | %d | %s | %s |\n\n", nonCat,
		all.Total, all.Code, all.TestsOnly, all.Unused, pct(all.Code, all.Total), pct(all.Code+all.TestsOnly, all.Total))
	var cats []*Package
	for _, p := range r.Packages {
		if p.Catalogue {
			cats = append(cats, p)
		}
	}
	if len(cats) > 0 {
		fmt.Fprintf(w, "Catalogues, counted apart (a data set, not an API):\n\n| Package | Exported | In code | Tests only | Unused |\n|---|---:|---:|---:|---:|\n")
		for _, p := range cats {
			c := count(p)
			fmt.Fprintf(w, "| `%s` | %d | %d | %d | %d |\n", p.Path, c.Total, c.Code, c.TestsOnly, c.Unused)
		}
		fmt.Fprintf(w, "\n")
	}
	fmt.Fprintf(w, "\"In code\" is the share of exported identifiers the app's non-test code refers to; \"Code or tests\" adds those only its `_test.go` files refer to.\n\n")

	fmt.Fprintf(w, "## Packages\n\n")
	fmt.Fprintf(w, "| Package | Imported by the app | Exported | In code | Tests only | Unused | In code | Code or tests |\n|---|:-:|---:|---:|---:|---:|---:|---:|\n")
	for _, p := range r.Packages {
		c := count(p)
		imp := "no"
		if p.Imports {
			imp = "yes"
		}
		fmt.Fprintf(w, "| `%s` | %s | %d | %d | %d | %d | %s | %s |\n", p.Path, imp, c.Total, c.Code, c.TestsOnly, c.Unused,
			pct(c.Code, c.Total), pct(c.Code+c.TestsOnly, c.Total))
	}
	fmt.Fprintf(w, "\n")

	fmt.Fprintf(w, "## Wholly unused\n\nMechanical, not a judgement: packages the app never imports, and files in which every exported identifier is unused (three or more of them). Each is a candidate for \"a whole feature\" in D2's sense.\n\n")
	for _, m := range r.Modules {
		key := m.Path + "@" + m.Version
		var lines []string
		for _, p := range byMod[key] {
			c := count(p)
			rel := strings.TrimPrefix(strings.TrimPrefix(p.Path, m.Path), "/")
			if rel == "" {
				rel = "(root)"
			}
			if p.Catalogue {
				continue
			}
			if !p.Imports {
				lines = append(lines, fmt.Sprintf("- package `%s`: not imported (%d exported)", rel, c.Total))
				continue
			}
			for _, f := range wholeFiles(p) {
				lines = append(lines, fmt.Sprintf("- `%s` in `%s`: %d exported, none used", f.name, rel, f.n))
			}
		}
		if len(lines) == 0 {
			continue
		}
		fmt.Fprintf(w, "### %s %s\n\n%s\n\n", m.Path, m.Version, strings.Join(lines, "\n"))
	}

	fmt.Fprintf(w, "## Unused, by package\n\nGrouped by file; a method is listed as `Type.Method`. Packages the app doesn't import are summarised above, not listed.\n\n")
	for _, p := range r.Packages {
		if !p.Imports || p.Catalogue {
			continue
		}
		groups := map[string][]string{}
		var files []string
		for _, id := range p.Idents {
			if p.Use[id.Key()] != Unused {
				continue
			}
			if _, ok := groups[id.File]; !ok {
				files = append(files, id.File)
			}
			name := id.Name
			if id.Type != "" {
				name = id.Type + "." + id.Name
			}
			groups[id.File] = append(groups[id.File], name)
		}
		if len(files) == 0 {
			continue
		}
		sort.Strings(files)
		c := count(p)
		fmt.Fprintf(w, "### `%s` (%d of %d unused)\n\n", p.Path, c.Unused, c.Total)
		for _, f := range files {
			fmt.Fprintf(w, "- `%s`: %s\n", f, strings.Join(groups[f], ", "))
		}
		fmt.Fprintf(w, "\n")
	}
	fmt.Fprintf(w, "## How to rerun\n\nThe checkout needs its modules downloaded (`go mod download`); the run takes about half a minute.\n\n```bash\n%s\n```\n", command)
}

type fileCount struct {
	name string
	n    int
}

// wholeFiles lists the files of p in which every exported identifier is
// unused, and which have at least three.
func wholeFiles(p *Package) []fileCount {
	total := map[string]int{}
	unused := map[string]int{}
	for _, id := range p.Idents {
		total[id.File]++
		if p.Use[id.Key()] == Unused {
			unused[id.File]++
		}
	}
	var out []fileCount
	for f, n := range total {
		if n >= 3 && unused[f] == n {
			out = append(out, fileCount{f, n})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out
}
