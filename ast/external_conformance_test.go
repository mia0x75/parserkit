package ast_test

import (
	"strings"
	"testing"

	"github.com/mia0x75/parserkit/ast"
	"github.com/mia0x75/parserkit/format"
	"github.com/mia0x75/parserkit/lex"
)

type externalSelect struct {
	ast.BaseSelectStmt
	suffix string
}

func (n *externalSelect) Restore(ctx *format.RestoreCtx) error {
	ctx.WriteKeyword("SELECT ")
	if err := n.Fields.Restore(ctx); err != nil {
		return err
	}
	ctx.WritePlain(n.suffix)
	return ctx.Err()
}

func (n *externalSelect) Accept(v ast.Visitor) (ast.Node, bool) {
	entered, skip := v.Enter(n)
	outer, ok := entered.(*externalSelect)
	if !ok || outer == nil {
		return entered, false
	}
	if skip {
		return v.Leave(outer)
	}
	if outer.Fields != nil {
		updated, ok := outer.Fields.Accept(v)
		if !ok {
			return outer, false
		}
		fields, ok := updated.(*ast.FieldList)
		if !ok || fields == nil {
			return outer, false
		}
		outer.Fields = fields
	}
	return v.Leave(outer)
}

var (
	_ ast.SelectStmtNode = (*externalSelect)(nil)
	_ ast.InsertStmtNode = (*dialectInsert)(nil)
	_ ast.UpdateStmtNode = (*p43UpdateOuter)(nil)
	_ ast.DeleteStmtNode = (*p43DeleteOuter)(nil)
)

func TestExternalStatementRolesExposeLiveCore(t *testing.T) {
	t.Parallel()
	selectStmt := &externalSelect{}
	insert := &dialectInsert{}
	update := &p43UpdateOuter{}
	deleteStmt := &p43DeleteOuter{}
	var query ast.SelectStmtNode = selectStmt
	var insertion ast.InsertStmtNode = insert
	var modification ast.UpdateStmtNode = update
	var deletion ast.DeleteStmtNode = deleteStmt
	if query.SelectStmtCore() != &selectStmt.BaseSelectStmt ||
		insertion.InsertStmtCore() != &insert.BaseInsertStmt ||
		modification.UpdateStmtCore() != &update.BaseUpdateStmt ||
		deletion.DeleteStmtCore() != &deleteStmt.BaseDeleteStmt {
		t.Fatal("statement role must return embedded storage")
	}
	filter := &dialectExpr{}
	modification.UpdateStmtCore().Where = filter
	deletion.DeleteStmtCore().Where = filter
	insertion.InsertStmtCore().Query = selectStmt
	query.SelectStmtCore().Distinct = true
	if update.Where != filter || deleteStmt.Where != filter || insert.Query != selectStmt || !selectStmt.Distinct {
		t.Fatal("core mutations must remain visible on outer nodes")
	}
	if (*ast.BaseSelectStmt)(nil).SelectStmtCore() != nil ||
		(*ast.BaseInsertStmt)(nil).InsertStmtCore() != nil ||
		(*ast.BaseUpdateStmt)(nil).UpdateStmtCore() != nil ||
		(*ast.BaseDeleteStmt)(nil).DeleteStmtCore() != nil {
		t.Fatal("nil base must have no core")
	}
}

func TestExternalQueryRetainsDialectDispatch(t *testing.T) {
	t.Parallel()
	expr := &dialectExpr{}
	query := &externalSelect{BaseSelectStmt: ast.BaseSelectStmt{
		Fields: &ast.FieldList{Items: []*ast.SelectItem{{Expr: expr}}},
	}, suffix: " EXTENSION"}
	source := &ast.TableSource{BaseTableSource: ast.BaseTableSource{Source: query, Alias: lex.Ident{Name: "q"}}}
	var out strings.Builder
	if err := source.Restore(format.NewRestoreCtx(&out, format.DialectConfig{}, format.DefaultRestoreFlags)); err != nil {
		t.Fatal(err)
	}
	if out.String() != "(SELECT NULL EXTENSION) AS q" {
		t.Fatalf("outer SQL lost: %q", out.String())
	}
	replacement := &externalSelect{suffix: " replacement"}
	visitedChild := false
	got, ok := source.Accept(visitor{enter: func(n ast.Node) (ast.Node, bool) {
		if n == expr {
			visitedChild = true
		}
		return n, false
	}, leave: func(n ast.Node) (ast.Node, bool) {
		if n == query {
			return replacement, true
		}
		return n, true
	}})
	if !ok || got != source || source.Source != replacement || !visitedChild {
		t.Fatal("shared table source must preserve external query traversal and replacement")
	}
	var typ ast.TypeNode = &typeExpr{}
	typ.TypeCore().Name = ast.QualifiedName{Parts: []lex.Ident{{Name: "custom_type"}}}
	if typ.TypeCore().Name.Parts[0].Name != "custom_type" {
		t.Fatal("external type syntax must remain usable independently of query categories")
	}
}

func TestExternalTypedNilRestoreIsRejected(t *testing.T) {
	t.Parallel()
	var expr *dialectExpr
	var source *fakeTableSourceTable
	for _, tc := range []struct {
		name string
		node ast.Node
	}{
		{"assignment target", &ast.Assignment{Target: expr, Expr: &dialectExpr{}}},
		{"assignment value", &ast.Assignment{Target: &dialectExpr{}, Expr: expr}},
		{"order expression", &ast.OrderItem{BaseOrderItem: ast.BaseOrderItem{Expr: expr}}},
		{"projection expression", &ast.SelectItem{Expr: expr}},
		{"table source", &ast.TableSource{BaseTableSource: ast.BaseTableSource{Source: source}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			ctx := format.NewRestoreCtx(&out, format.DialectConfig{}, format.DefaultRestoreFlags)
			if err := tc.node.Restore(ctx); err == nil || out.Len() != 0 {
				t.Fatalf("typed-nil child must fail before output: error=%v SQL=%q", err, out.String())
			}
		})
	}
}
