// The exhaustive command runs the exhaustive static analysis on the specified
// packages and reports diagnostics.
//
// Usage:
//
//	exhaustive [flags] [packages]
//
// For more information about specifying packages, see 'go help packages'.
// For more information about flags, run 'exhaustive -h'.
// The flags are described in greater detail in the documentation for package
// enumerated and package exhaustive.
//
//	https://pkg.go.dev/github.com/nishanths/exhaustive/passes/enumerated
//	https://pkg.go.dev/github.com/nishanths/exhaustive/passes/exhaustive
//
// The exhaustive command is built atop packages [singlechecker]
// and [unitchecker].
//
// The exhaustive command can be used with the -vettool flag of 'go vet'.
// See 'go help vet' for more information.
//
//	go install github.com/nishanths/exhaustive/cmd/exhaustive@latest
//	go vet -vettool=$(which exhaustive)
//
// The exhaustive command exits with one of the following values.
// The exact behavior depends on the internals of package singlechecker.
//
//	0    All specified packages were successfully analyzed and
//	     no diagnostics were reported.
//	2    An error occurred parsing flags.
//	3    All specified packages were successfully analyzed and at least
//	     one diagnostic was reported.
//	1    Some other error occurred (e.g. error loading or analyzing
//	     a package).
//
// [singlechecker]: https://golang.org/x/tools/go/analysis/singlechecker
// [unitchecker]: https://golang.org/x/tools/go/analysis/unitchecker
package main

import (
	"flag"

	"github.com/nishanths/exhaustive/passes/enumerated"
	"github.com/nishanths/exhaustive/passes/exhaustive"

	"golang.org/x/tools/go/analysis/singlechecker"
)

func addFlags(dst *flag.FlagSet, src *flag.FlagSet) {
	src.VisitAll(func(f *flag.Flag) {
		if dst.Lookup(f.Name) != nil {
			panic("internal error: conflicting flag -" + f.Name)
		}
		dst.Var(f.Value, f.Name, f.Usage)
	})
}

func main() {
	// Add the flags defined in the enumerated analyzer's
	// flag set to the exhaustive analyzer's flag set;
	// singlechecker will see these additional flags and make
	// them available to the user.
	addFlags(&exhaustive.Analyzer.Flags, &enumerated.Analyzer.Flags)
	singlechecker.Main(exhaustive.Analyzer)
}
