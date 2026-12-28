/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package db

import (
	"database/sql"
	"embed"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var embedMigrations embed.FS

// RunMigrations applies pending database migrations.
func RunMigrations(db *DB, logger *log.Logger) error {
	goose.SetBaseFS(embedMigrations)
	if logger != nil {
		goose.SetLogger(logger)
	}

	if err := goose.SetDialect("sqlite3"); err != nil {
		return fmt.Errorf("failed to set goose dialect: %v", err)
	}

	if err := backupIfMigrationPending(db.DB, logger); err != nil {
		return fmt.Errorf("pre-migration backup failed: %v", err)
	}

	if err := goose.Up(db.DB, "migrations"); err != nil {
		return fmt.Errorf("migration failed: %v", err)
	}
	return nil

}

func backupIfMigrationPending(sqlDB *sql.DB, logger *log.Logger) error {
	currentVersion, err := goose.EnsureDBVersion(sqlDB)
	if err != nil || currentVersion == 0 {
		return err
	}

	migrations, err := goose.CollectMigrations("migrations", 0, goose.MaxVersion)
	if err != nil || len(migrations) == 0 {
		return err
	}

	if currentVersion >= migrations[len(migrations)-1].Version {
		return nil
	}

	var seq int
	var name, dbPath string
	if err := sqlDB.QueryRow("PRAGMA database_list;").
		Scan(&seq, &name, &dbPath); err != nil {
		return err
	}
	if dbPath == "" {
		return nil
	}

	bakPath := fmt.Sprintf("%s.v%d.bak", dbPath, currentVersion)
	_ = os.Remove(bakPath)

	escaped := strings.ReplaceAll(bakPath, "'", "''")
	if _, err := sqlDB.Exec(fmt.Sprintf("VACUUM INTO '%s';", escaped)); err != nil {
		return err
	}

	if logger != nil {
		logger.Printf("backed up database to %s before migration", bakPath)
	}
	return nil
}
