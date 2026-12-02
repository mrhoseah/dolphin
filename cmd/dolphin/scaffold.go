package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/mrhoseah/dolphin/internal/app"
	"github.com/mrhoseah/dolphin/internal/cli"
	"github.com/mrhoseah/dolphin/internal/storage"
	"github.com/spf13/cobra"
)

// scaffoldCmds returns generator commands that operate on an existing app.
func scaffoldCmds() []*cobra.Command {
	makeAuth := &cobra.Command{
		Use:   "make:auth",
		Short: "Generate authentication views and pages",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.NewGenerator().CreateAuth(); err != nil {
				return fmt.Errorf("failed to create auth scaffolding: %w", err)
			}
			fmt.Println("✅ Authentication views and pages created")
			return nil
		},
	}

	makeShadcn := &cobra.Command{
		Use:   "make:shadcn",
		Short: "Set up shadcn/ui in a React-based Dolphin app",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if !isReactApp() {
				return fmt.Errorf("shadcn/ui needs a React app (create one with 'dolphin new <name> --frontend react')")
			}
			if err := app.NewGenerator().CreateShadcnUI(); err != nil {
				return fmt.Errorf("failed to set up shadcn/ui: %w", err)
			}
			fmt.Println("✅ shadcn/ui configured. Next: npm install clsx tailwind-merge tailwindcss-animate")
			return nil
		},
	}

	storageLink := &cobra.Command{
		Use:   "storage:link",
		Short: "Link public/storage to storage/app/public",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := storage.CreateSymlink("public", "storage"); err != nil {
				return fmt.Errorf("failed to create storage symlink: %w", err)
			}
			fmt.Println("✅ public/storage → storage/app/public")
			return nil
		},
	}

	makeClient := &cobra.Command{
		Use:   "make:client <go|typescript>",
		Short: "Generate a typed API client from an OpenAPI spec",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			language := args[0]
			if language != "go" && language != "typescript" {
				return fmt.Errorf("language must be 'go' or 'typescript'")
			}
			spec, _ := cmd.Flags().GetString("spec")
			out, _ := cmd.Flags().GetString("output")
			return cli.GenerateClientCommand(spec, out, language)
		},
	}
	makeClient.Flags().StringP("spec", "s", "swagger.json", "OpenAPI spec file path")
	makeClient.Flags().StringP("output", "o", "generated", "Output directory")

	return []*cobra.Command{makeAuth, makeShadcn, storageLink, makeClient}
}

// appModule returns the module path of the Go app in the current directory,
// or "" when the directory is not a Dolphin application (e.g. it is the
// framework repository itself, or has no main package).
func appModule() string {
	if _, err := os.Stat("main.go"); err != nil {
		return ""
	}
	mod, err := os.ReadFile("go.mod")
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(mod), "\n") {
		if f := strings.Fields(line); len(f) == 2 && f[0] == "module" {
			if f[1] == app.DolphinModule {
				return ""
			}
			return f[1]
		}
	}
	return ""
}

// runAppServe runs `go run . serve` for the app in the current directory.
// --host/--port are forwarded only when given explicitly, so the app's own
// configuration wins otherwise.
func runAppServe(cmd *cobra.Command) error {
	fmt.Println("🐬 Running application server (go run . serve)...")
	c := exec.Command("go", "run", ".", "serve")
	c.Env = os.Environ()
	if cmd.Flags().Changed("host") {
		host, _ := cmd.Flags().GetString("host")
		c.Env = append(c.Env, "SERVER_HOST="+host)
	}
	if cmd.Flags().Changed("port") {
		port, _ := cmd.Flags().GetInt("port")
		c.Env = append(c.Env, fmt.Sprintf("SERVER_PORT=%d", port))
	}
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	return c.Run()
}

func isReactApp() bool {
	if _, err := os.Stat("tsconfig.json"); err == nil {
		return true
	}
	pkg, err := os.ReadFile("package.json")
	return err == nil && strings.Contains(string(pkg), `"react"`)
}

// needsConfig reports whether a command reads the app configuration.
// Generators, app-delegating commands and key:generate do not.
func needsConfig(cmd *cobra.Command) bool {
	name := cmd.Name()
	if strings.HasPrefix(name, "make:") {
		return false
	}
	switch name {
	case "new", "key:generate", "storage:link", "route:list", "db:seed",
		"update", "help", "completion", "list", "put", "get":
		// storage list/put/get use the fixed storage/app root.
		return cmd.Parent() != nil && cmd.Parent().Name() == "cache"
	case "serve":
		return appModule() == "" // inside an app, the app loads its own config
	}
	return true
}
