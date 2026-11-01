package exhaustive

import (
	"cmp"
	"errors"
	"path/filepath"
	"regexp"
	"slices"
	"testing"

	"github.com/nishanths/exhaustive/internal/passes/finder"
	"github.com/nishanths/exhaustive/passes/enumerated"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/packages"
)

func TestMain(m *testing.M) {
	testingDiagnosticShort = true
	m.Run()
}

func TestAnalyzer(t *testing.T) {
	testdata := analysistest.TestData()
	run := func(t *testing.T, setup func(), patterns ...string) []*analysistest.Result {
		t.Helper()
		resetFlags()
		setup()
		return analysistest.Run(t, filepath.Join(testdata, "analysis"), Analyzer, patterns...)
	}

	t.Run("exprswitch", func(t *testing.T) {
		// Note: Many testdata files under the 'exprswitch' directory
		// include test cases for both expression switch
		// statements and map literals.
		//
		run(t, func() { fCheck = fromElements(exprswitch, mapliteral) }, "test/analysis/exprswitch/general")
		run(t, func() { fCheck = fromElements(exprswitch, mapliteral) }, "test/analysis/exprswitch/directive")
		run(t, func() { fCheck = fromElements(exprswitch, mapliteral); fCheckEnforceOnly = true }, "test/analysis/exprswitch/directive/enforce")
		run(t, func() { fCheck = fromElements(exprswitch); fDefaultEx = true }, "test/analysis/exprswitch/def")
		run(t, func() { fCheck = fromElements(exprswitch); fRequireDefaultCase = true }, "test/analysis/exprswitch/defrequire")
		run(t, func() { fCheck = fromElements(exprswitch) }, "test/analysis/exprswitch/defrequire/directive1")
		run(t, func() { fCheck = fromElements(exprswitch, mapliteral); fCheckGenerated = true }, "test/analysis/exprswitch/generated")
		run(t, func() {
			fCheck = fromElements(exprswitch, mapliteral)
			fExcludeType = repeatFlag[*regexp.Regexp]{values: []*regexp.Regexp{
				regexp.MustCompile("t1"),
				regexp.MustCompile("^test/analysis/exprswitch/pattern\\.P3$"), // no effect: not package-level declaration
				regexp.MustCompile("^test/analysis/exprswitch/typ\\.M1$"),
				regexp.MustCompile("^test/analysis/exprswitch/pattern\\.a2$"),
			}}
			fExcludeConst = repeatFlag[*regexp.Regexp]{values: []*regexp.Regexp{
				regexp.MustCompile("^test/analysis/exprswitch/pattern\\.x2+$"),
				regexp.MustCompile("^test/analysis/exprswitch/pattern\\.Y0$"), // no effect: not package-level declaration
				regexp.MustCompile("^test/analysis/exprswitch/typnew\\.Z3$"),
			}}
		}, "test/analysis/exprswitch/pattern")
		run(t, func() {
			fCheck = fromElements(exprswitch, mapliteral)
			fIncludeType = repeatFlag[*regexp.Regexp]{values: []*regexp.Regexp{
				regexp.MustCompile("t1"),
				regexp.MustCompile("^test/analysis/exprswitch/pattern/includetype\\.P3$"), // no effect: not package-level declaration
				regexp.MustCompile("^test/analysis/exprswitch/typ\\.M1$"),
				regexp.MustCompile("^test/analysis/exprswitch/pattern/includetype\\.a2$"),
			}}
			fExcludeConst = repeatFlag[*regexp.Regexp]{values: []*regexp.Regexp{
				// Note: Exclusion of constants is by
				// name, not by value.
				// Therefore, though V0 == VV0 by value, the value
				// corresponding to VV0 is still required
				// in the switch statement cases.
				regexp.MustCompile("typ\\.V0$"),
				regexp.MustCompile("typ\\.V4$"),
			}}

		}, "test/analysis/exprswitch/pattern/includetype")
		run(t, func() { fCheck = fromElements(exprswitch) }, "test/analysis/exprswitch/unsupported")

		if !testing.Short() {
			run(t, func() { fCheck = fromElements(exprswitch) }, "test/analysis/exprswitch/gostd")
		}
	})

	t.Run("mapliteral", func(t *testing.T) {
		run(t, func() { fCheck = fromElements(mapliteral); fCheckEnforceOnly = true }, "test/analysis/mapliteral/commentassoc")
	})

	t.Run("typeswitch", func(t *testing.T) {
		run(t, func() { fCheck = fromElements(typeswitch) },
			"test/analysis/typeswitch/general",
			"test/analysis/typeswitch/general/embedded",
			"test/analysis/typeswitch/general/alias",
			"test/analysis/typeswitch/general/impossible",
			"test/analysis/typeswitch/general/generic")
		run(t, func() { fCheck = fromElements(typeswitch) }, "test/analysis/typeswitch/general/caseinterface")
		run(t, func() { fCheck = fromElements(typeswitch) }, "test/analysis/typeswitch/directive")
		run(t, func() { fCheck = fromElements(typeswitch); fCheckEnforceOnly = true }, "test/analysis/typeswitch/directive/enforce")
		run(t, func() { fCheck = fromElements(typeswitch); fRequireNilCase = true }, "test/analysis/typeswitch/casenil")
		run(t, func() { fCheck = fromElements(typeswitch); fDefaultEx = true }, "test/analysis/typeswitch/def")
		run(t, func() {
			fCheck = fromElements(typeswitch)
			fExcludeType = repeatFlag[*regexp.Regexp]{values: []*regexp.Regexp{
				regexp.MustCompile("^test/analysis/typeswitch/pattern\\.i$"),
				regexp.MustCompile("^test/analysis/typeswitch/pattern\\.j$"), // no effect: not package-level declaration
				regexp.MustCompile("^test/analysis/typeswitch/pattern\\.a2$"),
			}}
		}, "test/analysis/typeswitch/pattern")

		if !testing.Short() {
			run(t, func() { fCheck = fromElements(typeswitch) }, "test/analysis/typeswitch/gostd")
		}
	})

	t.Run("doc", func(t *testing.T) {
		if !testing.Short() {
			run(t, func() { fCheck = fromElements(exprswitch, mapliteral) }, "test/analysis/packagedoc/exprswitch/...")
			run(t, func() { fCheck = fromElements(typeswitch) }, "test/analysis/packagedoc/typeswitch")
			run(t, func() { fCheck = fromElements(typeswitch); fDefaultEx = true }, "test/analysis/packagedoc/typeswitch/ineffectual")
			run(t, func() { fCheck = fromElements(exprswitch, typeswitch) }, "test/analysis/readmedoc/...")
		}
	})
}

