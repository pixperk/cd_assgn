package errors

import (
	"fmt"
	"sort"
)

type CompileError struct {
	Line    int
	Col     int
	Phase   string
	Message string
}

func (e CompileError) String() string {
	return fmt.Sprintf("[%s] Error at line %d, col %d: %s", e.Phase, e.Line, e.Col, e.Message)
}

type ErrorCollector struct {
	Errors []CompileError
}

func New() *ErrorCollector {
	return &ErrorCollector{}
}

func (ec *ErrorCollector) Add(line, col int, phase, msg string) {
	ec.Errors = append(ec.Errors, CompileError{
		Line:    line,
		Col:     col,
		Phase:   phase,
		Message: msg,
	})
}

func (ec *ErrorCollector) HasErrors() bool {
	return len(ec.Errors) > 0
}

func (ec *ErrorCollector) SortByLine() {
	sort.Slice(ec.Errors, func(i, j int) bool {
		if ec.Errors[i].Line == ec.Errors[j].Line {
			return ec.Errors[i].Col < ec.Errors[j].Col
		}
		return ec.Errors[i].Line < ec.Errors[j].Line
	})
}

func (ec *ErrorCollector) ErrorsByLine(line int) []CompileError {
	var result []CompileError
	for _, e := range ec.Errors {
		if e.Line == line {
			result = append(result, e)
		}
	}
	return result
}
