package ast_viz

import (
	"fmt"
	"strings"

	"github.com/pixperk/cd_assgn/parser"
)

const (
	pipe   = "│   "
	tee    = "├── "
	corner = "└── "
	blank  = "    "

	// ANSI colors
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorPurple = "\033[35m"
	colorCyan   = "\033[36m"
	colorGray   = "\033[90m"
)

type TreePrinter struct {
	out strings.Builder
}

func Visualize(prog *parser.Program) string {
	tp := &TreePrinter{}
	tp.printNode(colorCyan+"Program"+colorReset, nil, "")

	for i, fn := range prog.Functions {
		isLast := i == len(prog.Functions)-1
		tp.printFunc(fn, "", isLast)
	}

	return tp.out.String()
}

func (tp *TreePrinter) printNode(label string, children []func(prefix string), prefix string) {
	tp.out.WriteString(label + "\n")
	_ = prefix
}

func (tp *TreePrinter) line(prefix, connector, text string) {
	tp.out.WriteString(prefix + connector + text + "\n")
}

func (tp *TreePrinter) printFunc(fn *parser.FuncDecl, prefix string, isLast bool) {
	conn := tee
	childPrefix := prefix + pipe
	if isLast {
		conn = corner
		childPrefix = prefix + blank
	}

	// Function header
	params := []string{}
	for _, p := range fn.Params {
		ptype := p.Type.Base
		if p.Type.ArraySize > 0 {
			ptype = fmt.Sprintf("int[%d]", p.Type.ArraySize)
		}
		params = append(params, fmt.Sprintf("%s%s%s:%s", colorYellow, p.Name, colorReset, ptype))
	}
	ret := colorGray + "void" + colorReset
	if fn.ReturnType != nil {
		ret = colorGreen + fn.ReturnType.Base + colorReset
	}

	header := fmt.Sprintf("%sfn %s%s%s(%s) : %s %s[line %d]%s",
		colorBlue, colorYellow, fn.Name, colorReset,
		strings.Join(params, ", "), ret,
		colorGray, fn.Line, colorReset)

	tp.line(prefix, conn, header)

	// Body
	tp.printBlock(fn.Body, childPrefix, true)
}

func (tp *TreePrinter) printBlock(block *parser.Block, prefix string, isLast bool) {
	conn := tee
	childPrefix := prefix + pipe
	if isLast {
		conn = corner
		childPrefix = prefix + blank
	}

	tp.line(prefix, conn, colorPurple+"Block"+colorReset)

	for i, stmt := range block.Stmts {
		last := i == len(block.Stmts)-1
		tp.printStmt(stmt, childPrefix, last)
	}
}

