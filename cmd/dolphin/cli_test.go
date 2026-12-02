package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSetEnvValuesReplacesAndAppends(t *testing.T) {
	in := "APP_NAME=demo\nAPP_KEY=old\n# comment\n"
	got := setEnvValues(in, map[string]string{"APP_KEY": "new", "JWT_SECRET": "jwt"}, []string{"APP_KEY", "JWT_SECRET"})
	want := "APP_NAME=demo\nAPP_KEY=new\n# comment\nJWT_SECRET=jwt\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSetEnvValuesEmptyInput(t *testing.T) {
	got := setEnvValues("", map[string]string{"A": "1"}, []string{"A"})
	if got != "A=1\n" {
		t.Fatalf("got %q", got)
	}
}

func TestRandomSecretIsUniqueAndLongEnough(t *testing.T) {
	a, _ := randomSecret(32)
	b, _ := randomSecret(32)
	if a == b || len(a) < 32 {
		t.Fatalf("weak secrets: %q %q", a, b)
	}
}

func TestAppModule(t *testing.T) {
	cases := []struct {
		name, gomod string
		mainGo      bool
		want        string
	}{
		{"app", "module example.com/shop\n\ngo 1.25\n", true, "example.com/shop"},
		{"framework repo", "module github.com/mrhoseah/dolphin\n", true, ""},
		{"no main.go", "module example.com/lib\n", false, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)
			os.WriteFile(filepath.Join(dir, "go.mod"), []byte(tc.gomod), 0644)
			if tc.mainGo {
				os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0644)
			}
			if got := appModule(); got != tc.want {
				t.Fatalf("appModule() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestStoragePathStaysInsideRoot(t *testing.T) {
	for in, want := range map[string]string{
		"docs/a.txt":      "docs/a.txt",
		"../../.env":      ".env",
		"/etc/passwd":     "etc/passwd",
		"a/../../b/c.txt": "b/c.txt",
	} {
		got, err := storagePath(in)
		if err != nil || got != want {
			t.Errorf("storagePath(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
}
