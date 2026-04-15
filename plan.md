# Compiler Project Plan — "Kira" Language

A minimal imperative language compiled in Go, targeting C code generation.
**Timeline: 2 days (April 4–5, 2026)**

---

## Language: "Kira"

A small, clean imperative language with:
- Integer and string types
- Variables with `let`
- Arithmetic & comparison operators
- `if/else`, `while` control flow
- `print` statement (strings and expressions)
- `read` statement (read integer from stdin)
- Arrays (integer arrays with fixed size)
- Functions with return values
- Comments with `//`

### Sample Program

```
fn gcd(a : int, b : int) : int {
    while b != 0 {
        let temp : int = b
        b = a % b
        a = temp
    }
    return a
}

fn main() {
    let x : int = 0
    let y : int = 0
    print "Enter two numbers:"
    read x
    read y
    let result : int = gcd(x, y)
    print "GCD is: ", result
}
```

---

## Architecture

```
Source Code (.kira)
       |
       v
  [1. Lexer]  ──>  Token Stream
       |
       v
  [2. Parser]  ──>  AST (Abstract Syntax Tree)
       |
       v
  [3. Semantic Analyzer]  ──>  Annotated AST + Symbol Table
       |
       v
  [4. IR Generator]  ──>  Three-Address Code (TAC)
       |
       v
  [5. Code Generator]  ──>  C source code
       |
       v
  [6. gcc/clang]  ──>  Native binary
```

**Target: C code generation** — this is practical, portable, and easy to verify. The generated C is compiled by gcc to produce a real executable.

**Listing file**: Every compilation produces a `.lst` file with numbered source lines and interleaved error messages.

---

## Project Structure

```
cd_assgn/
├── main.go                 # CLI entry point
├── plan.md                 # This file
├── lexer/
│   ├── lexer.go            # Lexer implementation
│   ├── token.go            # Token types and definitions
│   └── lexer_test.go       # Lexer tests
├── parser/
│   ├── parser.go           # Recursive descent parser
│   ├── ast.go              # AST node definitions
│   └── parser_test.go      # Parser tests
├── semantic/
│   ├── analyzer.go         # Type checking, scope resolution
│   ├── symtable.go         # Symbol table
│   └── analyzer_test.go    # Semantic tests
├── irgen/
│   ├── irgen.go            # IR generation (three-address code)
│   ├── tac.go              # TAC instruction definitions
│   └── irgen_test.go       # IR tests
├── codegen/
│   ├── codegen.go          # C code generator from TAC
│   └── codegen_test.go     # Codegen tests
├── listing/
│   └── listing.go          # Listing file generator
├── errors/
│   └── errors.go           # Error collector (line-numbered errors)
└── examples/
    ├── hello.kira
    ├── gcd.kira
    ├── fibonacci.kira
    ├── arrays.kira
    └── errors.kira          # Intentional errors for demo
```

---

## Detailed Language Spec

### Types
- `int` — 64-bit integer
- `string` — string literal (only for print, no string variables)
- `int[N]` — fixed-size integer array

### Operators
| Category    | Operators                    |
|-------------|------------------------------|
| Arithmetic  | `+`, `-`, `*`, `/`, `%`     |
| Comparison  | `==`, `!=`, `<`, `>`, `<=`, `>=` |
| Logical     | `and`, `or`, `not`           |
| Assignment  | `=`                          |
| Array index | `[]`                         |

### Keywords
`let`, `if`, `else`, `while`, `fn`, `return`, `print`, `read`, `int`, `and`, `or`, `not`, `true`, `false`

### Statements
- **Variable declaration**: `let x : int = 5`
- **Array declaration**: `let arr : int[10]`
- **Assignment**: `x = expr` or `arr[i] = expr`
- **If/else**: `if expr { ... } else { ... }`
- **While**: `while expr { ... }`
- **Print**: `print expr, expr, ...` (comma-separated, strings or ints)
- **Read**: `read x` (reads integer from stdin)
- **Return**: `return expr`
- **Function call**: `foo(a, b)`

