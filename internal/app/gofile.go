package app

import (
	"go/format"
	"os"
	"strings"
)

// frameworkAppImport is the import prefix templates use for the app's own
// packages (models, repositories, ...). It is rewritten to the module path
// of the app being generated into.
const frameworkAppImport = DolphinModule + "/app/"

// appModulePath returns the module path declared in ./go.mod, or "" if
// there is none.
func appModulePath() string {
	data, err := os.ReadFile("go.mod")
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		if f := strings.Fields(line); len(f) == 2 && f[0] == "module" {
			return f[1]
		}
	}
	return ""
}

// renderGoFile points app-local imports at the current module and gofmts
// the result. Content that does not parse is returned unformatted so the
// user can see and fix it rather than losing it.
func renderGoFile(content, module string) string {
	if module != "" {
		content = strings.ReplaceAll(content, frameworkAppImport, module+"/app/")
	}
	if formatted, err := format.Source([]byte(content)); err == nil {
		return string(formatted)
	}
	return content
}

// writeGoFile writes a generated Go source file for the app in the
// current directory.
func (g *Generator) writeGoFile(path, content string) error {
	return os.WriteFile(path, []byte(renderGoFile(content, appModulePath())), 0644)
}
