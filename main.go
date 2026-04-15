package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pixperk/cd_assgn/ast_viz"
	"github.com/pixperk/cd_assgn/codegen"
	"github.com/pixperk/cd_assgn/errors"
	"github.com/pixperk/cd_assgn/irgen"
	"github.com/pixperk/cd_assgn/lexer"
	"github.com/pixperk/cd_assgn/listing"
	"github.com/pixperk/cd_assgn/parser"
	"github.com/pixperk/cd_assgn/semantic"
)

func main() {
	showTokens := flag.Bool("tokens", false, "Dump token stream")
	showAST := flag.Bool("ast", false, "Dump AST")
	showIR := flag.Bool("ir", false, "Dump three-address code IR")
	outputFile := flag.String("o", "", "Output C file path (default: <input>.c)")
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Fprintf(os.Stderr, "Usage: kira [flags] <file.kira>\n")
		flag.PrintDefaults()
		os.Exit(1)
	}

	inputFile := flag.Arg(0)
	sourceBytes, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %s\n", err)
		os.Exit(1)
	}
	source := string(sourceBytes)

	errs := errors.New()

	// === Phase 1: Lexical Analysis ===
	fmt.Println("=== Phase 1: Lexical Analysis ===")
	lex := lexer.New(source, errs)
	tokens := lex.Tokenize()

	if *showTokens {
		fmt.Println("\nToken Stream:")
		for _, tok := range tokens {
			fmt.Println("  ", tok)
		}
		fmt.Println()
	}

	if errs.HasErrors() {
		fmt.Printf("  Lexer found %d error(s)\n", len(errs.Errors))
	} else {
		fmt.Printf("  Lexer: OK (%d tokens)\n", len(tokens))
	}

	// === Phase 2: Parsing ===
	fmt.Println("\n=== Phase 2: Syntax Analysis ===")
	p := parser.New(tokens, errs)
	program := p.Parse()

	if *showAST {
		fmt.Println("\nAST:")
		fmt.Print(ast_viz.Visualize(program))
		fmt.Println()
	}

	errCountAfterParse := len(errs.Errors)
	if errCountAfterParse > 0 {
		fmt.Printf("  Parser found %d error(s)\n", errCountAfterParse)
	} else {
		fmt.Printf("  Parser: OK (%d function(s))\n", len(program.Functions))
	}

	// === Phase 3: Semantic Analysis ===
	fmt.Println("\n=== Phase 3: Semantic Analysis ===")
	analyzer := semantic.New(errs)
	analyzer.Analyze(program)

	errCountAfterSemantic := len(errs.Errors)
	newSemanticErrors := errCountAfterSemantic - errCountAfterParse
	if newSemanticErrors > 0 {
		fmt.Printf("  Semantic analysis found %d error(s)\n", newSemanticErrors)
	} else {
		fmt.Printf("  Semantic Analysis: OK\n")
	}

	// Generate listing file
	baseName := strings.TrimSuffix(inputFile, filepath.Ext(inputFile))
	listingFile := baseName + ".lst"
	listingContent := listing.Generate(source, errs)
	os.WriteFile(listingFile, []byte(listingContent), 0644)
	fmt.Printf("\n  Listing file: %s\n", listingFile)

	// Stop if there are errors
	if errs.HasErrors() {
		fmt.Printf("\n%d error(s) found. Target code not generated.\n", len(errs.Errors))
		fmt.Println(listingContent)
		os.Exit(1)
	}

	// === Phase 4: IR Generation ===
	fmt.Println("\n=== Phase 4: Intermediate Code Generation ===")
	irGenerator := irgen.New()
	instructions := irGenerator.Generate(program)
	fmt.Printf("  IR: OK (%d instructions)\n", len(instructions))

	if *showIR {
		fmt.Println("\nThree-Address Code:")
		for _, inst := range instructions {
			fmt.Println("  ", inst)
		}
		fmt.Println()
	}

	// === Phase 5: Code Generation ===
	fmt.Println("\n=== Phase 5: Code Generation (C) ===")
	cgen := codegen.New(instructions)
	cCode := cgen.Generate()

	outPath := *outputFile
	if outPath == "" {
		outPath = baseName + ".c"
	}

	err = os.WriteFile(outPath, []byte(cCode), 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing output: %s\n", err)
		os.Exit(1)
	}
	fmt.Printf("  Generated: %s\n", outPath)
	fmt.Println("\nCompilation successful!")
	fmt.Printf("To build: gcc -o %s %s\n", baseName, outPath)
}