// This test does not check that the analysis reports expected
// diagnostics, facts, results, etc. It only checks that the
// analysis runs without errors and without panics on real
// packages, such as those in the standard library.
func TestRealPackages(t *testing.T) {
	analyze := func(args []string, as ...*analysis.Analyzer) error {
		cfg := packages.Config{
			Mode:  packages.LoadAllSyntax | packages.NeedModule,
			Tests: true,
		}
		pkgs, err := packages.Load(&cfg, args...)
		if err != nil {
			return err
		}
		if len(pkgs) == 0 {
			return errors.New("matched no packages")
		}
		_, err = checker.Analyze(as, pkgs, nil)
		if err != nil {
			return err
		}
		return nil
	}

	run := func(t *testing.T, setup func(), patterns ...string) {
		t.Helper()
		resetFlags()
		setup()
		if err := analyze(patterns, Analyzer); err != nil {
			t.Errorf("unexpected error analyzing %v: %s", patterns, err)
		}
	}

	c := fromElements(exprswitch, mapliteral, typeswitch)

	run(t, func() { fCheck = c }, "net")

	if !testing.Short() {
		// Note: This could specify the name "std" instead of
		// specifying individual package names, but in low memory
		// environments where tests might run the analysis will
		// commonly run out of memory for the former.
		run(t, func() { fCheck = c },
			"fmt",
			"go/...",
			"html/template",
			"io/...",
			"net/...",
			"os/...",
			"reflect",
			"regexp/...",
			"runtime/...",
			"sync/...",
			"unsafe")
	}
}

