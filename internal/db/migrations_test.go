/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package db

import (
	"context"
	"testing"

	"github.com/pressly/goose/v3"
)

const dir = "migrations"

const (
	v1InitialSchema = 20261124174537
	v2AddTagsTable  = 20261226082013
)

func setupDBAtVersion(t *testing.T, targetVersion int64) *DB {
	t.Helper()

	cfg := SQLiteConfig{
		DBPath:      ":memory:",
		ForeignKeys: true,
	}

	database, err := Open(cfg)
	if err != nil {
		t.Fatal(err)
	}

	goose.SetBaseFS(embedMigrations)
	if err := goose.SetDialect("sqlite3"); err != nil {
		t.Fatalf("failed to set goose dialect: %v", err)
	}

	if targetVersion > 0 {
		if err := goose.UpTo(database.DB, dir, targetVersion); err != nil {
			t.Fatalf("migrate up to v%d: %v", targetVersion, err)
		}
	} else {
		if err := goose.Up(database.DB, dir); err != nil {
			t.Fatalf("migrate up: %v", err)
		}
	}

	return database
}

func TestMigration__AddTags(t *testing.T) {
	ctx := context.Background()
	database := setupDBAtVersion(t, v1InitialSchema)

	if _, err := database.ExecContext(
		ctx,
		`INSERT INTO resources (id, path, is_dir)
		VALUES
			(1, '/math/Silverman.pdf', 0),
			(2, '/math/Boston_Paper.pdf', 0);`,
	); err != nil {
		t.Fatalf("seed v1 resources: %v", err)
	}

	if _, err := database.ExecContext(
		ctx,
		`INSERT INTO resource_tags (resource_id, tag)
		VALUES
			(1, 'Type/Textbook'),
			(1, 'math/number_theory/elliptic_curves'),
			(2, 'math/number_theory/elliptic_curves');`,
	); err != nil {
		t.Fatalf("seed v1 resource_tags: %v", err)
	}

	if err := goose.UpTo(database.DB, dir, v2AddTagsTable); err != nil {
		t.Fatalf("migrate up to v2: %v", err)
	}

	res, err := database.FindResources(ctx, []string{"elliptic_curves"})
	if err != nil {
		t.Fatalf("find resources: %v", err)
	}
	if len(res) != 2 {
		t.Fatalf("expected 2 resources, got %d", len(res))
	}

	tags, err := database.GetTagsForResource(ctx, "/math/Silverman.pdf")
	if err != nil {
		t.Fatalf("get tags for resource: %v", err)
	}
	if len(tags) != 2 {
		t.Fatalf("expected 2 tags for Silverman.pdf, got %d: %v", len(tags), tags)
	}

	counts, err := database.GetTagCounts(ctx, "")
	if err != nil {
		t.Fatalf("get tag counts: %v", err)
	}
	if len(counts) != 2 {
		t.Fatalf("expected 2 unique tags, got %d", len(counts))
	}

}