func (tp *TreePrinter) printStmt(stmt parser.Statement, prefix string, isLast bool) {
	conn := tee
	childPrefix := prefix + pipe
	if isLast {
		conn = corner
		childPrefix = prefix + blank
	}

	switch s := stmt.(type) {
	case *parser.LetStmt:
		typeName := s.Type.Base
		if s.Type.ArraySize > 0 {
			typeName = fmt.Sprintf("int[%d]", s.Type.ArraySize)
		}
		tp.line(prefix, conn, fmt.Sprintf("%slet%s %s%s%s : %s %s[line %d]%s",
			colorBlue, colorReset, colorYellow, s.Name, colorReset, typeName,
			colorGray, s.Line, colorReset))
		if s.Value != nil {
			tp.printExpr(s.Value, childPrefix, true, "= ")
		}

	case *parser.AssignStmt:
		if s.Index != nil {
			tp.line(prefix, conn, fmt.Sprintf("%sAssign%s %s%s%s[...] %s[line %d]%s",
				colorBlue, colorReset, colorYellow, s.Target, colorReset,
				colorGray, s.Line, colorReset))
			tp.printExpr(s.Index, childPrefix, false, "index: ")
			tp.printExpr(s.Value, childPrefix, true, "= ")
		} else {
			tp.line(prefix, conn, fmt.Sprintf("%sAssign%s %s%s%s %s[line %d]%s",
				colorBlue, colorReset, colorYellow, s.Target, colorReset,
				colorGray, s.Line, colorReset))
			tp.printExpr(s.Value, childPrefix, true, "= ")
		}

	case *parser.IfStmt:
		tp.line(prefix, conn, fmt.Sprintf("%sif%s %s[line %d]%s",
			colorBlue, colorReset, colorGray, s.Line, colorReset))
		hasElse := s.Else != nil
		tp.printExpr(s.Condition, childPrefix, false, "cond: ")
		if hasElse {
			tp.printBlock(s.Then, childPrefix, false)
			tp.line(childPrefix, corner, colorBlue+"else"+colorReset)
			elsePrefix := childPrefix + blank
			tp.printBlock(s.Else, elsePrefix, true)
		} else {
			tp.printBlock(s.Then, childPrefix, true)
		}

	case *parser.WhileStmt:
		tp.line(prefix, conn, fmt.Sprintf("%swhile%s %s[line %d]%s",
			colorBlue, colorReset, colorGray, s.Line, colorReset))
		tp.printExpr(s.Condition, childPrefix, false, "cond: ")
		tp.printBlock(s.Body, childPrefix, true)

	case *parser.PrintStmt:
		tp.line(prefix, conn, fmt.Sprintf("%sprint%s %s[line %d]%s",
			colorBlue, colorReset, colorGray, s.Line, colorReset))
		for i, item := range s.Items {
			last := i == len(s.Items)-1
			tp.printExpr(item, childPrefix, last, "")
		}

	case *parser.ReadStmt:
		tp.line(prefix, conn, fmt.Sprintf("%sread%s %s%s%s %s[line %d]%s",
			colorBlue, colorReset, colorYellow, s.Target, colorReset,
			colorGray, s.Line, colorReset))

	case *parser.ReturnStmt:
		tp.line(prefix, conn, fmt.Sprintf("%sreturn%s %s[line %d]%s",
			colorBlue, colorReset, colorGray, s.Line, colorReset))
		if s.Value != nil {
			tp.printExpr(s.Value, childPrefix, true, "")
		}

	case *parser.ExprStmt:
		tp.line(prefix, conn, fmt.Sprintf("%sExprStmt%s %s[line %d]%s",
			colorBlue, colorReset, colorGray, s.Line, colorReset))
		tp.printExpr(s.Expr, childPrefix, true, "")
	}
}

func (tp *TreePrinter) printExpr(expr parser.Expression, prefix string, isLast bool, label string) {
	conn := tee
	childPrefix := prefix + pipe
	if isLast {
		conn = corner
		childPrefix = prefix + blank
	}

	switch e := expr.(type) {
	case *parser.IntLit:
		tp.line(prefix, conn, fmt.Sprintf("%s%s%d%s", label, colorGreen, e.Value, colorReset))

	case *parser.StringLit:
		tp.line(prefix, conn, fmt.Sprintf("%s%s%q%s", label, colorRed, e.Value, colorReset))

	case *parser.BoolLit:
		tp.line(prefix, conn, fmt.Sprintf("%s%s%v%s", label, colorPurple, e.Value, colorReset))

	case *parser.Ident:
		tp.line(prefix, conn, fmt.Sprintf("%s%s%s%s", label, colorYellow, e.Name, colorReset))

	case *parser.BinaryExpr:
		tp.line(prefix, conn, fmt.Sprintf("%s%s%s%s", label, colorCyan, e.Op, colorReset))
		tp.printExpr(e.Left, childPrefix, false, "")
		tp.printExpr(e.Right, childPrefix, true, "")

	case *parser.UnaryExpr:
		tp.line(prefix, conn, fmt.Sprintf("%s%s%s%s (unary)", label, colorCyan, e.Op, colorReset))
		tp.printExpr(e.Operand, childPrefix, true, "")

	case *parser.CallExpr:
		tp.line(prefix, conn, fmt.Sprintf("%s%scall%s %s%s%s()", label, colorBlue, colorReset, colorYellow, e.Function, colorReset))
		for i, arg := range e.Args {
			last := i == len(e.Args)-1
			tp.printExpr(arg, childPrefix, last, fmt.Sprintf("arg%d: ", i))
		}

	case *parser.IndexExpr:
		tp.line(prefix, conn, fmt.Sprintf("%s%s%s%s[...]", label, colorYellow, e.Array, colorReset))
		tp.printExpr(e.Index, childPrefix, true, "index: ")
	}
}
