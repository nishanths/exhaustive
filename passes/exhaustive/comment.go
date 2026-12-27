package exhaustive

import (
	"go/ast"
	"go/token"
	"sort"

	"golang.org/x/tools/go/ast/inspector"
)

func switchComments(c inspector.Cursor, fset *token.FileSet, groups []*ast.CommentGroup) []*ast.CommentGroup {
	return nodeComments(c, fset, groups)
}

func compositeLitComments(c inspector.Cursor, fset *token.FileSet, groups []*ast.CommentGroup) []*ast.CommentGroup {
	var ret []*ast.CommentGroup
	seen := make(map[*ast.CommentGroup]struct{})
	add := func(gs ...*ast.CommentGroup) {
		for _, g := range gs {
			if _, ok := seen[g]; ok {
				continue
			}
			seen[g] = struct{}{}
			ret = append(ret, g)
		}
	}

loop:
	for c := range c.Enclosing((*ast.AssignStmt)(nil), (*ast.ValueSpec)(nil), (*ast.GenDecl)(nil)) {
		switch n := c.Node().(type) {
		case *ast.AssignStmt:
			add(nodeComments(c, fset, groups)...)
			break loop
		case *ast.ValueSpec:
			add(n.Doc)
			add(n.Comment)
			add(nodeComments(c, fset, groups)...)
			// note: do not break the loop here; also need to
			// see the parent *ast.GenDecl.
		case *ast.GenDecl:
			add(n.Doc)
			add(nodeComments(c, fset, groups)...)
			break loop
		}
	}

	return ret
}

// nodeComments returns the comments for the node specified by c.
// The node must be a ast.Decl, ast.Spec, or ast.Stmt node.
// The node must be from a syntactically correct and full Go source file.
// The input comment groups must be in lexical order.
func nodeComments(c inspector.Cursor, fset *token.FileSet, groups []*ast.CommentGroup) []*ast.CommentGroup {
	// Adjusted line numbers can go backwards after a //line directive.
	// Use physical lines to keep the searches in lexical order.
	physicalLine := func(pos token.Pos) int {
		return fset.PositionFor(pos, false).Line
	}

	// The comment group must start after the line of the
	// previous node.
	var afterLine int
	if v, ok := c.PrevSibling(); ok {
		afterLine = physicalLine(v.Node().End())
	} else {
		afterLine = physicalLine(c.Parent().Node().Pos())
	}

	idx := sort.Search(len(groups), func(i int) bool {
		return physicalLine(groups[i].Pos()) > afterLine
	})
	groups = groups[idx:]

	// The comment group must end before the target node.
	idx = sort.Search(len(groups), func(i int) bool {
		return groups[i].End() > c.Node().Pos()
	})
	groups = groups[:idx]

	// The comment group must end either on the line
	// immediately before the target node or on the same line
	// as the target node.
	// In other words, there must be no empty lines between
	// the comment group and the target node.
	cLine := physicalLine(c.Node().Pos())
	idx = sort.Search(len(groups), func(i int) bool {
		return physicalLine(groups[i].End()) >= cLine-1
	})
	groups = groups[idx:]

	return groups
}