func TestParseSyntaxElements(t *testing.T) {
	type testcase struct {
		input string
		want  []syntaxElement
		err   string
	}

	testcases := []testcase{
		{"switch", []syntaxElement{exprswitch}, ""},
		{"mapliteral", []syntaxElement{mapliteral}, ""},
		{"typeswitch", []syntaxElement{typeswitch}, ""},
		{"switch,mapliteral", []syntaxElement{exprswitch, mapliteral}, ""},
		{"mapliteral,typeswitch", []syntaxElement{mapliteral, typeswitch}, ""},
		{"switch,typeswitch,mapliteral", []syntaxElement{exprswitch, typeswitch, mapliteral}, ""},
		{"typeswitch,mapliteral,switch", []syntaxElement{typeswitch, mapliteral, exprswitch}, ""},
		{"typeswitch,switch,typeswitch,mapliteral", []syntaxElement{typeswitch, exprswitch, mapliteral}, ""},

		{"", nil, "empty string"},
		{"  ", nil, "unknown element \"  \""},
		{",", nil, "unknown element \"\""},
		{" ,,", nil, "unknown element \" \""},
		{"switch,", nil, "unknown element \"\""},
		{"mapliteral,,switch", nil, "unknown element \"\""},
		{"switch, mapliteral", nil, "unknown element \" mapliteral\""},
		{"switch,mapliteral ", nil, "unknown element \"mapliteral \""},
		{" switch,mapliteral", nil, "unknown element \" switch\""},
		{"xyz", nil, "unknown element \"xyz\""},
		{"switch,xyz", nil, "unknown element \"xyz\""},
		{"xyz,switch", nil, "unknown element \"xyz\""},
		{"typeswitch,xyz,mapliteral,", nil, "unknown element \"xyz\""},
	}

	for _, tt := range testcases {
		t.Run(tt.input, func(t *testing.T) {
			got, err := parseSyntaxElements(tt.input)
			switch {
			case err == nil && tt.err != "":
				t.Errorf("got nil error, want %q", tt.err)
			case err != nil && tt.err == "":
				t.Errorf("got error %q, want nil", err)
			case err != nil && err.Error() != tt.err:
				t.Errorf("got error %q, want %q", err, tt.err)
			case !slices.Equal(got, tt.want):
				t.Errorf("got: %v, want: %v", got, tt.want)
			}
		})
	}
}

func TestRequires(t *testing.T) {
	type testcase struct {
		check string
		want  []*analysis.Analyzer
		err   string
	}

	testcases := []testcase{
		{"", nil, "invalid value for checkflag: empty string"},
		{"switch,xyz", nil, "invalid value for checkflag: unknown element \"xyz\""},
		{"switch", []*analysis.Analyzer{inspect.Analyzer, enumerated.Analyzer}, ""},
		{"mapliteral", []*analysis.Analyzer{inspect.Analyzer, enumerated.Analyzer}, ""},
		{"typeswitch", []*analysis.Analyzer{inspect.Analyzer, finder.Analyzer}, ""},
		{"switch,mapliteral", []*analysis.Analyzer{inspect.Analyzer, enumerated.Analyzer}, ""},
		{"switch,typeswitch", []*analysis.Analyzer{inspect.Analyzer, enumerated.Analyzer, finder.Analyzer}, ""},
		{"typeswitch,mapliteral", []*analysis.Analyzer{inspect.Analyzer, enumerated.Analyzer, finder.Analyzer}, ""},
		{"switch,typeswitch,mapliteral", []*analysis.Analyzer{inspect.Analyzer, enumerated.Analyzer, finder.Analyzer}, ""},
	}

	// order for stable comparison in tests.
	order := map[*analysis.Analyzer]int{
		inspect.Analyzer:    0,
		enumerated.Analyzer: 1,
		finder.Analyzer:     2,
	}
	byOrder := func(a, b *analysis.Analyzer) int { return cmp.Compare(order[a], order[b]) }

	for _, tt := range testcases {
		t.Run(tt.check, func(t *testing.T) {
			got, err := Requires(tt.check)
			slices.SortFunc(got, byOrder)
			switch {
			case err == nil && tt.err != "":
				t.Errorf("got nil error, want %q", tt.err)
			case err != nil && tt.err == "":
				t.Errorf("got error %q, want nil", err)
			case err != nil && err.Error() != tt.err:
				t.Errorf("got error %q, want %q", err, tt.err)
			case !slices.Equal(got, tt.want):
				t.Errorf("got: %v, want: %v", got, tt.want)
			}
		})
	}
}
