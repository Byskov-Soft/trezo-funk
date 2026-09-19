package filestore

import (
	"errors"
	"strconv"
	"strings"
)

var (
	ErrQuotaExceeded       = errors.New("file exceeds storage quota")
	ErrInvalidShortName    = errors.New("invalid short_name")
	ErrDescriptionRequired = errors.New("description is required")
	ErrTenantRequired      = errors.New("tenant_id is required")
)

const maxShortNameLen = 64

// ValidateShortName allows A-Z a-z 0-9 _ - up to 64 chars.
func ValidateShortName(name string) error {
	if name == "" || len(name) > maxShortNameLen {
		return ErrInvalidShortName
	}
	for _, r := range name {
		if !validNameRune(r) {
			return ErrInvalidShortName
		}
	}
	return nil
}

func validNameRune(r rune) bool {
	switch {
	case r >= 'A' && r <= 'Z':
		return true
	case r >= 'a' && r <= 'z':
		return true
	case r >= '0' && r <= '9':
		return true
	case r == '_' || r == '-':
		return true
	default:
		return false
	}
}

// SanitizeTenant maps tenant IDs to a filesystem-safe prefix.
func SanitizeTenant(tenantID string) string {
	if tenantID == "" {
		return "_"
	}
	var b strings.Builder
	b.Grow(len(tenantID))
	for _, r := range tenantID {
		if validNameRune(r) {
			b.WriteRune(r)
			continue
		}
		b.WriteByte('_')
	}
	return b.String()
}

// FileName is {safeTenant}_{id}_{shortName}.
func FileName(tenantID string, id int, shortName string) string {
	return SanitizeTenant(tenantID) + "_" + strconv.Itoa(id) + "_" + shortName
}

type sizedFile struct {
	ID   int
	Size int64
}

// SelectEvictions returns oldest file IDs (excluding newID) to delete until total <= hardCap.
// files must be oldest-first.
func SelectEvictions(files []sizedFile, newID int, hardCap int64) []int {
	var total int64
	for _, f := range files {
		total += f.Size
	}
	evict := []int{}
	for _, f := range files {
		if total <= hardCap {
			break
		}
		if f.ID == newID {
			continue
		}
		evict = append(evict, f.ID)
		total -= f.Size
	}
	return evict
}
