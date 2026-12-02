package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime/debug"

	"github.com/mrhoseah/dolphin/internal/app"
	"github.com/spf13/cobra"
)

var appNamePattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9._/-]*$`)

func newNewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "new <app-name>",
		Short: "Create a new Dolphin application",
		Long: `Create a new Dolphin application in a directory named after the app.

The app name is also used as the Go module path, e.g. "my-app" or
"github.com/you/my-app" (the directory is the last path element).`,
		Args: cobra.ExactArgs(1),
		RunE: runNew,
	}
	cmd.Flags().String("frontend", "fin", "Frontend stack: fin, react or vue")
	cmd.Flags().Bool("auth", false, "Include authentication scaffolding")
	cmd.Flags().Bool("no-deps", false, "Skip 'go get' and 'go mod tidy'")
	cmd.Flags().String("dolphin-path", "", "Use a local Dolphin checkout (adds a replace directive; for framework development)")
	return cmd
}

func runNew(cmd *cobra.Command, args []string) error {
	module := args[0]
	if !appNamePattern.MatchString(module) {
		return fmt.Errorf("invalid app name %q: use letters, digits, '-', '_', '.' or '/'", module)
	}
	frontend, _ := cmd.Flags().GetString("frontend")
	switch frontend {
	case "fin", "react", "vue":
	default:
		return fmt.Errorf("unknown frontend %q (expected fin, react or vue)", frontend)
	}
	includeAuth, _ := cmd.Flags().GetBool("auth")
	noDeps, _ := cmd.Flags().GetBool("no-deps")
	localPath, _ := cmd.Flags().GetString("dolphin-path")

	dir := filepath.Base(filepath.FromSlash(module))
	if _, err := os.Stat(dir); err == nil {
		return fmt.Errorf("directory %q already exists", dir)
	}

	fmt.Printf("🐬 Creating %s (%s frontend)...\n", dir, frontend)
	if err := app.NewGenerator().CreateNewApp(dir, module, frontend, includeAuth); err != nil {
		return err
	}

	// Fresh, random secrets so the app is safe from the first run.
	values := map[string]string{}
	for _, key := range secretEnvKeys {
		secret, err := randomSecret(32)
		if err != nil {
			return err
		}
		values[key] = secret
	}
	env := "APP_ENV=development\n" + setEnvValues("", values, secretEnvKeys)
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(env), 0600); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(".env\n*.db\n/storage/\n/tmp/\n/node_modules/\n"), 0644); err != nil {
		return err
	}

	if !noDeps {
		if localPath != "" {
			abs, err := filepath.Abs(localPath)
			if err != nil {
				return err
			}
			if err := runIn(dir, "go", "mod", "edit",
				"-require", app.DolphinModule+"@v0.0.0",
				"-replace", app.DolphinModule+"="+abs); err != nil {
				return err
			}
		} else if err := runIn(dir, "go", "get", app.DolphinModule+"@"+dolphinVersion()); err != nil {
			return fmt.Errorf("fetching Dolphin failed (re-run with --no-deps to skip): %w", err)
		}
		if err := runIn(dir, "go", "mod", "tidy"); err != nil {
			return err
		}
	}

	fmt.Printf("\n✅ Created %s\n\n  cd %s\n  go run . serve\n\n", dir, dir)
	return nil
}

// dolphinVersion picks the Dolphin version a new app should depend on: the
// version this CLI was installed at, so the app matches the CLI's templates.
func dolphinVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "latest"
}

func runIn(dir, name string, args ...string) error {
	c := exec.Command(name, args...)
	c.Dir = dir
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	return c.Run()
}
