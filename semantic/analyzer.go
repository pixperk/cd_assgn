package semantic

import (
	"fmt"

	"github.com/pixperk/cd_assgn/errors"
	"github.com/pixperk/cd_assgn/parser"
)

type Analyzer struct {
	Errors      *errors.ErrorCollector
	globalScope *Scope
	currentScope *Scope
	currentFunc *parser.FuncDecl
}

func New(errs *errors.ErrorCollector) *Analyzer {
	global := NewScope(nil)
	return &Analyzer{
		Errors:       errs,
		globalScope:  global,
		currentScope: global,
	}
}

func (a *Analyzer) Analyze(prog *parser.Program) {
	// First pass: register all functions
	for _, fn := range prog.Functions {
		retType := ""
		if fn.ReturnType != nil {
			retType = typeSpecToString(fn.ReturnType)
		}
		var paramTypes []string
		for _, p := range fn.Params {
			paramTypes = append(paramTypes, typeSpecToString(p.Type))
		}
		sym := &Symbol{
			Name:       fn.Name,
			Kind:       SymFunc,
			ParamCount: len(fn.Params),
			ParamTypes: paramTypes,
			ReturnType: retType,
			Line:       fn.Line,
		}
		if err := a.globalScope.Define(sym); err != nil {
			a.Errors.Add(fn.Line, 0, "Semantic", fmt.Sprintf("function '%s' is already declared", fn.Name))
		}
	}

	// Check main exists
	if a.globalScope.Resolve("main") == nil {
		a.Errors.Add(0, 0, "Semantic", "missing 'main' function")
	}

	// Second pass: analyze function bodies
	for _, fn := range prog.Functions {
		a.analyzeFunc(fn)
	}
}

func (a *Analyzer) analyzeFunc(fn *parser.FuncDecl) {
	a.currentFunc = fn
	a.pushScope()
	defer a.popScope()

	// Define parameters
	for _, p := range fn.Params {
		sym := &Symbol{
			Name:      p.Name,
			Kind:      SymParam,
			Type:      typeSpecToString(p.Type),
			ArraySize: p.Type.ArraySize,
			Line:      p.Line,
		}
		if err := a.currentScope.Define(sym); err != nil {
			a.Errors.Add(p.Line, 0, "Semantic", err.Error())
		}
	}

	a.analyzeBlock(fn.Body)
}

func (a *Analyzer) analyzeBlock(block *parser.Block) {
	for _, stmt := range block.Stmts {
		a.analyzeStmt(stmt)
	}
}

func (a *Analyzer) analyzeStmt(stmt parser.Statement) {
	switch s := stmt.(type) {
	case *parser.LetStmt:
		a.analyzeLetStmt(s)
	case *parser.AssignStmt:
		a.analyzeAssignStmt(s)
	case *parser.IfStmt:
		a.analyzeExpr(s.Condition)
		a.pushScope()
		a.analyzeBlock(s.Then)
		a.popScope()
		if s.Else != nil {
			a.pushScope()
			a.analyzeBlock(s.Else)
			a.popScope()
		}
	case *parser.WhileStmt:
		a.analyzeExpr(s.Condition)
		a.pushScope()
		a.analyzeBlock(s.Body)
		a.popScope()
	case *parser.PrintStmt:
		for _, item := range s.Items {
			a.analyzeExpr(item)
		}
	case *parser.ReadStmt:
		sym := a.currentScope.Resolve(s.Target)
		if sym == nil {
			a.Errors.Add(s.Line, 0, "Semantic", fmt.Sprintf("undeclared variable '%s'", s.Target))
		} else if sym.ArraySize > 0 {
			a.Errors.Add(s.Line, 0, "Semantic", "cannot read into an array variable directly")
		}
	case *parser.ReturnStmt:
		if s.Value != nil {
			a.analyzeExpr(s.Value)
			if a.currentFunc.ReturnType == nil {
				a.Errors.Add(s.Line, 0, "Semantic", "void function should not return a value")
			}
		}
	case *parser.ExprStmt:
		a.analyzeExpr(s.Expr)
	case *parser.Block:
		a.pushScope()
		a.analyzeBlock(s)
		a.popScope()
	}
}

