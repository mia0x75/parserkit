package ast

// BaseInsertStmt shares insertion syntax without dispatching on a dialect's
// behalf. The outer statement owns traversal, restoration and conflict clauses.
type BaseInsertStmt struct {
	BaseDML
	// Table is the write target, not a FROM source or a join.
	Table TableRefNode
	// Columns are syntactic write targets: column references, or a dialect's
	// field/subscript targets. The grammar restricts which expressions occur.
	// A nil list is absent; a non-nil empty list retains explicit ().
	Columns []ExprNode
	// Values and Query are alternative sources. Nil and non-nil empty slices
	// remain distinct; dialect-specific sources such as SET belong outside.
	Values [][]ExprNode
	Query  QueryNode
	// Returning is the optional projection of inserted rows.
	Returning *FieldList
}

func (n *BaseInsertStmt) InsertStmtCore() *BaseInsertStmt { return n }

// InsertStmtNode keeps conflict and source extensions on the dialect outer.
type InsertStmtNode interface {
	DMLNode
	InsertStmtCore() *BaseInsertStmt
}

// InsertSource borrows exactly one input from an INSERT. A non-nil Set may be empty.
// Conflict assignments and RETURNING are not inputs.
type InsertSource struct {
	Values        [][]ExprNode
	Query         QueryNode
	Set           []*Assignment
	DefaultValues bool
}

// InsertSourceOf checks the source choice in constant time. It does not validate
// individual rows or assignments. Dialects expose InsertSet or IsDefaultValues
// when they support those forms.
func InsertSourceOf(stmt InsertStmtNode) (InsertSource, bool) {
	if !nodePresent(stmt) {
		return InsertSource{}, false
	}
	core := stmt.InsertStmtCore()
	if core == nil {
		return InsertSource{}, false
	}
	src := InsertSource{Values: core.Values, Query: core.Query}
	if n, ok := stmt.(interface{ InsertSet() []*Assignment }); ok {
		src.Set = n.InsertSet()
	}
	if n, ok := stmt.(interface{ IsDefaultValues() bool }); ok {
		src.DefaultValues = n.IsDefaultValues()
	}
	if (src.Values != nil && len(src.Values) == 0) || (src.Query != nil && !nodePresent(src.Query)) {
		return InsertSource{}, false
	}
	count := 0
	for _, present := range [...]bool{src.Values != nil, src.Query != nil, src.Set != nil, src.DefaultValues} {
		if present {
			count++
		}
	}
	if count != 1 {
		return InsertSource{}, false
	}
	return src, true
}
