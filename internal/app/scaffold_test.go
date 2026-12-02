package app

import (
	"os"
	"strings"
	"testing"
)

func TestNameHelpers(t *testing.T) {
	for in, want := range map[string]string{"user": "User", "user_profile": "UserProfile", "UserProfile": "UserProfile", "hero-section": "HeroSection"} {
		if got, err := exportedName(in); err != nil || got != want {
			t.Errorf("exportedName(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "1user", "../x", "a b"} {
		if _, err := exportedName(bad); err == nil {
			t.Errorf("exportedName(%q) should fail", bad)
		}
	}
	if got := snakeName("UserProfile"); got != "user_profile" {
		t.Errorf("snakeName = %q", got)
	}
	if got := slugName("AboutUs"); got != "about-us" {
		t.Errorf("slugName = %q", got)
	}
}

func TestRenderGoFileRewritesAppImports(t *testing.T) {
	src := "package x\nimport \"github.com/mrhoseah/dolphin/app/models\"\nvar _ = models.X\n"
	got := renderGoFile(src, "example.com/shop")
	if !strings.Contains(got, `"example.com/shop/app/models"`) {
		t.Fatalf("import not rewritten:\n%s", got)
	}
	if !strings.Contains(got, "import \"example.com/shop/app/models\"\n\nvar") {
		t.Fatalf("not gofmt'd:\n%s", got)
	}
}

func TestGeneratorsUseOnlyPublicAPI(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	os.WriteFile("go.mod", []byte("module example.com/shop\n"), 0644)
	g := NewGenerator()
	for _, err := range []error{
		g.CreateProvider("Payment", "custom", 100),
		g.CreateRepository("Customer"),
		g.CreateAPIController("Invoice"),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err := g.CreateSeeder("User"); err != nil {
		t.Fatal(err)
	}
	if _, err := g.CreateRequest("CreateUser"); err != nil {
		t.Fatal(err)
	}
	if _, err := g.CreateSeeder("User"); err == nil {
		t.Fatal("generators must not overwrite existing files")
	}
	// Model is created alongside a repository that needs it.
	if _, err := os.Stat("app/models/customer.go"); err != nil {
		t.Fatal("repository should create its missing model")
	}
	err := walkFiles(".", func(path, content string) {
		if strings.Contains(content, "mrhoseah/dolphin/internal") || strings.Contains(content, "mrhoseah/dolphin/app/") {
			t.Errorf("%s imports a non-public or wrong-module path", path)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
}

func walkFiles(root string, fn func(path, content string)) error {
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	for _, e := range entries {
		p := root + "/" + e.Name()
		if e.IsDir() {
			if err := walkFiles(p, fn); err != nil {
				return err
			}
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		fn(p, string(b))
	}
	return nil
}

func TestGeneratedConfigRoutesFollowAuthFlag(t *testing.T) {
	for _, auth := range []bool{false, true} {
		t.Chdir(t.TempDir())
		if err := NewGenerator().createConfigFiles(auth); err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile("config/config.yaml")
		want := "  auth: false"
		if auth {
			want = "  auth: true"
		}
		if !strings.Contains(string(b), want) || !strings.Contains(string(b), "  demo: false") {
			t.Fatalf("auth=%v: unexpected routes config:\n%s", auth, b)
		}
	}
}
