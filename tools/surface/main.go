package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	var o Options
	var out string
	flag.StringVar(&o.AppDir, "app", "", "the app's module directory (required)")
	flag.StringVar(&o.Prefix, "prefix", "github.com/epistemer/", "module path prefix to measure")
	flag.StringVar(&o.Self, "self", "github.com/epistemer/example", "the app's own module path")
	flag.StringVar(&out, "out", "", "write the report here (default: stdout)")
	var cats string
	flag.StringVar(&cats, "catalogue", "github.com/epistemer/ui/icons", "comma-separated import paths counted apart as data sets")
	title := flag.String("title", "neozp surface coverage", "report title")
	intro := flag.String("intro", "", "a markdown file placed under the title, before the generated sections")
	flag.Parse()
	if o.AppDir == "" {
		fmt.Fprintln(os.Stderr, "usage: surface -app <dir> [-prefix p] [-self m] [-out file]")
		os.Exit(2)
	}
	for _, c := range strings.Split(cats, ",") {
		if c = strings.TrimSpace(c); c != "" {
			o.Catalogues = append(o.Catalogues, c)
		}
	}
	res, err := Analyze(o)
	if err != nil {
		fmt.Fprintln(os.Stderr, "surface:", err)
		os.Exit(1)
	}
	var body bytes.Buffer
	cmd := "cd tools/surface && go run . -app <Confab checkout> -intro ../../docs/surface-coverage-intro.md -out ../../docs/surface-coverage-2026-12-01.md"
	Write(&body, res, o, cmd)
	var b bytes.Buffer
	fmt.Fprintf(&b, "# %s\n\n", *title)
	if *intro != "" {
		h, err := os.ReadFile(*intro)
		if err != nil {
			fmt.Fprintln(os.Stderr, "surface:", err)
			os.Exit(1)
		}
		b.Write(bytes.TrimRight(h, "\n"))
		b.WriteString("\n\n")
	}
	b.Write(body.Bytes())
	if out == "" {
		os.Stdout.Write(b.Bytes())
		return
	}
	if err := os.WriteFile(filepath.Clean(out), b.Bytes(), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "surface:", err)
		os.Exit(1)
	}
}