### Functions
```
fn name(param : type, ...) : returntype {
    ...
}
```
- Entry point is `fn main()`
- Functions can call other functions
- No nested functions

### Comments
```
// this is a comment
```

---

## Grammar (Formal)

```
program        -> func_decl*
func_decl      -> "fn" IDENT "(" param_list? ")" (":" type)? block
param_list     -> param ("," param)*
param          -> IDENT ":" type
type           -> "int" | "int" "[" NUMBER "]"
block          -> "{" statement* "}"

statement      -> let_stmt | assign_stmt | if_stmt | while_stmt
               | print_stmt | read_stmt | return_stmt | expr_stmt

let_stmt       -> "let" IDENT ":" type ("=" expr)? 
assign_stmt    -> IDENT ("=" | "[" expr "]" "=") expr
if_stmt        -> "if" expr block ("else" block)?
while_stmt     -> "while" expr block
print_stmt     -> "print" output_item ("," output_item)*
read_stmt      -> "read" IDENT
return_stmt    -> "return" expr?
expr_stmt      -> expr

output_item    -> STRING | expr

expr           -> logic_or
logic_or       -> logic_and ("or" logic_and)*
logic_and      -> equality ("and" equality)*
equality       -> comparison (("==" | "!=") comparison)*
comparison     -> addition (("<" | ">" | "<=" | ">=") addition)*
addition       -> multiplication (("+" | "-") multiplication)*
multiplication -> unary (("*" | "/" | "%") unary)*
unary          -> ("not" | "-") unary | primary
primary        -> NUMBER | STRING | IDENT | IDENT "(" arg_list? ")"
               | IDENT "[" expr "]" | "(" expr ")" | "true" | "false"
arg_list       -> expr ("," expr)*
```

---

## Day-by-Day Plan

### Day 1 (April 4) — Lexer + Parser + AST + Semantic Analysis

#### Block 1: Setup + Lexer (2–3 hrs)
- [ ] Initialize git repo, set up directory structure
- [ ] Define all token types in `lexer/token.go`
  - Identifiers, numbers, strings, keywords, operators, delimiters
- [ ] Implement lexer in `lexer/lexer.go`
  - Scan source character by character
  - Handle: identifiers/keywords, integer literals, string literals (with `\"`, `\\`, `\n`, `\t` escapes), operators (including two-char `==`, `!=`, `<=`, `>=`), comments (`//`), whitespace/newlines (track line numbers)
  - Collect lexer errors (unterminated strings, invalid chars) with line numbers
- [ ] Write lexer tests — tokenize sample programs, verify token streams

#### Block 2: AST + Parser (3–4 hrs)
- [ ] Define AST nodes in `parser/ast.go`
  - Program, FuncDecl, Block, LetStmt, AssignStmt, IfStmt, WhileStmt, PrintStmt, ReadStmt, ReturnStmt, ExprStmt
  - BinaryExpr, UnaryExpr, CallExpr, IndexExpr, Ident, IntLit, StringLit, BoolLit
- [ ] Implement recursive descent parser in `parser/parser.go`
  - Parse functions, statements, expressions with correct precedence
  - Recover from errors: on parse error, skip to next statement boundary and continue
  - Collect all parse errors with line numbers
- [ ] Write parser tests — parse sample programs, verify AST structure

#### Block 3: Semantic Analysis (2–3 hrs)
- [ ] Implement symbol table in `semantic/symtable.go`
  - Scoped symbol table (global scope + per-function scope)
  - Store: name, type, scope level, array size (if array)
