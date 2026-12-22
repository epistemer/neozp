package lint_test

import (
	"strings"
	"testing"

	"github.com/epistemer/neozp/tools/lint/budget"
	"github.com/epistemer/neozp/tools/lint/declkeys"
	"github.com/epistemer/neozp/tools/lint/enumlit"
	"github.com/epistemer/neozp/tools/lint/i18ntext"
	"github.com/epistemer/neozp/tools/lint/idparams"
	"github.com/epistemer/neozp/tools/lint/mapkeys"
	"github.com/epistemer/neozp/tools/lint/plainconsts"
	"github.com/epistemer/neozp/tools/lint/sqlwords"
	"github.com/epistemer/neozp/tools/lint/strfields"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestEnumlit(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), enumlit.Analyzer, "example.com/org/shop/enumlit")
}

func TestSQLWords(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), sqlwords.Analyzer, "example.com/org/shop/sqlwords")
}

func TestDeclKeys(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), declkeys.Analyzer, "example.com/org/shop/declkeys")
}

func TestMapKeys(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), mapkeys.Analyzer, "example.com/org/shop/mapkeys")
}

func TestIDParams(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), idparams.Analyzer, "example.com/org/shop/idparams")
}

func TestStrFields(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), strfields.Analyzer, "example.com/org/shop/strfields")
}

func TestPlainConsts(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), plainconsts.Analyzer, "example.com/org/shop/plainconsts", "example.com/org/shop/helpertest")
}

func TestI18nText(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), i18ntext.Analyzer, "example.com/org/shop/i18ntext", "example.com/org/shop/helpertest")
}

func TestBudget(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), budget.Analyzer, "example.com/org/shop/budget", "example.com/org/shop/helpertest")
}

// A list of names with an empty entry, or one in capitals, matches the names
// in it and no more.
func TestI18nTextNames(t *testing.T) {
	names := i18ntext.Analyzer.Flags.Lookup("names")
	was := names.Value.String()
	defer names.Value.Set(was)
	names.Value.Set(strings.ToUpper(was) + ", ,")
	analysistest.Run(t, analysistest.TestData(), i18ntext.Analyzer, "example.com/org/shop/i18ntext")
}
