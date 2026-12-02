package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/mrhoseah/dolphin/internal/app"
	"github.com/mrhoseah/dolphin/internal/cache"
	"github.com/mrhoseah/dolphin/internal/database"
	"github.com/mrhoseah/dolphin/internal/storage"
	"github.com/spf13/cobra"
)

// fail prints an error and exits non-zero.
func fail(format string, a ...interface{}) {
	fmt.Fprintf(os.Stderr, "❌ "+format+"\n", a...)
	os.Exit(1)
}

// requireApp exits unless the current directory is a Dolphin app.
func requireApp(command string) {
	if appModule() == "" {
		fail("'%s' must be run inside a Dolphin app (a directory with go.mod and main.go; create one with 'dolphin new')", command)
	}
}

// runInApp runs `go run . <args>` in the current app directory.
func runInApp(args ...string) {
	if err := runIn(".", "go", append([]string{"run", "."}, args...)...); err != nil {
		os.Exit(1)
	}
}

// --- Generators ---

func makeSeeder(cmd *cobra.Command, args []string) {
	path, err := app.NewGenerator().CreateSeeder(args[0])
	if err != nil {
		fail("%v", err)
	}
	fmt.Printf("✅ Created %s\n   Run it with: dolphin db:seed\n", path)
}

func makeRequest(cmd *cobra.Command, args []string) {
	path, err := app.NewGenerator().CreateRequest(args[0])
	if err != nil {
		fail("%v", err)
	}
	fmt.Printf("✅ Created %s\n", path)
}

func makeStaticPage(cmd *cobra.Command, args []string) {
	path, url, err := app.NewGenerator().CreatePage(args[0])
	if err != nil {
		fail("%v", err)
	}
	view := strings.TrimPrefix(filepath.ToSlash(path), "views/")
	fmt.Printf("✅ Created %s\n\nServe it by adding this to bootstrap/routes.go:\n\n", path)
	fmt.Printf("\troutes.Get(%q, func(w http.ResponseWriter, req *http.Request) {\n", url)
	fmt.Printf("\t\tw.Header().Set(\"Content-Type\", \"text/html; charset=utf-8\")\n")
	fmt.Printf("\t\tif err := views.RenderToWriter(w, %q, nil); err != nil {\n", view)
	fmt.Printf("\t\t\thttp.Error(w, \"Internal Server Error\", http.StatusInternalServerError)\n\t\t}\n\t})\n")
}

func makeStaticTemplate(cmd *cobra.Command, args []string) {
	path, err := app.NewGenerator().CreatePartial(args[0])
	if err != nil {
		fail("%v", err)
	}
	fmt.Printf("✅ Created %s\n", path)
}

// --- Static pages ---

func staticList(cmd *cobra.Command, args []string) {
	found := false
	for _, dir := range []string{filepath.Join("views", "pages"), filepath.Join("views", "partials"), filepath.Join("views", "layouts")} {
		_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(path, ".html") {
				fmt.Println(filepath.ToSlash(path))
				found = true
			}
			return nil
		})
	}
	if !found {
		fmt.Println("No views found under views/. Create one with: dolphin make:page <Name>")
	}
}

func staticServe(cmd *cobra.Command, args []string) {
	port, _ := cmd.Flags().GetInt("port")
	dir, _ := cmd.Flags().GetString("dir")
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		fail("directory %q does not exist", dir)
	}
	addr := fmt.Sprintf("localhost:%d", port)
	fmt.Printf("🌐 Serving %s at http://%s (Ctrl+C to stop)\n", dir, addr)
	if err := http.ListenAndServe(addr, http.FileServer(http.Dir(dir))); err != nil {
		fail("%v", err)
	}
}

// --- App-delegated commands ---

func routeList(cmd *cobra.Command, args []string) {
	requireApp("route:list")
	runInApp("routes")
}

func dbSeed(cmd *cobra.Command, args []string) {
	requireApp("db:seed")
	class, _ := cmd.Flags().GetString("class")
	if class != "" {
		runInApp("db:seed", "--class", class)
		return
	}
	runInApp("db:seed")
}

// --- Database ---

func dbWipe(cmd *cobra.Command, args []string) {
	force, _ := cmd.Flags().GetBool("force")
	if !force {
		fmt.Printf("⚠️  This will DROP ALL TABLES in %s database %q. Are you sure? (y/N): ", cfg.Database.Driver, cfg.Database.Database)
		answer, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		if a := strings.TrimSpace(answer); a != "y" && a != "Y" {
			fmt.Println("Operation cancelled.")
			return
		}
	}

	db, err := database.New(&cfg.Database)
	if err != nil {
		fail("failed to connect to database: %v", err)
	}
	gdb := db.GetDB()
	tables, err := gdb.Migrator().GetTables()
	if err != nil {
		fail("failed to list tables: %v", err)
	}
	if cfg.Database.Driver == "mysql" {
		gdb.Exec("SET FOREIGN_KEY_CHECKS = 0")
		defer gdb.Exec("SET FOREIGN_KEY_CHECKS = 1")
	}
	dropped := 0
	for _, t := range tables {
		if strings.HasPrefix(t, "sqlite_") {
			continue // internal SQLite tables cannot be dropped
		}
		stmt := "DROP TABLE IF EXISTS " + gdb.Statement.Quote(t)
		if cfg.Database.Driver == "postgres" {
			stmt += " CASCADE"
		}
		if err := gdb.Exec(stmt).Error; err != nil {
			fail("failed to drop table %s: %v", t, err)
		}
		dropped++
	}
	fmt.Printf("✅ Dropped %d table(s)\n", dropped)
}

