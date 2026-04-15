package listing

import (
	"fmt"
	"strings"

	"github.com/pixperk/cd_assgn/errors"
)

func Generate(source string, errs *errors.ErrorCollector) string {
	errs.SortByLine()
	lines := strings.Split(source, "\n")

	var out strings.Builder
	out.WriteString("=== LISTING FILE ===\n\n")

	for i, line := range lines {
		lineNum := i + 1
		out.WriteString(fmt.Sprintf("%4d | %s\n", lineNum, line))

		// Print any errors for this line
		for _, e := range errs.ErrorsByLine(lineNum) {
			out.WriteString(fmt.Sprintf("       *** %s\n", e.String()))
		}
	}

	// Print errors with line 0 (global errors) at the end
	for _, e := range errs.ErrorsByLine(0) {
		out.WriteString(fmt.Sprintf("\n*** %s\n", e.String()))
	}

	out.WriteString("\n=== END LISTING ===\n")

	if errs.HasErrors() {
		out.WriteString(fmt.Sprintf("\n%d error(s) found. No target code generated.\n", len(errs.Errors)))
	} else {
		out.WriteString("\nNo errors found. Target code generated successfully.\n")
	}

	return out.String()
}
