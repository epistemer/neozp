// Package sqlwords reports quoted words in SQL text that repeat a declared
// enumeration value, such as `where state = 'active'` where merchant.Active
// exists. The query and the constant then hold the same value twice, and a
// renamed or misspelt one fails only when the query runs. Pass the constant
// as a query parameter instead, or let the database's enum type and its
// generated Go type hold the values once.
//
// A string literal counts as SQL when it holds a SQL keyword (select,
// insert, update, delete, where, values, returning, join, set) or the
// quoted word follows =, <>, != or in ( or sits in a parenthesised list.
// Generated files are skipped.
package sqlwords

import (
	"fmt"
	"go/ast"
	"go/token"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/epistemer/neozp/tools/lint/internal/enums"
	"golang.org/x/tools/go/analysis"
)

// Analyzer is sqlwords.
var Analyzer = &analysis.Analyzer{
	Name: "sqlwords",
	Doc:  "report quoted words in SQL text that repeat a declared enumeration value",
	URL:  "https://github.com/epistemer/neozp/tree/main/tools/lint",
	Run:  run,
}

var (
	keyword = regexp.MustCompile(`(?i)\b(select|insert\s+into|update|delete\s+from|where|values|returning|join|set)\b`)
	quoted  = regexp.MustCompile(`'([A-Za-z_][A-Za-z0-9_.:-]*)'`)
	nearby  = regexp.MustCompile(`(=|<>|!=|(?i:\bin)\s*\(|,|\()\s*$`)
)

func run(pass *analysis.Pass) (any, error) {
	set := enums.Of(pass.Pkg)
	for _, f := range pass.Files {
		if enums.Skip(pass.Fset, f) {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			text, err := strconv.Unquote(lit.Value)
			if err != nil || !strings.Contains(text, "'") {
				return true
			}
			sql := keyword.MatchString(text)
			for _, m := range quoted.FindAllStringSubmatchIndex(text, -1) {
				word := text[m[2]:m[3]]
				holders := set.Values[word]
				if len(holders) == 0 {
					continue
				}
				if !sql && !nearby.MatchString(text[:m[0]]) {
					continue
				}
				hs := append([]string(nil), holders...)
				sort.Strings(hs)
				pass.Report(analysis.Diagnostic{Pos: lit.Pos(), URL: pass.Analyzer.URL, Category: fmt.Sprintf("SQL text repeats '%s'", word),
					Message: fmt.Sprintf("SQL text repeats '%s', which %s holds; pass the constant as a parameter", word, strings.Join(hs, " or "))})
			}
			return true
		})
	}
	return nil, nil
}
