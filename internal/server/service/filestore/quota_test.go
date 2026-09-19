package filestore

import (
	"testing"

	"trezo-funk/internal/config"
)

func TestUnitValidateShortName(t *testing.T) {
	if err := ValidateShortName("ok_Name-1"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if err := ValidateShortName(""); err != ErrInvalidShortName {
		t.Errorf("expected ErrInvalidShortName for empty, got %v", err)
	}
	if err := ValidateShortName("has space"); err != ErrInvalidShortName {
		t.Errorf("expected ErrInvalidShortName for space, got %v", err)
	}
	if err := ValidateShortName("bad/name"); err != ErrInvalidShortName {
		t.Errorf("expected ErrInvalidShortName for slash, got %v", err)
	}
	long := make([]byte, maxShortNameLen+1)
	for i := range long {
		long[i] = 'a'
	}
	if err := ValidateShortName(string(long)); err != ErrInvalidShortName {
		t.Errorf("expected ErrInvalidShortName for long name, got %v", err)
	}
}

func TestUnitSanitizeTenant(t *testing.T) {
	if got := SanitizeTenant(""); got != "_" {
		t.Errorf("empty tenant: got %q", got)
	}
	if got := SanitizeTenant("user123"); got != "user123" {
		t.Errorf("got %q", got)
	}
	if got := SanitizeTenant("../etc"); got != "___etc" {
		t.Errorf("got %q", got)
	}
}

func TestUnitFileName(t *testing.T) {
	got := FileName("user123", 7, "report")
	if got != "user123_7_report" {
		t.Errorf("got %q", got)
	}
}

func TestUnitSelectEvictions_UnderCapKeepsAll(t *testing.T) {
	files := []sizedFile{
		{ID: 1, Size: 3},
		{ID: 2, Size: 3},
	}
	got := SelectEvictions(files, 2, 10)
	if len(got) != 0 {
		t.Errorf("expected no evictions, got %v", got)
	}
}

func TestUnitSelectEvictions_OverdraftAllowed(t *testing.T) {
	// 8 + 3 = 11, hard cap 12 → keep both
	files := []sizedFile{
		{ID: 1, Size: 8},
		{ID: 2, Size: 3},
	}
	got := SelectEvictions(files, 2, 12)
	if len(got) != 0 {
		t.Errorf("expected no evictions within grace, got %v", got)
	}
}

func TestUnitSelectEvictions_EvictsOldestOverHardCap(t *testing.T) {
	files := []sizedFile{
		{ID: 1, Size: 8},
		{ID: 2, Size: 6},
		{ID: 3, Size: 5},
	}
	got := SelectEvictions(files, 3, 12)
	if len(got) != 1 || got[0] != 1 {
		t.Errorf("expected evict [1], got %v", got)
	}
}

func TestUnitSelectEvictions_DoesNotEvictNewFile(t *testing.T) {
	files := []sizedFile{
		{ID: 1, Size: 4},
		{ID: 2, Size: 10},
	}
	got := SelectEvictions(files, 2, 12)
	if len(got) != 1 || got[0] != 1 {
		t.Errorf("expected evict oldest [1], got %v", got)
	}
}

func TestUnitPersist_RejectsFileOverHardCap(t *testing.T) {
	s := New(nil, &config.Config{
		Server: config.ServerConfig{UserUploadMB: 1, UploadGraceMB: 0, FilesDir: t.TempDir()},
	})
	_, err := s.Persist(t.Context(), "t", "desc", "name", make([]byte, 1024*1024+1))
	if err != ErrQuotaExceeded {
		t.Errorf("expected ErrQuotaExceeded, got %v", err)
	}
}

func TestUnitPersist_RejectsInvalidShortName(t *testing.T) {
	s := New(nil, &config.Config{
		Server: config.ServerConfig{UserUploadMB: 10, UploadGraceMB: 2, FilesDir: t.TempDir()},
	})
	_, err := s.Persist(t.Context(), "t", "desc", "bad name", []byte("x"))
	if err != ErrInvalidShortName {
		t.Errorf("expected ErrInvalidShortName, got %v", err)
	}
}

func TestUnitPersist_RequiresDescription(t *testing.T) {
	s := New(nil, &config.Config{
		Server: config.ServerConfig{UserUploadMB: 10, UploadGraceMB: 2, FilesDir: t.TempDir()},
	})
	_, err := s.Persist(t.Context(), "t", "  ", "name", []byte("x"))
	if err != ErrDescriptionRequired {
		t.Errorf("expected ErrDescriptionRequired, got %v", err)
	}
}
