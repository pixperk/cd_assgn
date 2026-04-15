package irgen

import (
	"fmt"
	"strconv"

	"github.com/pixperk/cd_assgn/parser"
)

type IRGenerator struct {
	Instructions []Instruction
	tempCount    int
	labelCount   int
}

func New() *IRGenerator {
	return &IRGenerator{}
}

func (g *IRGenerator) newTemp() string {
	t := fmt.Sprintf("_t%d", g.tempCount)
	g.tempCount++
	return t
}

func (g *IRGenerator) newLabel() string {
	l := fmt.Sprintf("L%d", g.labelCount)
	g.labelCount++
	return l
}

func (g *IRGenerator) emit(op OpCode, result, arg1, arg2 string, line int) {
	g.Instructions = append(g.Instructions, Instruction{
		Op: op, Result: result, Arg1: arg1, Arg2: arg2, Line: line,
	})
}

func (g *IRGenerator) Generate(prog *parser.Program) []Instruction {
	for _, fn := range prog.Functions {
		g.genFunc(fn)
	}
	return g.Instructions
}

func (g *IRGenerator) genFunc(fn *parser.FuncDecl) {
	g.emit(OP_FUNC_BEGIN, fn.Name, "", "", fn.Line)

	// Declare parameters
	for _, p := range fn.Params {
		g.emit(OP_PARAM, p.Name, "", "", p.Line)
	}

	g.genBlock(fn.Body)

	// Ensure function ends with a return
	if len(g.Instructions) == 0 || g.Instructions[len(g.Instructions)-1].Op != OP_RETURN {
		g.emit(OP_RETURN, "", "", "", fn.Line)
	}

	g.emit(OP_FUNC_END, fn.Name, "", "", fn.Line)
}

func (g *IRGenerator) genBlock(block *parser.Block) {
	for _, stmt := range block.Stmts {
		g.genStmt(stmt)
	}
}

func (g *IRGenerator) genStmt(stmt parser.Statement) {
	switch s := stmt.(type) {
	case *parser.LetStmt:
		g.genLetStmt(s)
	case *parser.AssignStmt:
		g.genAssignStmt(s)
	case *parser.IfStmt:
		g.genIfStmt(s)
	case *parser.WhileStmt:
		g.genWhileStmt(s)
	case *parser.PrintStmt:
		g.genPrintStmt(s)
	case *parser.ReadStmt:
		g.emit(OP_READ_INT, s.Target, "", "", s.Line)
	case *parser.ReturnStmt:
		if s.Value != nil {
			val := g.genExpr(s.Value)
			g.emit(OP_RETURN, "", val, "", s.Line)
		} else {
			g.emit(OP_RETURN, "", "", "", s.Line)
		}
	case *parser.ExprStmt:
		g.genExpr(s.Expr)
	}
}

func (g *IRGenerator) genLetStmt(s *parser.LetStmt) {
	if s.Type.ArraySize > 0 {
		g.emit(OP_ARRAY_DECL, s.Name, strconv.Itoa(s.Type.ArraySize), "", s.Line)
		return
	}
	if s.Value != nil {
		val := g.genExpr(s.Value)
		g.emit(OP_ASSIGN, s.Name, val, "", s.Line)
	} else {
		g.emit(OP_ASSIGN, s.Name, "0", "", s.Line)
	}
}

func (g *IRGenerator) genAssignStmt(s *parser.AssignStmt) {
	val := g.genExpr(s.Value)
	if s.Index != nil {
		idx := g.genExpr(s.Index)
		g.emit(OP_ARRAY_STORE, s.Target, idx, val, s.Line)
	} else {
		g.emit(OP_ASSIGN, s.Target, val, "", s.Line)
	}
}