func (a *Analyzer) analyzeLetStmt(s *parser.LetStmt) {
	sym := &Symbol{
		Name:      s.Name,
		Kind:      SymVar,
		Type:      typeSpecToString(s.Type),
		ArraySize: s.Type.ArraySize,
		Line:      s.Line,
	}
	if err := a.currentScope.Define(sym); err != nil {
		a.Errors.Add(s.Line, 0, "Semantic", err.Error())
	}
	if s.Value != nil {
		if s.Type.ArraySize > 0 {
			a.Errors.Add(s.Line, 0, "Semantic", "cannot initialize array with expression")
		}
		a.analyzeExpr(s.Value)
	}
}

func (a *Analyzer) analyzeAssignStmt(s *parser.AssignStmt) {
	sym := a.currentScope.Resolve(s.Target)
	if sym == nil {
		a.Errors.Add(s.Line, 0, "Semantic", fmt.Sprintf("undeclared variable '%s'", s.Target))
	} else if s.Index != nil {
		// Array element assignment
		if sym.ArraySize == 0 {
			a.Errors.Add(s.Line, 0, "Semantic", fmt.Sprintf("'%s' is not an array", s.Target))
		}
		a.analyzeExpr(s.Index)
	} else if sym.ArraySize > 0 {
		a.Errors.Add(s.Line, 0, "Semantic", "cannot assign to array variable directly")
	}
	a.analyzeExpr(s.Value)
}

func (a *Analyzer) analyzeExpr(expr parser.Expression) string {
	switch e := expr.(type) {
	case *parser.IntLit:
		return "int"
	case *parser.StringLit:
		return "string"
	case *parser.BoolLit:
		return "int" // booleans are ints (0/1)
	case *parser.Ident:
		sym := a.currentScope.Resolve(e.Name)
		if sym == nil {
			a.Errors.Add(e.Line, 0, "Semantic", fmt.Sprintf("undeclared variable '%s'", e.Name))
			return "int"
		}
		return sym.Type
	case *parser.BinaryExpr:
		a.analyzeExpr(e.Left)
		a.analyzeExpr(e.Right)
		return "int"
	case *parser.UnaryExpr:
		a.analyzeExpr(e.Operand)
		return "int"
	case *parser.CallExpr:
		sym := a.currentScope.Resolve(e.Function)
		if sym == nil {
			a.Errors.Add(e.Line, 0, "Semantic", fmt.Sprintf("undeclared function '%s'", e.Function))
			return "int"
		}
		if sym.Kind != SymFunc {
			a.Errors.Add(e.Line, 0, "Semantic", fmt.Sprintf("'%s' is not a function", e.Function))
			return "int"
		}
		if len(e.Args) != sym.ParamCount {
			a.Errors.Add(e.Line, 0, "Semantic", fmt.Sprintf("function '%s' expects %d args, got %d", e.Function, sym.ParamCount, len(e.Args)))
		}
		for _, arg := range e.Args {
			a.analyzeExpr(arg)
		}
		if sym.ReturnType == "" {
			return "void"
		}
		return sym.ReturnType
	case *parser.IndexExpr:
		sym := a.currentScope.Resolve(e.Array)
		if sym == nil {
			a.Errors.Add(e.Line, 0, "Semantic", fmt.Sprintf("undeclared variable '%s'", e.Array))
		} else if sym.ArraySize == 0 {
			a.Errors.Add(e.Line, 0, "Semantic", fmt.Sprintf("'%s' is not an array", e.Array))
		}
		a.analyzeExpr(e.Index)
		return "int"
	default:
		return "int"
	}
}

func (a *Analyzer) pushScope() {
	a.currentScope = NewScope(a.currentScope)
}

func (a *Analyzer) popScope() {
	a.currentScope = a.currentScope.parent
}

func typeSpecToString(t *parser.TypeSpec) string {
	if t.ArraySize > 0 {
		return "int[]"
	}
	return t.Base
}
