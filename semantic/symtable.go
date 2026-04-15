package semantic

import "fmt"

type SymbolKind int

const (
	SymVar SymbolKind = iota
	SymFunc
	SymParam
)

type Symbol struct {
	Name       string
	Kind       SymbolKind
	Type       string // "int", "int[]"
	ArraySize  int    // >0 if array
	ParamCount int    // for functions
	ParamTypes []string
	ReturnType string // for functions: "int" or "" for void
	Line       int
}

type Scope struct {
	symbols map[string]*Symbol
	parent  *Scope
}

func NewScope(parent *Scope) *Scope {
	return &Scope{
		symbols: make(map[string]*Symbol),
		parent:  parent,
	}
}

func (s *Scope) Define(sym *Symbol) error {
	if _, exists := s.symbols[sym.Name]; exists {
		return fmt.Errorf("'%s' is already declared in this scope", sym.Name)
	}
	s.symbols[sym.Name] = sym
	return nil
}

func (s *Scope) Resolve(name string) *Symbol {
	if sym, ok := s.symbols[name]; ok {
		return sym
	}
	if s.parent != nil {
		return s.parent.Resolve(name)
	}
	return nil
}
