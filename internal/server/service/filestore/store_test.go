package filestore

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"trezo-funk/internal/config"
	"trezo-funk/internal/database"
)

func testDBConfig(t *testing.T) config.DatabaseConfig {
	t.Helper()
	host := os.Getenv("FUNK_DB_HOST")
	if host == "" {
		host = "localhost"
	}
	user := os.Getenv("FUNK_DB_USER")
	if user == "" {
		user = "test_user"
	}
	password := os.Getenv("FUNK_DB_PASSWORD")
	if password == "" {
		password = "test_password"
	}
	name := os.Getenv("FUNK_DB_NAME")
	if name == "" {
		name = "test_db"
	}
	return config.DatabaseConfig{
		Host:        host,
		Port:        5555,
		User:        user,
		Password:    password,
		Database:    name,
		MaxConns:    10,
		MinConns:    2,
		MaxIdleTime: 10 * time.Minute,
	}
}

func TestIntPersist_EvictsOldestOverHardCap(t *testing.T) {
	ctx := t.Context()
	db, err := database.ConnectAndInitializeSchema(ctx, testDBConfig(t))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer db.Close()

	dir := t.TempDir()
	cfg := &config.Config{
		Server: config.ServerConfig{
			FilesDir:      dir,
			UserUploadMB:  1,
			UploadGraceMB: 0, // 1MiB hard cap
		},
	}
	store := New(db, cfg)
	tenant := "tenant-evict"

	first, err := store.Persist(ctx, tenant, "first", "a", make([]byte, 600*1024))
	if err != nil {
		t.Fatalf("first persist: %v", err)
	}

	second, err := store.Persist(ctx, tenant, "second", "b", make([]byte, 600*1024))
	if err != nil {
		t.Fatalf("second persist: %v", err)
	}

	if _, err := os.Stat(first.FilePath); !os.IsNotExist(err) {
		t.Error("expected oldest file to be evicted from disk")
	}
	if _, err := os.Stat(second.FilePath); err != nil {
		t.Errorf("expected new file to remain: %v", err)
	}

	files, err := db.ListUserFilesByTenant(ctx, tenant)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(files) != 1 || files[0].ID != second.ID {
		t.Errorf("expected only second file, got %+v", files)
	}
}

func TestIntPersist_AllowsOverdraftWithoutEviction(t *testing.T) {
	ctx := t.Context()
	db, err := database.ConnectAndInitializeSchema(ctx, testDBConfig(t))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer db.Close()

	dir := t.TempDir()
	cfg := &config.Config{
		Server: config.ServerConfig{
			FilesDir:      dir,
			UserUploadMB:  1,
			UploadGraceMB: 1, // 2MiB hard cap
		},
	}
	store := New(db, cfg)
	tenant := "tenant-grace"

	first, err := store.Persist(ctx, tenant, "first", "a", make([]byte, 900*1024))
	if err != nil {
		t.Fatalf("first persist: %v", err)
	}
	second, err := store.Persist(ctx, tenant, "second", "b", make([]byte, 900*1024))
	if err != nil {
		t.Fatalf("second persist: %v", err)
	}

	if _, err := os.Stat(first.FilePath); err != nil {
		t.Errorf("expected first file kept under grace: %v", err)
	}
	if _, err := os.Stat(second.FilePath); err != nil {
		t.Errorf("expected second file kept: %v", err)
	}

	files, err := db.ListUserFilesByTenant(ctx, tenant)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(files) != 2 {
		t.Errorf("expected 2 files, got %d", len(files))
	}
}

func TestIntPersist_FilenameIncludesTenantAndID(t *testing.T) {
	ctx := t.Context()
	db, err := database.ConnectAndInitializeSchema(ctx, testDBConfig(t))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer db.Close()

	dir := t.TempDir()
	store := New(db, &config.Config{
		Server: config.ServerConfig{FilesDir: dir, UserUploadMB: 10, UploadGraceMB: 2},
	})
	got, err := store.Persist(ctx, "user123", "Monthly report", "report", []byte("hello"))
	if err != nil {
		t.Fatalf("persist: %v", err)
	}
	wantName := FileName("user123", got.ID, "report")
	if got.Filename != wantName {
		t.Errorf("filename %q, want %q", got.Filename, wantName)
	}
	if filepath.Base(got.FilePath) != wantName {
		t.Errorf("path base %q, want %q", filepath.Base(got.FilePath), wantName)
	}
	body, err := os.ReadFile(got.FilePath)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(body) != "hello" {
		t.Errorf("content %q", body)
	}
	files, err := db.ListUserFilesByTenant(ctx, "user123")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(files) != 1 || files[0].SizeBytes != 5 {
		t.Errorf("stored size %+v, want 5", files)
	}
}
