package enumerated

import (
	"fmt"
	"go/ast"
	goconstant "go/constant"
	"go/token"
	"go/types"
	"iter"
	"maps"
	"math/big"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Controls whether additional facts are exported;
// must be set in tests only.
var testingExtraFacts = false

var Analyzer = &analysis.Analyzer{
	Name:       "enumerated",
	Doc:        "find declarations of enumerated types and enumerated constants",
	Run:        run,
	ResultType: reflect.TypeFor[Result](),
	FactTypes:  []analysis.Fact{new(isEnumeratedFact), new(constantValueFact)},
}

func init() {
	Analyzer.Flags.BoolVar(&fNoBitwise, "B", fNoBitwise, "disregard an enumerated constant if its value uses bitwise operators")
	Analyzer.Flags.BoolVar(&fIota, "i", fIota, "consider an enumerated constant only if its value uses iota")
	Analyzer.Flags.BoolVar(&fPkgLevel, "p", fPkgLevel, "consider enumerated types and enumerated constants declared at top level only")
}

var (
	fNoBitwise = false
	fIota      = false
	fPkgLevel  = false
)

func resetFlags() {
	fNoBitwise = false
	fIota = false
	fPkgLevel = false
}

// Result describes the members of each enumerated type. Members missing from
// transitive export data are represented by constants reconstructed from facts.
type Result map[*types.Named][]*types.Const

func run(pass *analysis.Pass) (any, error) {
	find(pass, &options{
		requirePkgLevel: fPkgLevel,
		requireIota:     fIota,
		rejectBitwise:   fNoBitwise,
	})

	m := make(Result)
	for _, f := range pass.AllObjectFacts() {
		fact, ok := f.Fact.(*isEnumeratedFact)
		if !ok {
			continue
		}
		switch obj := f.Object.(type) {
		case *types.Const:
			if obj.Pkg() == pass.Pkg {
				t := obj.Type().(*types.Named)
				m[t] = append(m[t], obj)
			}
		case *types.TypeName:
			if obj.Pkg() != pass.Pkg {
				t := obj.Type().(*types.Named)
				if cs := importedMembers(t, fact.Members); len(cs) > 0 {
					m[t] = cs
				}
			}
		}
	}
	return m, nil
}

func importedMembers(t *types.Named, members []constant) []*types.Const {
	pkg := t.Obj().Pkg()
	var cs []*types.Const
	for _, member := range members {
		if c, ok := pkg.Scope().Lookup(member.Name).(*types.Const); ok {
			cs = append(cs, c)
		} else if ast.IsExported(member.Name) {
			// Vet can re-export the type's fact without its constants or
			// their declarations. Use fact order consistently in that case.
			cs = nil
			for i, member := range members {
				if ast.IsExported(member.Name) {
					cs = append(cs, types.NewConst(token.Pos(i+1), pkg, member.Name, t, member.value(t)))
				}
			}
			break
		}
	}
	return cs
}

type options struct {
	requirePkgLevel bool
	requireIota     bool
	rejectBitwise   bool
}

var bitwiseOps = map[token.Token]struct{}{
	token.AND:     {},
	token.OR:      {},
	token.XOR:     {}, // both binary and unary
	token.SHL:     {},
	token.SHR:     {},
	token.AND_NOT: {},
}

func find(pass *analysis.Pass, opts *options) {
	var (
		valueExprs       = make(map[*types.Const]ast.Expr)
		enumeratedConsts []*types.Const
	)

	for _, file := range pass.Files {
		findTypes(pass, file, opts)
		v, e := findConsts(pass, file, opts)
		maps.Copy(valueExprs, v)
		enumeratedConsts = append(enumeratedConsts, e...)
	}

	if opts.requireIota || opts.rejectBitwise {
		localFacts := make(map[*types.Const]*constantValueFact)
		for c, expr := range valueExprs {
			fact := &constantValueFact{
				Version: 1,
				Bitwise: constantExpressionUsesBitwise(pass, expr, valueExprs),
				Iota:    constantExpressionUsesIota(pass, expr, valueExprs),
			}
			localFacts[c] = fact
			pass.ExportObjectFact(c, fact)
		}
		if opts.requireIota {
			enumeratedConsts = slices.DeleteFunc(enumeratedConsts, func(c *types.Const) bool { return !localFacts[c].Iota })
		}
		if opts.rejectBitwise {
			enumeratedConsts = slices.DeleteFunc(enumeratedConsts, func(c *types.Const) bool { return localFacts[c].Bitwise })
		}
	}

	// Note that the logic in this function implies that each
	// enumerated type in m has at least one enumerated
	// constant.
	// The implementation matches the description in the
	// package comment.
	//
	m := make(map[*types.Named][]*types.Const)
	for _, c := range enumeratedConsts {
		t := c.Type().(*types.Named)
		m[t] = append(m[t], c)
	}

	for t, cs := range m {
		pass.ExportObjectFact(t.Obj(), &isEnumeratedFact{Version: 1, Members: slicemap(cs, toConstant)})
		for _, c := range cs {
			pass.ExportObjectFact(c, &isEnumeratedFact{Version: 1})
		}
	}

	if testingExtraFacts {
		for t, cs := range m {
			pass.ExportObjectFact(t.Obj(), &enumeratedTypeFact{slicemap(cs, toConstant)})
			for _, c := range cs {
				pass.ExportObjectFact(c, &enumeratedConstantFact{t.Obj().Name()})
			}
		}
	}
}

func findTypes(pass *analysis.Pass, file *ast.File, opts *options) {
	if !testingExtraFacts {
		return
	}

	for decl := range genDecls(file, opts) {
		if decl.Tok != token.TYPE {
			continue
		}
		for _, spec := range decl.Specs {
			obj := pass.TypesInfo.Defs[spec.(*ast.TypeSpec).Name]
			_, ok := permittedEnumeratedType(obj.Type())
			if !ok {
				continue
			}
			pass.ExportObjectFact(obj, &permittedTypeFact{})
		}
	}
}

func findConsts(pass *analysis.Pass, file *ast.File, opts *options) (map[*types.Const]ast.Expr, []*types.Const) {
	var (
		resultValues = make(map[*types.Const]ast.Expr)
		resultConsts []*types.Const
	)

	for decl := range genDecls(file, opts) {
		if decl.Tok != token.CONST {
			continue
		}
		var last []ast.Expr
		for _, spec := range decl.Specs {
			spec := spec.(*ast.ValueSpec)

			// Go spec: "an empty list is equivalent to
			// the textual substitution of the first
			// preceding non-empty expression list ...".
			var values []ast.Expr
			if spec.Values == nil {
				values = last // implicit repetition
			} else {
				values, last = spec.Values, spec.Values
			}
			assert(len(spec.Names) == len(values))

			for i := 0; i < len(spec.Names); i++ {
				obj := pass.TypesInfo.Defs[spec.Names[i]]
				resultValues[obj.(*types.Const)] = values[i]

				c, ok := permittedEnumeratedConstant(obj)
				if !ok {
					continue
				}
				resultConsts = append(resultConsts, c)
			}
		}
	}

	return resultValues, resultConsts
}

func permittedEnumeratedType(t types.Type) (*types.Named, bool) {
	// As of go1.27, the Go spec and package go/types vary in
	// terminology.
	// For our purposes, an enumerated type must be (in Go
	// spec terminology) a defined type. It must not be one
	// of the predeclared types[*]. This concept is
	// represented by *types.Named in go/types.
	//
	// [*] Note: parts of the Go spec say that bool, the
	// predeclared numeric types (except byte and rune), and
	// string are defined types.
	//
	// Note: *types.Named in packages go/types is different
	// from the term "named type" as used in the Go spec.
	n, ok := t.(*types.Named)
	if !ok {
		return nil, false
	}
	// The type definition must not specify type parameters.
	if n.TypeParams() != nil {
		return nil, false
	}
	// The underlying type must be a numeric or string type.
	basic, ok := n.Underlying().(*types.Basic)
	if !ok {
		return nil, false
	}
	if info := basic.Info(); info&(types.IsNumeric|types.IsString) == 0 {
		return nil, false
	}
	return n, true
}

func permittedEnumeratedConstant(obj types.Object) (*types.Const, bool) {
	c, ok := obj.(*types.Const)
	if !ok {
		return nil, false
	}
	// The type of the constant firstly must be a permitted
	// enumerated type.
	t, ok := permittedEnumeratedType(c.Type())
	if !ok {
		return nil, false
	}
	if isBlankIdentifier(obj) {
		// Note that blank identifier objects have a nil parent
		// scope in package go/types. This would be relevant for
		// the upcoming scope check if this early return did not
		// exist.
		return nil, false
	}
	// To be considered an enumerated constant of a given
	// enumerated type, the type declaration and the constant
	// declaration must be in the same block.
	//
	// The above requirement implies that a enumerated
	// constant of a given enumerated type must be declared
	// in the same package as the type.
	if t.Obj().Parent() != c.Parent() {
		return nil, false
	}
	return c, true
}

func isBlankIdentifier(obj types.Object) bool {
	// Note: go/types/decl.go performs a direct comparison
	// like this. It appears that this is the canonical way
	// to check for the blank identifier.
	return obj.Name() == "_"
}

func genDecls(file *ast.File, opts *options) iter.Seq[*ast.GenDecl] {
	if opts.requirePkgLevel {
		return func(yield func(*ast.GenDecl) bool) {
			for _, d := range file.Decls {
				genDecl, ok := d.(*ast.GenDecl)
				if !ok {
					continue
				}
				if !yield(genDecl) {
					break
				}
			}
		}
	} else {
		return func(yield func(*ast.GenDecl) bool) {
			for n := range ast.Preorder(file) {
				genDecl, ok := n.(*ast.GenDecl)
				if !ok {
					continue
				}
				if !yield(genDecl) {
					break
				}
			}
		}
	}
}

var universeIota = types.Universe.Lookup("iota")

func constantExpressionUsesIota(pass *analysis.Pass, expr ast.Expr, exprs map[*types.Const]ast.Expr) bool {
	checkIdentifier := func(obj types.Object) bool {
		if obj.Pkg() == pass.Pkg {
			c, ok := obj.(*types.Const)
			if !ok {
				return false
			}
			return constantExpressionUsesIota(pass, exprs[c], exprs)
		}
		f := new(constantValueFact)
		return pass.ImportObjectFact(obj, f) && f.Iota
	}

	for n := range ast.Preorder(expr) {
		switch n := n.(type) {
		case *ast.Ident:
			if obj := pass.TypesInfo.Uses[n]; obj != nil {
				if obj == universeIota {
					return true
				}
				if checkIdentifier(obj) {
					return true
				}
			}
		}
	}
	return false
}

func constantExpressionUsesBitwise(pass *analysis.Pass, expr ast.Expr, exprs map[*types.Const]ast.Expr) bool {
	checkIdentifier := func(obj types.Object) bool {
		if obj.Pkg() == pass.Pkg {
			c, ok := obj.(*types.Const)
			if !ok {
				return false
			}
			return constantExpressionUsesBitwise(pass, exprs[c], exprs)
		}
		f := new(constantValueFact)
		return pass.ImportObjectFact(obj, f) && f.Bitwise
	}

	for n := range ast.Preorder(expr) {
		switch n := n.(type) {
		case *ast.BinaryExpr:
			if _, ok := bitwiseOps[n.Op]; ok {
				return true
			}
		case *ast.UnaryExpr:
			if _, ok := bitwiseOps[n.Op]; ok {
				return true
			}
		case *ast.Ident:
			if obj := pass.TypesInfo.Uses[n]; obj != nil {
				if checkIdentifier(obj) {
					return true
				}
			}
		}
	}
	return false
}

func slicemap[S ~[]E, E, F any](s S, fn func(E) F) []F {
	var ret []F
	if s != nil {
		ret = make([]F, len(s))
		for i := range s {
			ret[i] = fn(s[i])
		}
	}
	return ret
}

func assert(x bool) {
	if !x {
		panic("assertion failed")
	}
}

var _ analysis.Fact = (*isEnumeratedFact)(nil)
var _ analysis.Fact = (*constantValueFact)(nil)

type isEnumeratedFact struct {
	Version int
	Members []constant
}

func (*isEnumeratedFact) AFact()           {}
func (f *isEnumeratedFact) String() string { return "enumerated" }

type constantValueFact struct {
	Version int
	Bitwise bool
	Iota    bool
}

func (*constantValueFact) AFact() {}
func (f *constantValueFact) String() string {
	buf := []byte("constantvalue:--")
	if f.Bitwise {
		buf[len(buf)-2] = 'b'
	}
	if f.Iota {
		buf[len(buf)-1] = 'i'
	}
	return string(buf)
}

type constant struct {
	Name  string
	Value string
}

func toConstant(c *types.Const) constant {
	return constant{
		Name:  c.Name(),
		Value: c.Val().ExactString(),
	}
}

func (c constant) value(t *types.Named) goconstant.Value {
	info := t.Underlying().(*types.Basic).Info()
	switch {
	case info&types.IsString != 0:
		return goconstant.MakeFromLiteral(c.Value, token.STRING, 0)
	case info&types.IsComplex != 0:
		real, imag, _ := strings.Cut(strings.TrimPrefix(c.Value, "("), " + ")
		return goconstant.BinaryOp(numberValue(real), token.ADD,
			goconstant.MakeImag(numberValue(strings.TrimSuffix(imag, "i)"))))
	case info&types.IsFloat != 0:
		return goconstant.ToFloat(numberValue(c.Value))
	default:
		return goconstant.MakeFromLiteral(c.Value, token.INT, 0)
	}
}

// ExactString uses a fraction for rational values and a hexadecimal
// floating-point literal for other non-integral real values.
func numberValue(value string) goconstant.Value {
	if num, den, ok := strings.Cut(value, "/"); ok {
		return goconstant.BinaryOp(goconstant.MakeFromLiteral(num, token.INT, 0), token.QUO,
			goconstant.MakeFromLiteral(den, token.INT, 0))
	}
	if strings.HasPrefix(strings.TrimPrefix(value, "-"), "0x") {
		// Keep the hexadecimal form even if the value also fits in a rational.
		if f, ok := new(big.Float).SetPrec(4 * uint(len(value))).SetString(value); ok {
			return goconstant.Make(f)
		}
	}
	return goconstant.MakeFromLiteral(value, token.FLOAT, 0)
}

// The following fact types are emitted only in tests.

var _ analysis.Fact = (*enumeratedTypeFact)(nil)
var _ analysis.Fact = (*permittedTypeFact)(nil)
var _ analysis.Fact = (*enumeratedConstantFact)(nil)

type enumeratedTypeFact struct {
	// The enumerated constants of this type.
	Elements []constant
}

func (*enumeratedTypeFact) AFact() {}

func (f *enumeratedTypeFact) String() string {
	var buf strings.Builder
	fmt.Fprintf(&buf, "elements:")
	for i, c := range f.Elements {
		fmt.Fprintf(&buf, "%s = %s", c.Name, c.Value)
		if i != len(f.Elements)-1 {
			fmt.Fprint(&buf, ", ")
		}
	}
	return buf.String()
}

type enumeratedConstantFact struct {
	Type string
}

func (f *enumeratedConstantFact) AFact()         {}
func (f *enumeratedConstantFact) String() string { return fmt.Sprintf("elementof:%s", f.Type) }

type permittedTypeFact struct{}

func (*permittedTypeFact) AFact()         {}
func (*permittedTypeFact) String() string { return "permittedtype" }