// --- Storage (local disk, rooted at storage/app) ---

const storageRoot = "storage/app"

// storagePath resolves a storage-relative path, refusing paths that would
// escape the storage root (e.g. "../../.env").
func storagePath(rel string) (string, error) {
	// Cleaning an absolute path collapses any leading "..", so the result
	// always stays under the root; the Abs check below is a second guard.
	clean := path.Clean("/" + filepath.ToSlash(rel))
	full := filepath.Join(storageRoot, clean)
	root, _ := filepath.Abs(storageRoot)
	abs, _ := filepath.Abs(full)
	if abs != root && !strings.HasPrefix(abs, root+string(filepath.Separator)) {
		return "", fmt.Errorf("path %q escapes the storage directory", rel)
	}
	return strings.TrimPrefix(clean, "/"), nil
}

func storageDriver() *storage.LocalDriver {
	return storage.NewLocalDriver(storageRoot, "/storage")
}

func storageList(cmd *cobra.Command, args []string) {
	prefix := ""
	if len(args) > 0 {
		p, err := storagePath(args[0])
		if err != nil {
			fail("%v", err)
		}
		prefix = p
	}
	files, err := storageDriver().List(prefix)
	if errors.Is(err, os.ErrNotExist) {
		fmt.Printf("(empty: %s does not exist)\n", filepath.ToSlash(filepath.Join(storageRoot, prefix)))
		return
	}
	if err != nil {
		fail("%v", err)
	}
	for _, f := range files {
		if f.IsDir {
			continue
		}
		fmt.Printf("%10d  %s  %s\n", f.Size, f.ModTime.Format("2006-01-02 15:04"), filepath.ToSlash(f.Path))
	}
}

func storagePut(cmd *cobra.Command, args []string) {
	dest, err := storagePath(args[1])
	if err != nil {
		fail("%v", err)
	}
	src, err := os.Open(args[0])
	if err != nil {
		fail("%v", err)
	}
	defer src.Close()
	if err := storageDriver().Put(dest, src); err != nil {
		fail("%v", err)
	}
	fmt.Printf("✅ Stored %s → %s\n", args[0], filepath.ToSlash(filepath.Join(storageRoot, dest)))
}

func storageGet(cmd *cobra.Command, args []string) {
	srcPath, err := storagePath(args[0])
	if err != nil {
		fail("%v", err)
	}
	src, err := storageDriver().Get(srcPath)
	if err != nil {
		fail("%v", err)
	}
	defer src.Close()
	if dir := filepath.Dir(args[1]); dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			fail("%v", err)
		}
	}
	dst, err := os.Create(args[1])
	if err != nil {
		fail("%v", err)
	}
	defer dst.Close()
	if _, err := io.Copy(dst, src); err != nil {
		fail("%v", err)
	}
	fmt.Printf("✅ Saved %s → %s\n", srcPath, args[1])
}

// --- Cache (Redis only: the memory cache lives inside the app process) ---

func redisCache() *cache.RedisCache {
	if cfg.Cache.Driver != "redis" {
		fail("the %q cache driver keeps data inside the running app, so the CLI cannot reach it (cache commands need cache.driver: redis)", cfg.Cache.Driver)
	}
	return cache.NewRedisCache(cfg.Cache.Host, cfg.Cache.Port, cfg.Cache.DB)
}

func cacheCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 5*time.Second)
}

func cacheClear(cmd *cobra.Command, args []string) {
	c := redisCache()
	ctx, cancel := cacheCtx()
	defer cancel()
	if err := c.Flush(ctx); err != nil {
		fail("failed to clear cache: %v", err)
	}
	fmt.Println("✅ Cache cleared")
}

func cacheGet(cmd *cobra.Command, args []string) {
	c := redisCache()
	ctx, cancel := cacheCtx()
	defer cancel()
	val, err := c.Get(ctx, args[0])
	if err != nil {
		fail("key %q: %v", args[0], err)
	}
	fmt.Println(val)
}

func cachePut(cmd *cobra.Command, args []string) {
	ttl, _ := cmd.Flags().GetDuration("ttl")
	c := redisCache()
	ctx, cancel := cacheCtx()
	defer cancel()
	if err := c.Set(ctx, args[0], args[1], ttl); err != nil {
		fail("failed to store %q: %v", args[0], err)
	}
	fmt.Printf("✅ Stored %q\n", args[0])
}