func printAST(node interface{}, indent int) {
	prefix := strings.Repeat("  ", indent)
	switch n := node.(type) {
	case *parser.Program:
		fmt.Printf("%sProgram\n", prefix)
		for _, fn := range n.Functions {
			printAST(fn, indent+1)
		}
	case *parser.FuncDecl:
		ret := "void"
		if n.ReturnType != nil {
			ret = n.ReturnType.Base
			if n.ReturnType.ArraySize > 0 {
				ret = fmt.Sprintf("int[%d]", n.ReturnType.ArraySize)
			}
		}
		fmt.Printf("%sFuncDecl: %s -> %s (line %d)\n", prefix, n.Name, ret, n.Line)
		for _, p := range n.Params {
			fmt.Printf("%s  Param: %s : %s\n", prefix, p.Name, p.Type.Base)
		}
		printAST(n.Body, indent+1)
	case *parser.Block:
		fmt.Printf("%sBlock\n", prefix)
		for _, s := range n.Stmts {
			printAST(s, indent+1)
		}
	case *parser.LetStmt:
		fmt.Printf("%sLetStmt: %s : %s (line %d)\n", prefix, n.Name, n.Type.Base, n.Line)
		if n.Value != nil {
			printAST(n.Value, indent+1)
		}
	case *parser.AssignStmt:
		fmt.Printf("%sAssignStmt: %s (line %d)\n", prefix, n.Target, n.Line)
		if n.Index != nil {
			fmt.Printf("%s  Index:\n", prefix)
			printAST(n.Index, indent+2)
		}
		printAST(n.Value, indent+1)
	case *parser.IfStmt:
		fmt.Printf("%sIfStmt (line %d)\n", prefix, n.Line)
		fmt.Printf("%s  Condition:\n", prefix)
		printAST(n.Condition, indent+2)
		fmt.Printf("%s  Then:\n", prefix)
		printAST(n.Then, indent+2)
		if n.Else != nil {
			fmt.Printf("%s  Else:\n", prefix)
			printAST(n.Else, indent+2)
		}
	case *parser.WhileStmt:
		fmt.Printf("%sWhileStmt (line %d)\n", prefix, n.Line)
		fmt.Printf("%s  Condition:\n", prefix)
		printAST(n.Condition, indent+2)
		printAST(n.Body, indent+1)
	case *parser.PrintStmt:
		fmt.Printf("%sPrintStmt (line %d)\n", prefix, n.Line)
		for _, item := range n.Items {
			printAST(item, indent+1)
		}
	case *parser.ReadStmt:
		fmt.Printf("%sReadStmt: %s (line %d)\n", prefix, n.Target, n.Line)
	case *parser.ReturnStmt:
		fmt.Printf("%sReturnStmt (line %d)\n", prefix, n.Line)
		if n.Value != nil {
			printAST(n.Value, indent+1)
		}
	case *parser.ExprStmt:
		fmt.Printf("%sExprStmt (line %d)\n", prefix, n.Line)
		printAST(n.Expr, indent+1)
	case *parser.BinaryExpr:
		fmt.Printf("%sBinaryExpr: %s\n", prefix, n.Op)
		printAST(n.Left, indent+1)
		printAST(n.Right, indent+1)
	case *parser.UnaryExpr:
		fmt.Printf("%sUnaryExpr: %s\n", prefix, n.Op)
		printAST(n.Operand, indent+1)
	case *parser.CallExpr:
		fmt.Printf("%sCallExpr: %s\n", prefix, n.Function)
		for _, arg := range n.Args {
			printAST(arg, indent+1)
		}
	case *parser.IndexExpr:
		fmt.Printf("%sIndexExpr: %s\n", prefix, n.Array)
		printAST(n.Index, indent+1)
	case *parser.Ident:
		fmt.Printf("%sIdent: %s\n", prefix, n.Name)
	case *parser.IntLit:
		fmt.Printf("%sIntLit: %d\n", prefix, n.Value)
	case *parser.StringLit:
		fmt.Printf("%sStringLit: %q\n", prefix, n.Value)
	case *parser.BoolLit:
		fmt.Printf("%sBoolLit: %v\n", prefix, n.Value)
	}
}
