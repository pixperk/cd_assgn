package codegen

import (
	"fmt"
	"strings"

	"github.com/pixperk/cd_assgn/irgen"
)

type CCodeGen struct {
	instructions []irgen.Instruction
	output       strings.Builder
	indent       int
	declaredVars map[string]bool // track declared temps/vars in current function
	currentFunc  string
}

func New(instructions []irgen.Instruction) *CCodeGen {
	return &CCodeGen{
		instructions: instructions,
		declaredVars: make(map[string]bool),
	}
}

func (c *CCodeGen) Generate() string {
	c.output.WriteString("#include <stdio.h>\n")
	c.output.WriteString("#include <stdlib.h>\n\n")

	// Forward declarations
	c.generateForwardDecls()
	c.output.WriteString("\n")

	// Generate function bodies
	for i := 0; i < len(c.instructions); i++ {
		inst := c.instructions[i]
		switch inst.Op {
		case irgen.OP_FUNC_BEGIN:
			i = c.generateFunction(i)
		}
	}

	return c.output.String()
}

func (c *CCodeGen) generateForwardDecls() {
	for _, inst := range c.instructions {
		if inst.Op == irgen.OP_FUNC_BEGIN && inst.Result != "main" {
			// Collect params for this function
			params := c.collectParams(inst.Result)
			c.output.WriteString(fmt.Sprintf("long long %s(%s);\n", inst.Result, params))
		}
	}
}

func (c *CCodeGen) collectParams(funcName string) string {
	inFunc := false
	var params []string
	for _, inst := range c.instructions {
		if inst.Op == irgen.OP_FUNC_BEGIN && inst.Result == funcName {
			inFunc = true
			continue
		}
		if inFunc {
			if inst.Op == irgen.OP_PARAM {
				params = append(params, "long long "+inst.Result)
			} else {
				break
			}
		}
	}
	if len(params) == 0 {
		return "void"
	}
	return strings.Join(params, ", ")
}

func (c *CCodeGen) generateFunction(start int) int {
	inst := c.instructions[start]
	funcName := inst.Result
	c.currentFunc = funcName
	c.declaredVars = make(map[string]bool)

	// Collect parameters
	i := start + 1
	var params []string
	for i < len(c.instructions) && c.instructions[i].Op == irgen.OP_PARAM {
		paramName := c.instructions[i].Result
		params = append(params, "long long "+paramName)
		c.declaredVars[paramName] = true
		i++
	}

	paramStr := strings.Join(params, ", ")
	if len(params) == 0 {
		paramStr = "void"
	}

	if funcName == "main" {
		c.output.WriteString(fmt.Sprintf("int main(%s) {\n", "void"))
	} else {
		c.output.WriteString(fmt.Sprintf("long long %s(%s) {\n", funcName, paramStr))
	}
	c.indent = 1

	// Pre-scan for temps used in this function and declare them
	temps := c.collectTemps(i, funcName)
	if len(temps) > 0 {
		c.writeLine(fmt.Sprintf("long long %s;", strings.Join(temps, ", ")))
	}

	// Generate body
	for i < len(c.instructions) {
		inst := c.instructions[i]
		if inst.Op == irgen.OP_FUNC_END {
			if funcName == "main" {
				c.writeLine("return 0;")
			}
			c.indent = 0
			c.output.WriteString("}\n\n")
			return i
		}
		c.generateInstruction(inst)
		i++
	}
	return i
}

func (c *CCodeGen) collectTemps(start int, funcName string) []string {
	seen := make(map[string]bool)
	var temps []string
	for i := start; i < len(c.instructions); i++ {
		inst := c.instructions[i]
		if inst.Op == irgen.OP_FUNC_END {
			break
		}
		// Check result field for temp variables
		if inst.Result != "" && strings.HasPrefix(inst.Result, "_t") && !seen[inst.Result] {
			seen[inst.Result] = true
			temps = append(temps, inst.Result)
		}
	}
	return temps
}

