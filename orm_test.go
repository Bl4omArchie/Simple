package simple

import (
	"os"
    "context"
    "testing"
	"path/filepath"

    "gorm.io/gorm"
	"gorm.io/driver/sqlite"
)

type User struct {
    ID   int
    Name string
}

type Config struct {
	DbName string	`env:"POSTGRES_DB"`
	DbUser string	`env:"POSTGRES_USER"`
	DbPass string	`env:"POSTGRES_PASSWORD"`
	Port string		`env:"POSTGRES_PORT"`
}

func TestBasicOperationOnSqlite(t *testing.T) {
    gormDB, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
    if err != nil {
        t.Fatalf("failed to open gorm db: %v", err)
    }
	gormDB.AutoMigrate(&User{})

	alice := User{ID: 1, Name: "Alice"}
	bob := User{ID: 2, Name: "Bob"}

	gormDB.Create(&alice)
	gormDB.Create(&bob)

    ctx := context.Background()
	// ===== Get Alice =====
    user, err := GetRowBy[User](ctx, gormDB, "ID", 1)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if user.Name != "Alice" {
        t.Errorf("expected Alice, got %s", user.Name)
    }
	// ==========


	// Count rows
	count, err := CountRows[User](ctx, gormDB)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected 2, got : %v", err)
	}
	// ==========


	// Delete Alice
	if err = DeleteRowBy[User](ctx, gormDB, "name", "Alice"); err !=  nil {
		t.Fatalf("couldn't delete user Alice : %v", err)
	}
	// ==========


	// Rename Bob into MegaBob
	if err = UpdateRowBy[User](ctx, gormDB, "name", "Bob", "name", "MegaBob"); err !=  nil {
		t.Fatalf("couldn't rename user Bob : %v", err)
	}

	user, err = GetRowBy[User](ctx, gormDB, "name", "MegaBob")
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if user.Name != "MegaBob" {
        t.Errorf("expected MegaBob, got %s", user.Name)
    }
	// ==========
}

func TestOpenPostgresFromEnv(t *testing.T) {
    dir := t.TempDir()

    path := filepath.Join(dir, ".env")
    err := os.WriteFile(path, []byte("POSTGRES_DB=oto_storage\nPOSTGRES_USER=oto_admin\nPOSTGRES_PASSWORD=1234\nPOSTGRES_PORT=5432"), 0o600)
    if err != nil {
        t.Fatalf("failed to write file : %v", err)
    }

	cfg, err := GetEnv[Config](path)
	if err != nil {
		t.Fatalf("failed to get .env file : %v", err)
	}

    gormDB, err := OpenDatabase(GetPostgres("localhost", cfg.DbUser, cfg.DbPass, cfg.DbName, "5432"))
    if err != nil {
        t.Fatalf("failed to open gorm db: %v", err)
    }
	gormDB.AutoMigrate(&User{})

    if err != nil {
        t.Fatalf("failed to open gorm db: %v", err)
    }
	gormDB.AutoMigrate(&User{})

}
