package app

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

var identPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)

// exportedName turns "user_profile" or "userProfile" into "UserProfile".
func exportedName(name string) (string, error) {
	if !identPattern.MatchString(name) {
		return "", fmt.Errorf("invalid name %q: use letters, digits, - and _, starting with a letter", name)
	}
	var b strings.Builder
	upper := true
	for _, r := range name {
		if r == '_' || r == '-' {
			upper = true
			continue
		}
		if upper {
			r = unicode.ToUpper(r)
			upper = false
		}
		b.WriteRune(r)
	}
	return b.String(), nil
}

// snakeName turns "UserProfile" into "user_profile".
func snakeName(name string) string {
	var b strings.Builder
	for i, r := range name {
		if unicode.IsUpper(r) {
			if i > 0 && name[i-1] != '_' {
				b.WriteByte('_')
			}
			r = unicode.ToLower(r)
		}
		b.WriteRune(r)
	}
	return b.String()
}

// slugName turns "AboutUs" or "about_us" into "about-us".
func slugName(name string) string {
	return strings.ReplaceAll(snakeName(name), "_", "-")
}

// writeNewFile writes content to path, creating parent directories, and
// refuses to overwrite an existing file.
func writeNewFile(path, content string, gofile bool) error {
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%s already exists", path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	if gofile {
		content = renderGoFile(content, appModulePath())
	}
	return os.WriteFile(path, []byte(content), 0644)
}

// CreateSeeder generates database/seeders/<name>.go. The seeder registers
// itself, so `dolphin db:seed` picks it up with no further wiring.
func (g *Generator) CreateSeeder(name string) (string, error) {
	typeName, err := exportedName(strings.TrimSuffix(name, "Seeder"))
	if err != nil {
		return "", err
	}
	path := filepath.Join("database", "seeders", snakeName(typeName)+".go")
	content := strings.NewReplacer("__TYPE__", typeName, "__NAME__", snakeName(typeName)).Replace(`package seeders

import (
	"github.com/mrhoseah/dolphin/pkg/seeders"
	"gorm.io/gorm"
)

func init() { seeders.Register(__TYPE__Seeder{}) }

// __TYPE__Seeder seeds __NAME__ data. It runs once per database.
type __TYPE__Seeder struct{}

// GetName identifies the seeder; it is recorded in the "seeders" table.
func (__TYPE__Seeder) GetName() string { return "__NAME__" }

// GetDependencies lists seeders that must run first.
func (__TYPE__Seeder) GetDependencies() []string { return nil }

// Run inserts the seed data.
func (__TYPE__Seeder) Run(db *gorm.DB) error {
	// Example:
	// return db.Create(&models.__TYPE__{Name: "Example"}).Error
	return nil
}
`)
	return path, writeNewFile(path, content, true)
}

// CreateRequest generates app/http/requests/<name>.go: a struct describing a
// request body with validation rules in its tags.
func (g *Generator) CreateRequest(name string) (string, error) {
	typeName, err := exportedName(strings.TrimSuffix(name, "Request"))
	if err != nil {
		return "", err
	}
	path := filepath.Join("app", "http", "requests", snakeName(typeName)+".go")
	content := strings.ReplaceAll(`package requests

import (
	"encoding/json"
	"net/http"

	"github.com/mrhoseah/dolphin/pkg/validation"
)

// __TYPE__Request is the validated body of a __TYPE__ request.
// Rules: required, string, email, numeric, integer, boolean, url, uuid,
// date[:layout], min:N, max:N (combine with "|").
type __TYPE__Request struct {
	Name  string `+"`json:\"name\" validate:\"required|string\"`"+`
	Email string `+"`json:\"email\" validate:\"required|email\"`"+`
}

// Parse__TYPE__Request decodes and validates the JSON body. On failure it
// writes a 400/422 response and returns ok=false.
func Parse__TYPE__Request(w http.ResponseWriter, r *http.Request) (req __TYPE__Request, ok bool) {
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return req, false
	}
	if errs := validation.ValidateStruct(req); errs != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(map[string]interface{}{"errors": errs})
		return req, false
	}
	return req, true
}
`, "__TYPE__", typeName)
	return path, writeNewFile(path, content, true)
}

// CreatePage generates views/pages/<slug>.fin.html using the base layout and
// returns its path and the URL path it is meant to be served at.
func (g *Generator) CreatePage(name string) (path, url string, err error) {
	if _, err := exportedName(name); err != nil {
		return "", "", err
	}
	slug := slugName(name)
	path = filepath.Join("views", "pages", slug+".fin.html")
	title := strings.ReplaceAll(slug, "-", " ")
	title = strings.ToUpper(title[:1]) + title[1:]
	content := `{{extend "layouts/base.fin.html"}}
{{define "title"}}` + title + `{{end}}
{{define "content"}}
<div class="container mx-auto px-4 py-8">
    <h1 class="text-4xl font-bold mb-4">` + title + `</h1>
</div>
{{end}}
`
	return path, "/" + slug, writeNewFile(path, content, false)
}

// CreatePartial generates views/partials/<slug>.fin.html, a reusable
// fragment to include from other views.
func (g *Generator) CreatePartial(name string) (string, error) {
	if _, err := exportedName(name); err != nil {
		return "", err
	}
	path := filepath.Join("views", "partials", slugName(name)+".fin.html")
	content := "<div>\n    <!-- " + name + " partial -->\n</div>\n"
	return path, writeNewFile(path, content, false)
}