func (c *CCodeGen) generateInstruction(inst irgen.Instruction) {
	switch inst.Op {
	case irgen.OP_ASSIGN:
		if !c.declaredVars[inst.Result] {
			c.writeLine(fmt.Sprintf("long long %s = %s;", inst.Result, c.operand(inst.Arg1)))
			c.declaredVars[inst.Result] = true
		} else {
			c.writeLine(fmt.Sprintf("%s = %s;", inst.Result, c.operand(inst.Arg1)))
		}

	case irgen.OP_ADD:
		c.writeLine(fmt.Sprintf("%s = %s + %s;", inst.Result, c.operand(inst.Arg1), c.operand(inst.Arg2)))
	case irgen.OP_SUB:
		c.writeLine(fmt.Sprintf("%s = %s - %s;", inst.Result, c.operand(inst.Arg1), c.operand(inst.Arg2)))
	case irgen.OP_MUL:
		c.writeLine(fmt.Sprintf("%s = %s * %s;", inst.Result, c.operand(inst.Arg1), c.operand(inst.Arg2)))
	case irgen.OP_DIV:
		c.writeLine(fmt.Sprintf("%s = %s / %s;", inst.Result, c.operand(inst.Arg1), c.operand(inst.Arg2)))
	case irgen.OP_MOD:
		c.writeLine(fmt.Sprintf("%s = %s %% %s;", inst.Result, c.operand(inst.Arg1), c.operand(inst.Arg2)))
	case irgen.OP_NEG:
		c.writeLine(fmt.Sprintf("%s = -%s;", inst.Result, c.operand(inst.Arg1)))
	case irgen.OP_NOT:
		c.writeLine(fmt.Sprintf("%s = !%s;", inst.Result, c.operand(inst.Arg1)))

	case irgen.OP_EQ:
		c.writeLine(fmt.Sprintf("%s = (%s == %s);", inst.Result, c.operand(inst.Arg1), c.operand(inst.Arg2)))
	case irgen.OP_NE:
		c.writeLine(fmt.Sprintf("%s = (%s != %s);", inst.Result, c.operand(inst.Arg1), c.operand(inst.Arg2)))
	case irgen.OP_LT:
		c.writeLine(fmt.Sprintf("%s = (%s < %s);", inst.Result, c.operand(inst.Arg1), c.operand(inst.Arg2)))
	case irgen.OP_GT:
		c.writeLine(fmt.Sprintf("%s = (%s > %s);", inst.Result, c.operand(inst.Arg1), c.operand(inst.Arg2)))
	case irgen.OP_LE:
		c.writeLine(fmt.Sprintf("%s = (%s <= %s);", inst.Result, c.operand(inst.Arg1), c.operand(inst.Arg2)))
	case irgen.OP_GE:
		c.writeLine(fmt.Sprintf("%s = (%s >= %s);", inst.Result, c.operand(inst.Arg1), c.operand(inst.Arg2)))
	case irgen.OP_AND:
		c.writeLine(fmt.Sprintf("%s = (%s && %s);", inst.Result, c.operand(inst.Arg1), c.operand(inst.Arg2)))
	case irgen.OP_OR:
		c.writeLine(fmt.Sprintf("%s = (%s || %s);", inst.Result, c.operand(inst.Arg1), c.operand(inst.Arg2)))

	case irgen.OP_LABEL:
		// Labels go at indent 0 within function
		c.output.WriteString(fmt.Sprintf("%s:;\n", inst.Result))

	case irgen.OP_GOTO:
		c.writeLine(fmt.Sprintf("goto %s;", inst.Result))

	case irgen.OP_IF_FALSE_GOTO:
		c.writeLine(fmt.Sprintf("if (!%s) goto %s;", c.operand(inst.Arg1), inst.Result))

	case irgen.OP_RETURN:
		if inst.Arg1 != "" {
			c.writeLine(fmt.Sprintf("return %s;", c.operand(inst.Arg1)))
		} else if c.currentFunc != "main" {
			c.writeLine("return;")
		}
		// For main, skip bare returns — we add return 0 at FUNC_END

	case irgen.OP_PARAM:
		// Params are pushed before CALL — we handle them in CALL
		// Store in a temp list — handled by looking back from CALL

	case irgen.OP_CALL:
		// Look back for PARAM instructions
		args := c.collectCallArgs(inst)
		argStr := strings.Join(args, ", ")
		if inst.Result != "" {
			c.writeLine(fmt.Sprintf("%s = %s(%s);", inst.Result, inst.Arg1, argStr))
		} else {
			c.writeLine(fmt.Sprintf("%s(%s);", inst.Arg1, argStr))
		}

	case irgen.OP_PRINT_INT:
		c.writeLine(fmt.Sprintf("printf(\"%%lld\", %s);", c.operand(inst.Arg1)))
	case irgen.OP_PRINT_STR:
		c.writeLine(fmt.Sprintf("printf(\"%%s\", %s);", c.cString(inst.Arg1)))
	case irgen.OP_PRINT_NEWLINE:
		c.writeLine("printf(\"\\n\");")

	case irgen.OP_READ_INT:
		if !c.declaredVars[inst.Result] {
			c.writeLine(fmt.Sprintf("long long %s;", inst.Result))
			c.declaredVars[inst.Result] = true
		}
		c.writeLine(fmt.Sprintf("scanf(\"%%lld\", &%s);", inst.Result))

	case irgen.OP_ARRAY_DECL:
		c.writeLine(fmt.Sprintf("long long %s[%s];", inst.Result, inst.Arg1))
		c.declaredVars[inst.Result] = true

	case irgen.OP_ARRAY_STORE:
		c.writeLine(fmt.Sprintf("%s[%s] = %s;", inst.Result, c.operand(inst.Arg1), c.operand(inst.Arg2)))

	case irgen.OP_ARRAY_LOAD:
		c.writeLine(fmt.Sprintf("%s = %s[%s];", inst.Result, inst.Arg1, c.operand(inst.Arg2)))
	}
}

func (c *CCodeGen) collectCallArgs(callInst irgen.Instruction) []string {
	nArgs := 0
	fmt.Sscanf(callInst.Arg2, "%d", &nArgs)
	if nArgs == 0 {
		return nil
	}

	// Walk backwards from current position to find PARAM instructions
	idx := -1
	for i, inst := range c.instructions {
		if inst.Op == callInst.Op && inst.Result == callInst.Result &&
			inst.Arg1 == callInst.Arg1 && inst.Arg2 == callInst.Arg2 && inst.Line == callInst.Line {
			idx = i
			break
		}
	}

	var args []string
	if idx >= 0 {
		paramStart := idx - nArgs
		for j := paramStart; j < idx; j++ {
			if j >= 0 && c.instructions[j].Op == irgen.OP_PARAM {
				args = append(args, c.operand(c.instructions[j].Arg1))
			}
		}
	}
	return args
}

func (c *CCodeGen) operand(s string) string {
	if s == "" {
		return "0"
	}
	return s
}

func (c *CCodeGen) cString(s string) string {
	escaped := strings.ReplaceAll(s, "\\", "\\\\")
	escaped = strings.ReplaceAll(escaped, "\"", "\\\"")
	escaped = strings.ReplaceAll(escaped, "\n", "\\n")
	escaped = strings.ReplaceAll(escaped, "\t", "\\t")
	return "\"" + escaped + "\""
}

func (c *CCodeGen) writeLine(line string) {
	for i := 0; i < c.indent; i++ {
		c.output.WriteString("    ")
	}
	c.output.WriteString(line)
	c.output.WriteString("\n")
}
