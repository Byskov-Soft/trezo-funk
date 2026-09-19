package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// WithTenantFileLock runs fn inside a transaction that holds an advisory lock
// for tenantID so concurrent persists cannot skip quota eviction.
func (db *DB) WithTenantFileLock(ctx context.Context, tenantID string, fn func(tx pgx.Tx) error) error {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1)::bigint)`, tenantID); err != nil {
		return fmt.Errorf("failed to lock tenant files: %w", err)
	}
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit user file transaction: %w", err)
	}
	return nil
}

// InsertUserFile inserts a row and returns its id.
func InsertUserFile(ctx context.Context, tx pgx.Tx, tenantID, description, filePath string, sizeBytes int64) (int, error) {
	var id int
	err := tx.QueryRow(ctx,
		`INSERT INTO user_file (tenant_id, description, file_path, size_bytes)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id`,
		tenantID, description, filePath, sizeBytes).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("failed to insert user file: %w", err)
	}
	return id, nil
}

// UpdateUserFilePath sets file_path for a stored file.
func UpdateUserFilePath(ctx context.Context, tx pgx.Tx, id int, filePath string) error {
	tag, err := tx.Exec(ctx, `UPDATE user_file SET file_path = $1 WHERE id = $2`, filePath, id)
	if err != nil {
		return fmt.Errorf("failed to update user file path: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("user file not found: %d", id)
	}
	return nil
}

// ListUserFilesByTenantTx returns tenant files oldest first.
func ListUserFilesByTenantTx(ctx context.Context, tx pgx.Tx, tenantID string) ([]UserFile, error) {
	return scanUserFiles(ctx, tx, tenantID)
}

// DeleteUserFileTx deletes a user_file row by id.
func DeleteUserFileTx(ctx context.Context, tx pgx.Tx, id int) error {
	_, err := tx.Exec(ctx, `DELETE FROM user_file WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("failed to delete user file: %w", err)
	}
	return nil
}

// ListUserFilesByTenant returns tenant files oldest first.
func (db *DB) ListUserFilesByTenant(ctx context.Context, tenantID string) ([]UserFile, error) {
	return scanUserFiles(ctx, db.Pool, tenantID)
}

// ListAllUserFiles returns every stored file, oldest first.
func (db *DB) ListAllUserFiles(ctx context.Context) ([]UserFile, error) {
	rows, err := db.Pool.Query(ctx,
		`SELECT id, created_at, tenant_id, description, file_path, size_bytes FROM user_file ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("failed to list user files: %w", err)
	}
	defer rows.Close()
	return collectUserFiles(rows)
}

// GetUserFileByID returns a stored file or nil if it does not exist.
func (db *DB) GetUserFileByID(ctx context.Context, id int) (*UserFile, error) {
	var f UserFile
	err := db.Pool.QueryRow(ctx,
		`SELECT id, tenant_id, description, file_path FROM user_file WHERE id = $1`,
		id).Scan(&f.ID, &f.TenantID, &f.Description, &f.FilePath)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user file: %w", err)
	}
	return &f, nil
}

// ListUserFilePaths returns all registered file paths (scheduler skip list).
func (db *DB) ListUserFilePaths(ctx context.Context) ([]string, error) {
	rows, err := db.Pool.Query(ctx, `SELECT file_path FROM user_file`)
	if err != nil {
		return nil, fmt.Errorf("failed to list user file paths: %w", err)
	}
	defer rows.Close()

	paths := []string{}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, fmt.Errorf("failed to scan user file path: %w", err)
		}
		paths = append(paths, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate user file paths: %w", err)
	}
	return paths, nil
}

type userFileQuerier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func scanUserFiles(ctx context.Context, q userFileQuerier, tenantID string) ([]UserFile, error) {
	rows, err := q.Query(ctx,
		`SELECT id, created_at, tenant_id, description, file_path, size_bytes
		 FROM user_file
		 WHERE tenant_id = $1
		 ORDER BY id`,
		tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to list user files: %w", err)
	}
	defer rows.Close()
	return collectUserFiles(rows)
}

func collectUserFiles(rows pgx.Rows) ([]UserFile, error) {
	files := []UserFile{}
	for rows.Next() {
		var f UserFile
		if err := rows.Scan(&f.ID, &f.CreatedAt, &f.TenantID, &f.Description, &f.FilePath, &f.SizeBytes); err != nil {
			return nil, fmt.Errorf("failed to scan user file: %w", err)
		}
		files = append(files, f)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate user files: %w", err)
	}
	return files, nil
}
