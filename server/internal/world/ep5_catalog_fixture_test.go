package world

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

// Only tests that assert the archived EP5 definitions reinstall them into
// the isolated world test database. The gameplay code has no ID blacklist.
func loadEP5CatalogFixture(t *testing.T) *db.Defs {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	dir := filepath.Join(filepath.Dir(file), "..", "db")
	read := func(name string) string {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	pool, err := db.Pool(db.GameDefs)
	if err != nil {
		t.Fatal(err)
	}
	defs := db.MustDefs()
	if _, err := pool.Exec(read("ep5_test_skills.sql")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(read("retire_ep5_test_skills.sql")); err != nil {
			t.Error(err)
		}
	})
	loaded, err := db.ReloadDefsForTest()
	if err != nil {
		t.Fatal(err)
	}
	defs.Skills = loaded.Skills
	db.SetDefsForTest(defs)
	return defs
}
