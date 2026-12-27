/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package db

import (
	"context"
	"slices"
	"testing"
)

func testDB(t *testing.T) *DB {
	t.Helper()

	cfg := SQLiteConfig{
		DBPath:      ":memory:",
		ForeignKeys: true,
	}

	database, err := Open(cfg)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		database.Close()
	})

	if err := RunMigrations(database, nil); err != nil {
		t.Fatal(err)
	}

	return database
}

// assertResourceTags checks that tags for given resource are as expected.
func assertResourceTags(
	t *testing.T,
	ctx context.Context,
	database *DB,
	path string,
	want []string,
) {
	t.Helper()

	got, err := database.GetTagsForResource(ctx, path)
	if err != nil {
		t.Fatalf("GetTagsForResource(%q): %v", path, err)
	}

	wantSorted := append([]string(nil), want...)
	slices.Sort(wantSorted)
	if !slices.Equal(got, wantSorted) {
		t.Fatalf("tags for %s = %v, want %v", path, got, wantSorted)
	}
}
