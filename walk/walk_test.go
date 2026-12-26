package walk_test

import (
	"errors"
	"testing"

	"github.com/mia0x75/parserkit/ast"
	"github.com/mia0x75/parserkit/walk"
)

func TestSharedRoot(t *testing.T) {
	root := &ast.WildcardExpr{}
	visits := 0
	ok, err := walk.Walk(root, walk.Hooks{Leave: func(ast.Node) { visits++ }})
	if err != nil || !ok || visits != 1 {
		t.Fatal(ok, err, visits)
	}
	if _, err := walk.Rewrite(root, func(ast.Node) (ast.Node, error) { return nil, nil }); !errors.Is(err, walk.ErrReplacement) {
		t.Fatal(err)
	}
}