- [ ] Implement semantic analyzer in `semantic/analyzer.go`
  - Resolve variable references (undeclared variable errors)
  - Type checking (can't add int to string, array index must be int, etc.)
  - Check function calls (arg count, existence)
  - Check main() exists
  - Check return types
  - Duplicate declaration errors
- [ ] Write semantic tests

### Day 2 (April 5) — IR + CodeGen + Listing + Polish

#### Block 4: IR Generation (2–3 hrs)
- [ ] Define TAC instructions in `irgen/tac.go`
  - Operations: ASSIGN, ADD, SUB, MUL, DIV, MOD, NEG, NOT
  - Comparisons: EQ, NE, LT, GT, LE, GE
  - Control flow: LABEL, GOTO, IF_FALSE_GOTO
  - Functions: FUNC_BEGIN, FUNC_END, PARAM, CALL, RETURN
  - I/O: PRINT_INT, PRINT_STR, READ_INT
  - Arrays: ARRAY_DECL, ARRAY_STORE, ARRAY_LOAD
- [ ] Implement IR generator in `irgen/irgen.go`
  - Walk the AST, emit TAC instructions
  - Generate temporary variables (t0, t1, t2, ...)
  - Generate labels (L0, L1, L2, ...)
  - Handle short-circuit evaluation for `and`/`or`
- [ ] Write IR tests

#### Block 5: Code Generator (2–3 hrs)
- [ ] Implement C code generator in `codegen/codegen.go`
  - Walk TAC instructions, emit equivalent C code
  - Map TAC temps to C local variables
  - Handle function definitions, control flow labels/gotos
  - Emit `#include <stdio.h>` and proper `main()` signature
  - Arrays become C arrays
  - Print becomes `printf`, read becomes `scanf`
- [ ] Write codegen tests
- [ ] Test full pipeline: `.kira` -> tokens -> AST -> TAC -> C -> compile with gcc -> run

#### Block 6: Listing File + CLI + Error Handling (1–2 hrs)
- [ ] Implement listing file generator in `listing/listing.go`
  - Number each source line
  - Interleave error messages after the line they refer to
  - Write to `.lst` file
- [ ] Implement error collector in `errors/errors.go`
  - Collect errors from all phases with line numbers
  - Sort by line number for listing
- [ ] Build CLI in `main.go`
  - `./kira <file.kira>` — compile and produce output
  - Flags: `--tokens` (dump token stream), `--ast` (dump AST), `--ir` (dump TAC), `--listing` (produce listing file)
  - On success: generate `.c` file, optionally invoke gcc
  - On error: produce listing file with errors, exit with code 1

#### Block 7: Examples + Testing (1–2 hrs)
- [ ] Write example programs:
  - `hello.kira` — hello world with print
  - `gcd.kira` — GCD with functions and while
  - `fibonacci.kira` — fibonacci with arrays
  - `factorial.kira` — recursive factorial
  - `errors.kira` — program with intentional errors (for demo)
- [ ] End-to-end test: compile each example, run the binary, verify output
- [ ] Test listing file output with error programs

---

## Novelty Ideas (Bonus Points)

Pick 1–2 of these:
1. **AST Visualization** — dump the AST as a tree in the terminal using box-drawing characters
2. **Colored error messages** — gcc-style errors with source line highlighting and carets pointing to the error location
3. **IR optimization pass** — constant folding (e.g., `3 + 5` becomes `8` at compile time)
4. **REPL mode** — interactive mode for quick expression evaluation

---

## Key Design Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Target | C code | Portable, easy to verify, avoids platform-specific asm |
| Parser type | Recursive descent | Simple, no external tools needed, good error recovery |
| IR format | Three-address code | Classic, maps well to C, easy to generate |
| Language style | C-like braces | Familiar, unambiguous, easy to parse |
| Implementation | Pure Go, no deps | Clean, fast compilation, no vendoring headaches |

---

## Commands Cheatsheet

```bash
# Build the compiler
go build -o kira .

# Compile a program
./kira examples/hello.kira

# Compile and run
./kira examples/hello.kira && gcc -o hello output.c && ./hello

# Show tokens
./kira --tokens examples/hello.kira

# Show AST
./kira --ast examples/hello.kira

# Show IR
./kira --ir examples/hello.kira

# Run tests
go test ./...
```
