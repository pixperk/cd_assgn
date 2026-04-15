package irgen

import "fmt"

type OpCode int

const (
	// Arithmetic
	OP_ASSIGN OpCode = iota
	OP_ADD
	OP_SUB
	OP_MUL
	OP_DIV
	OP_MOD
	OP_NEG
	OP_NOT

	// Comparison
	OP_EQ
	OP_NE
	OP_LT
	OP_GT
	OP_LE
	OP_GE

	// Logical
	OP_AND
	OP_OR

	// Control flow
	OP_LABEL
	OP_GOTO
	OP_IF_FALSE_GOTO

	// Functions
	OP_FUNC_BEGIN
	OP_FUNC_END
	OP_PARAM
	OP_CALL
	OP_RETURN

	// I/O
	OP_PRINT_INT
	OP_PRINT_STR
	OP_PRINT_NEWLINE
	OP_READ_INT

	// Arrays
	OP_ARRAY_DECL
	OP_ARRAY_STORE // arr[index] = value
	OP_ARRAY_LOAD  // dest = arr[index]

	// Literals
	OP_LOAD_CONST
)

var opNames = map[OpCode]string{
	OP_ASSIGN:        "ASSIGN",
	OP_ADD:           "ADD",
	OP_SUB:           "SUB",
	OP_MUL:           "MUL",
	OP_DIV:           "DIV",
	OP_MOD:           "MOD",
	OP_NEG:           "NEG",
	OP_NOT:           "NOT",
	OP_EQ:            "EQ",
	OP_NE:            "NE",
	OP_LT:            "LT",
	OP_GT:            "GT",
	OP_LE:            "LE",
	OP_GE:            "GE",
	OP_AND:           "AND",
	OP_OR:            "OR",
	OP_LABEL:         "LABEL",
	OP_GOTO:          "GOTO",
	OP_IF_FALSE_GOTO: "IF_FALSE_GOTO",
	OP_FUNC_BEGIN:    "FUNC_BEGIN",
	OP_FUNC_END:      "FUNC_END",
	OP_PARAM:         "PARAM",
	OP_CALL:          "CALL",
	OP_RETURN:        "RETURN",
	OP_PRINT_INT:     "PRINT_INT",
	OP_PRINT_STR:     "PRINT_STR",
	OP_PRINT_NEWLINE: "PRINT_NEWLINE",
	OP_READ_INT:      "READ_INT",
	OP_ARRAY_DECL:    "ARRAY_DECL",
	OP_ARRAY_STORE:   "ARRAY_STORE",
	OP_ARRAY_LOAD:    "ARRAY_LOAD",
	OP_LOAD_CONST:    "LOAD_CONST",
}

// Instruction represents a single three-address code instruction
type Instruction struct {
	Op     OpCode
	Result string // destination
	Arg1   string // first operand
	Arg2   string // second operand (optional)
	Line   int    // source line for debugging
}

func (i Instruction) String() string {
	name := opNames[i.Op]
	switch i.Op {
	case OP_LABEL:
		return fmt.Sprintf("%s:", i.Result)
	case OP_GOTO:
		return fmt.Sprintf("  GOTO %s", i.Result)
	case OP_IF_FALSE_GOTO:
		return fmt.Sprintf("  IF_FALSE %s GOTO %s", i.Arg1, i.Result)
	case OP_FUNC_BEGIN:
		return fmt.Sprintf("FUNC_BEGIN %s", i.Result)
	case OP_FUNC_END:
		return fmt.Sprintf("FUNC_END %s", i.Result)
	case OP_ASSIGN:
		return fmt.Sprintf("  %s = %s", i.Result, i.Arg1)
	case OP_NEG, OP_NOT:
		return fmt.Sprintf("  %s = %s %s", i.Result, name, i.Arg1)
	case OP_RETURN:
		if i.Arg1 != "" {
			return fmt.Sprintf("  RETURN %s", i.Arg1)
		}
		return "  RETURN"
	case OP_PARAM:
		return fmt.Sprintf("  PARAM %s", i.Arg1)
	case OP_CALL:
		if i.Result != "" {
			return fmt.Sprintf("  %s = CALL %s, %s", i.Result, i.Arg1, i.Arg2)
		}
		return fmt.Sprintf("  CALL %s, %s", i.Arg1, i.Arg2)
	case OP_PRINT_INT:
		return fmt.Sprintf("  PRINT_INT %s", i.Arg1)
	case OP_PRINT_STR:
		return fmt.Sprintf("  PRINT_STR %q", i.Arg1)
	case OP_PRINT_NEWLINE:
		return "  PRINT_NEWLINE"
	case OP_READ_INT:
		return fmt.Sprintf("  READ_INT %s", i.Result)
	case OP_ARRAY_DECL:
		return fmt.Sprintf("  ARRAY_DECL %s[%s]", i.Result, i.Arg1)
	case OP_ARRAY_STORE:
		return fmt.Sprintf("  %s[%s] = %s", i.Result, i.Arg1, i.Arg2)
	case OP_ARRAY_LOAD:
		return fmt.Sprintf("  %s = %s[%s]", i.Result, i.Arg1, i.Arg2)
	default:
		return fmt.Sprintf("  %s = %s %s %s", i.Result, i.Arg1, name, i.Arg2)
	}
}