func (g *IRGenerator) genIfStmt(s *parser.IfStmt) {
	cond := g.genExpr(s.Condition)

	if s.Else != nil {
		elseLabel := g.newLabel()
		endLabel := g.newLabel()
		g.emit(OP_IF_FALSE_GOTO, elseLabel, cond, "", s.Line)
		g.genBlock(s.Then)
		g.emit(OP_GOTO, endLabel, "", "", s.Line)
		g.emit(OP_LABEL, elseLabel, "", "", s.Line)
		g.genBlock(s.Else)
		g.emit(OP_LABEL, endLabel, "", "", s.Line)
	} else {
		endLabel := g.newLabel()
		g.emit(OP_IF_FALSE_GOTO, endLabel, cond, "", s.Line)
		g.genBlock(s.Then)
		g.emit(OP_LABEL, endLabel, "", "", s.Line)
	}
}

func (g *IRGenerator) genWhileStmt(s *parser.WhileStmt) {
	startLabel := g.newLabel()
	endLabel := g.newLabel()
	g.emit(OP_LABEL, startLabel, "", "", s.Line)
	cond := g.genExpr(s.Condition)
	g.emit(OP_IF_FALSE_GOTO, endLabel, cond, "", s.Line)
	g.genBlock(s.Body)
	g.emit(OP_GOTO, startLabel, "", "", s.Line)
	g.emit(OP_LABEL, endLabel, "", "", s.Line)
}

func (g *IRGenerator) genPrintStmt(s *parser.PrintStmt) {
	for _, item := range s.Items {
		if str, ok := item.(*parser.StringLit); ok {
			g.emit(OP_PRINT_STR, "", str.Value, "", s.Line)
		} else {
			val := g.genExpr(item)
			g.emit(OP_PRINT_INT, "", val, "", s.Line)
		}
	}
	g.emit(OP_PRINT_NEWLINE, "", "", "", s.Line)
}

// genExpr generates IR for an expression and returns the name of the temp holding the result
func (g *IRGenerator) genExpr(expr parser.Expression) string {
	switch e := expr.(type) {
	case *parser.IntLit:
		return strconv.FormatInt(e.Value, 10)

	case *parser.BoolLit:
		if e.Value {
			return "1"
		}
		return "0"

	case *parser.StringLit:
		// Strings only appear in print, handled separately
		return e.Value

	case *parser.Ident:
		return e.Name

	case *parser.BinaryExpr:
		left := g.genExpr(e.Left)
		right := g.genExpr(e.Right)
		result := g.newTemp()
		op := binaryOpToTAC(e.Op)
		g.emit(op, result, left, right, e.Line)
		return result

	case *parser.UnaryExpr:
		operand := g.genExpr(e.Operand)
		result := g.newTemp()
		if e.Op == "-" {
			g.emit(OP_NEG, result, operand, "", e.Line)
		} else {
			g.emit(OP_NOT, result, operand, "", e.Line)
		}
		return result

	case *parser.CallExpr:
		// Push args
		var argTemps []string
		for _, arg := range e.Args {
			argTemps = append(argTemps, g.genExpr(arg))
		}
		for _, a := range argTemps {
			g.emit(OP_PARAM, "", a, "", e.Line)
		}
		result := g.newTemp()
		g.emit(OP_CALL, result, e.Function, strconv.Itoa(len(e.Args)), e.Line)
		return result

	case *parser.IndexExpr:
		idx := g.genExpr(e.Index)
		result := g.newTemp()
		g.emit(OP_ARRAY_LOAD, result, e.Array, idx, e.Line)
		return result

	default:
		return "0"
	}
}

func binaryOpToTAC(op string) OpCode {
	switch op {
	case "+":
		return OP_ADD
	case "-":
		return OP_SUB
	case "*":
		return OP_MUL
	case "/":
		return OP_DIV
	case "%":
		return OP_MOD
	case "==":
		return OP_EQ
	case "!=":
		return OP_NE
	case "<":
		return OP_LT
	case ">":
		return OP_GT
	case "<=":
		return OP_LE
	case ">=":
		return OP_GE
	case "and":
		return OP_AND
	case "or":
		return OP_OR
	default:
		return OP_ADD
	}
}
