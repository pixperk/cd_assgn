package parser

// All AST nodes implement the Node interface
type Node interface {
	nodeType() string
	GetLine() int
}

// --- Top-level ---

type Program struct {
	Functions []*FuncDecl
}

func (p *Program) nodeType() string { return "Program" }
func (p *Program) GetLine() int     { return 0 }

type FuncDecl struct {
	Name       string
	Params     []*Param
	ReturnType *TypeSpec // nil if void
	Body       *Block
	Line       int
}

func (f *FuncDecl) nodeType() string { return "FuncDecl" }
func (f *FuncDecl) GetLine() int     { return f.Line }

type Param struct {
	Name string
	Type *TypeSpec
	Line int
}

type TypeSpec struct {
	Base      string // "int"
	ArraySize int    // 0 means not an array
	Line      int
}

// --- Statements ---

type Statement interface {
	Node
	stmtNode()
}

type Block struct {
	Stmts []Statement
	Line  int
}

func (b *Block) nodeType() string { return "Block" }
func (b *Block) GetLine() int     { return b.Line }
func (b *Block) stmtNode()        {}

type LetStmt struct {
	Name  string
	Type  *TypeSpec
	Value Expression // may be nil
	Line  int
}

func (l *LetStmt) nodeType() string { return "LetStmt" }
func (l *LetStmt) GetLine() int     { return l.Line }
func (l *LetStmt) stmtNode()        {}

type AssignStmt struct {
	Target string
	Index  Expression // nil if not array assignment
	Value  Expression
	Line   int
}

func (a *AssignStmt) nodeType() string { return "AssignStmt" }
func (a *AssignStmt) GetLine() int     { return a.Line }
func (a *AssignStmt) stmtNode()        {}

type IfStmt struct {
	Condition Expression
	Then      *Block
	Else      *Block // may be nil
	Line      int
}

func (i *IfStmt) nodeType() string { return "IfStmt" }
func (i *IfStmt) GetLine() int     { return i.Line }
func (i *IfStmt) stmtNode()        {}

type WhileStmt struct {
	Condition Expression
	Body      *Block
	Line      int
}

func (w *WhileStmt) nodeType() string { return "WhileStmt" }
func (w *WhileStmt) GetLine() int     { return w.Line }
func (w *WhileStmt) stmtNode()        {}

type PrintStmt struct {
	Items []Expression // can be StringLit or other expressions
	Line  int
}

func (p *PrintStmt) nodeType() string { return "PrintStmt" }
func (p *PrintStmt) GetLine() int     { return p.Line }
func (p *PrintStmt) stmtNode()        {}

type ReadStmt struct {
	Target string
	Line   int
}

func (r *ReadStmt) nodeType() string { return "ReadStmt" }
func (r *ReadStmt) GetLine() int     { return r.Line }
func (r *ReadStmt) stmtNode()        {}

type ReturnStmt struct {
	Value Expression // may be nil
	Line  int
}

func (r *ReturnStmt) nodeType() string { return "ReturnStmt" }
func (r *ReturnStmt) GetLine() int     { return r.Line }
func (r *ReturnStmt) stmtNode()        {}

type ExprStmt struct {
	Expr Expression
	Line int
}

func (e *ExprStmt) nodeType() string { return "ExprStmt" }
func (e *ExprStmt) GetLine() int     { return e.Line }
func (e *ExprStmt) stmtNode()        {}

// --- Expressions ---

type Expression interface {
	Node
	exprNode()
}

type BinaryExpr struct {
	Left  Expression
	Op    string
	Right Expression
	Line  int
}

func (b *BinaryExpr) nodeType() string { return "BinaryExpr" }
func (b *BinaryExpr) GetLine() int     { return b.Line }
func (b *BinaryExpr) exprNode()        {}

type UnaryExpr struct {
	Op      string
	Operand Expression
	Line    int
}

func (u *UnaryExpr) nodeType() string { return "UnaryExpr" }
func (u *UnaryExpr) GetLine() int     { return u.Line }
func (u *UnaryExpr) exprNode()        {}

type CallExpr struct {
	Function string
	Args     []Expression
	Line     int
}

func (c *CallExpr) nodeType() string { return "CallExpr" }
func (c *CallExpr) GetLine() int     { return c.Line }
func (c *CallExpr) exprNode()        {}

type IndexExpr struct {
	Array string
	Index Expression
	Line  int
}

func (i *IndexExpr) nodeType() string { return "IndexExpr" }
func (i *IndexExpr) GetLine() int     { return i.Line }
func (i *IndexExpr) exprNode()        {}

type Ident struct {
	Name string
	Line int
}

func (id *Ident) nodeType() string { return "Ident" }
func (id *Ident) GetLine() int     { return id.Line }
func (id *Ident) exprNode()        {}

type IntLit struct {
	Value int64
	Line  int
}

func (il *IntLit) nodeType() string { return "IntLit" }
func (il *IntLit) GetLine() int     { return il.Line }
func (il *IntLit) exprNode()        {}

type StringLit struct {
	Value string
	Line  int
}

func (sl *StringLit) nodeType() string { return "StringLit" }
func (sl *StringLit) GetLine() int     { return sl.Line }
func (sl *StringLit) exprNode()        {}

type BoolLit struct {
	Value bool
	Line  int
}

func (bl *BoolLit) nodeType() string { return "BoolLit" }
func (bl *BoolLit) GetLine() int     { return bl.Line }
func (bl *BoolLit) exprNode()        {}
