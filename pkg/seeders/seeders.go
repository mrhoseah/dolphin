// Package seeders is the public API for database seeders.
//
// A seeder registers itself from an init function, and `dolphin db:seed`
// (which runs the app's own `db:seed` command) runs every registered seeder
// once, in dependency order:
//
//	type UserSeeder struct{}
//
//	func init() { seeders.Register(UserSeeder{}) }
//
//	func (UserSeeder) GetName() string           { return "users" }
//	func (UserSeeder) GetDependencies() []string { return nil }
//	func (UserSeeder) Run(db *gorm.DB) error     { return db.Create(&models.User{Name: "Ada"}).Error }
package seeders

import (
	"fmt"
	"sync"

	"github.com/mrhoseah/dolphin/internal/seeders"
	"gorm.io/gorm"
)

// Seeder populates the database. Each seeder runs at most once per database;
// completed seeders are recorded in the "seeders" table.
type Seeder = seeders.Seeder

var (
	mu       sync.Mutex
	registry []Seeder
)

// Register adds a seeder to the set run by RunAll. Call it from init().
func Register(s Seeder) {
	mu.Lock()
	defer mu.Unlock()
	registry = append(registry, s)
}

// Registered returns the names of all registered seeders.
func Registered() []string {
	mu.Lock()
	defer mu.Unlock()
	names := make([]string, len(registry))
	for i, s := range registry {
		names[i] = s.GetName()
	}
	return names
}

// RunAll runs every registered seeder that has not run yet, dependencies
// first. If only is non-empty, just that seeder (and its dependencies) runs.
func RunAll(db *gorm.DB, only string) error {
	mu.Lock()
	m := seeders.NewSeederManager(db)
	for _, s := range registry {
		m.Register(s)
	}
	n := len(registry)
	mu.Unlock()

	if only != "" {
		return m.Run(only)
	}
	if n == 0 {
		return fmt.Errorf("no seeders registered (create one with: dolphin make:seeder <Name>)")
	}
	return m.RunAll()
}
