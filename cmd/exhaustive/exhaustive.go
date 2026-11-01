// The exhaustive command runs the [exhaustive] static analysis on the specified
// packages and reports diagnostics.
//
// The synopsis of the command is:
//
//	exhaustive [-B] [-casenil] [-d] [-defrequire] [-e] [-g] [-i] [-p]
//	           [-check string] [-constignore regexp] [-typeignore regexp]
//	           [-typeonly regexp] [packages]
//	exhaustive -h | -help
//
// For a description of the flags, see file 'description.txt' in
// the package or see 'exhaustive -h'.
// For more information about specifying packages, see 'go help packages'.
//
// The exhaustive command exits with one of the following values:
//
//	0    Ran successfully, no diagnostics were reported.
//	1    An error occurred.
//	3    Ran successfully, diagnostics were reported.
//
// [exhaustive]: https://pkg.go.dev/github.com/nishanths/exhaustive/passes/exhaustive
package main

import (
	_ "embed"
	"log"
	"os"

	"github.com/nishanths/exhaustive/internal/driver"
	"github.com/nishanths/exhaustive/passes/enumerated"
	"github.com/nishanths/exhaustive/passes/exhaustive"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/packages"
)

const progname = "exhaustive"

//go:embed synopsis.txt
var synopsis string

//go:embed description.txt
var description []byte

var flagAnalyzers = []*analysis.Analyzer{
	enumerated.Analyzer,
	exhaustive.Analyzer,
}

func main() {
	log.SetFlags(0)
	log.SetPrefix(progname + ": ")

	fs := driver.ParseFlags(progname, synopsis, description, flagAnalyzers...)
	if err := editRequires(); err != nil {
		log.Fatal(err)
	}
	exitStatus := driver.Run(fs.Args(), packages.LoadAllSyntax, exhaustive.Analyzer)
	os.Exit(exitStatus)
}

func editRequires() error {
	check := exhaustive.Analyzer.Flags.Lookup("check").Value.String()
	r, err := exhaustive.Requires(check)
	if err != nil {
		return err
	}
	exhaustive.Analyzer.Requires = r
	return nil
}
