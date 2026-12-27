/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/shsiddhant/kothay/internal/utils"
)

type Resource struct {
	ID        int64
	Path      string
	IsDir     bool
	CreatedAt time.Time
}

type ResourceTag struct {
	ResourceID int64
	Tag        string
}

type ResourceInput struct {
	Path  string
	IsDir bool
}

type TagResult struct {
	ResourcesTagged int
	TagsAdded       int
	TagsCreated     int
}

type UntagResult struct {
	ResourcesRemoved int
	TagsRemoved      int
}

type TagCount struct {
	Count int
	Tag   string
}

type RenameTagResult struct {
	Old string
	New string
}

// TagResources upserts resources and tags them with provided tags after
// normalizing them.
func (db *DB) TagResources(
	ctx context.Context,
	items []ResourceInput,
	rawTags []string,
) (TagResult, error) {
	var result TagResult

	if len(items) == 0 || len(rawTags) == 0 {
		return result, nil
	}

	tags := utils.NormalizeTags(rawTags)

	if len(tags) == 0 {
		return result, nil
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return result, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	upsertResourceStmt, err := tx.PrepareContext(
		ctx,
		`INSERT INTO resources (path, is_dir)
		VALUES (?, ?)
		ON CONFLICT(path) DO UPDATE SET is_dir = excluded.is_dir
		RETURNING id;`,
	)
	if err != nil {
		return result, fmt.Errorf("prepare upsert resource: %w", err)
	}
	defer upsertResourceStmt.Close()

	resIDs := make([]int64, 0, len(items))
	for _, item := range items {
		isDirInt := 0
		if item.IsDir {
			isDirInt = 1
		}

		var resourceID int64
		if err := upsertResourceStmt.QueryRowContext(ctx, item.Path, isDirInt).
			Scan(&resourceID); err != nil {
			return result, fmt.Errorf("upsert resource %q: %w", item.Path, err)
		}
		result.ResourcesTagged++
		resIDs = append(resIDs, resourceID)
	}

	insertTagStmt, err := tx.PrepareContext(
		ctx,
		`INSERT INTO tags (name)
		VALUES (?)
		ON CONFLICT(name) DO NOTHING;`,
	)
	if err != nil {
		return result, fmt.Errorf("prepare insert tag: %w", err)
	}
	defer insertTagStmt.Close()

	getTagStmt, err := tx.PrepareContext(
		ctx,
		`SELECT id FROM tags WHERE name = ?;`,
	)
	if err != nil {
		return result, fmt.Errorf("prepare get tag id: %w", err)
	}
	defer getTagStmt.Close()

	tagIDs := make([]int64, 0, len(tags))
	for _, tag := range tags {
		execRes, err := insertTagStmt.ExecContext(ctx, tag)
		if err != nil {
			return result, fmt.Errorf("insert tag %q: %w", tag, err)
		}
		rows, err := execRes.RowsAffected()
		if err == nil {
			result.TagsCreated += int(rows)
		}
		var tagID int64
		if err := getTagStmt.QueryRowContext(ctx, tag).Scan(&tagID); err != nil {
			return result, fmt.Errorf("get tag id %q: %w", tag, err)
		}
		tagIDs = append(tagIDs, tagID)
	}

	junctionStmt, err := tx.PrepareContext(
		ctx,
		`INSERT INTO resource_tags (resource_id, tag_id)
		VALUES (?, ?)
		ON CONFLICT(resource_id, tag_id) DO NOTHING;`,
	)
	if err != nil {
		return result, fmt.Errorf("prepare junction statement: %w", err)
	}
	defer junctionStmt.Close()

	for _, resID := range resIDs {
		for _, tagID := range tagIDs {
			res, err := junctionStmt.ExecContext(ctx, resID, tagID)
			if err != nil {
				return result, fmt.Errorf(
					"link resource %d and tag %d: %w",
					resID,
					tagID,
					err,
				)
			}
			if rows, err := res.RowsAffected(); err == nil {
				result.TagsAdded += int(rows)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return result, fmt.Errorf("commit tx: %w", err)
	}

	return result, nil

}

// UntagResources removes given tags from given paths.
// Orphan resources and orphan tags with no resource_tags row are also removed.
func (db *DB) UntagResources(
	ctx context.Context,
	paths []string,
	rawTags []string,
) (UntagResult, error) {
	var result UntagResult

	if len(paths) == 0 || len(rawTags) == 0 {
		return result, nil
	}

	tags := utils.NormalizeTags(rawTags)
	if len(tags) == 0 {
		return result, nil
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return result, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	deleteTagStmt, err := tx.PrepareContext(
		ctx,
		`DELETE FROM resource_tags
		WHERE resource_id = (SELECT id FROM resources WHERE path = ?)
		  AND tag_id = (SELECT id FROM tags WHERE name = ?);`,
	)
	if err != nil {
		return result, fmt.Errorf("prepare delete tag link: %w", err)
	}
	defer deleteTagStmt.Close()

	cleanupResourcesStmt, err := tx.PrepareContext(
		ctx,
		`DELETE FROM resources
		WHERE path = ?
		  AND NOT EXISTS (SELECT 1 FROM resource_tags WHERE resource_id = resources.id);`,
	)
	if err != nil {
		return result, fmt.Errorf("prepare cleanup resources: %w", err)
	}
	defer cleanupResourcesStmt.Close()

	cleanupTagsStmt, err := tx.PrepareContext(
		ctx,
		`DELETE FROM tags
		WHERE name = ?
		  AND NOT EXISTS (SELECT 1 FROM resource_tags WHERE tag_id = tags.id);`,
	)
	if err != nil {
		return result, fmt.Errorf("prepare cleanup tags: %w", err)
	}
	defer cleanupTagsStmt.Close()

	for _, path := range paths {
		for _, tag := range tags {
			execRes, err := deleteTagStmt.ExecContext(ctx, path, tag)
			if err != nil {
				return result, fmt.Errorf("delete tag %q from %q: %w", tag, path, err)
			}
			if rows, err := execRes.RowsAffected(); err == nil {
				result.TagsRemoved += int(rows)
			}
		}

		cleanRes, err := cleanupResourcesStmt.ExecContext(ctx, path)
		if err != nil {
			return result, fmt.Errorf("cleanup resource %q: %w", path, err)
		}
		if rows, err := cleanRes.RowsAffected(); err == nil {
			result.ResourcesRemoved += int(rows)
		}
	}

	for _, tag := range tags {
		if _, err := cleanupTagsStmt.ExecContext(ctx, tag); err != nil {
			return result, fmt.Errorf("cleanup tag %q: %w", tag, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return result, fmt.Errorf("commit tx: %w", err)
	}
	return result, nil
}

// UntagResourcesAll completely removes given paths.
//
// ON DELETE CASCADE ensures corresponding resource_tags are removed.
// Any tags with no resources are also cleaned up.
func (db *DB) UntagResourcesAll(ctx context.Context, paths []string) (int, error) {
	if len(paths) == 0 {
		return 0, nil
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, `DELETE FROM resources WHERE path = ?;`)
	if err != nil {
		return 0, fmt.Errorf("prepare delete resource: %w", err)
	}
	defer stmt.Close()

	var deleted int
	for _, path := range paths {
		res, err := stmt.ExecContext(ctx, path)
		if err != nil {
			return 0, fmt.Errorf("delete resource %q: %w", path, err)
		}
		if rows, err := res.RowsAffected(); err == nil {
			deleted += int(rows)
		}
	}

	if deleted > 0 {
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM tags
			WHERE NOT EXISTS (
				SELECT 1 FROM resource_tags WHERE tag_id = tags.id
			);`,
		); err != nil {
			return 0, fmt.Errorf("cleanup orphan tags: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit tx: %w", err)
	}

	return deleted, nil
}

// FindResources searches for resources from given raw tag segments.
func (db *DB) FindResources(
	ctx context.Context,
	rawTagSegments []string,
) ([]Resource, error) {
	var query strings.Builder
	query.WriteString(`SELECT id, path, is_dir, created_at FROM resources r`)

	args := make([]any, 0, len(rawTagSegments))
	conditions := make([]string, 0, len(rawTagSegments))

	for _, raw := range rawTagSegments {
		norm := utils.NormalizeTag(raw)
		if norm == "" {
			continue
		}
		escaped := escapeLike(norm)

		var pattern string
		if strings.HasPrefix(strings.TrimSpace(raw), "/") {
			pattern = "/" + escaped + "/%"
		} else {
			pattern = "%/" + escaped + "/%"
		}

		conditions = append(conditions, `EXISTS (
			SELECT 1 FROM resource_tags rt
			JOIN tags t ON t.id = rt.tag_id
			WHERE rt.resource_id = r.id
			AND '/' || t.name || '/' LIKE ? ESCAPE '\'
		)`)
		args = append(args, pattern)
	}

	if len(conditions) > 0 {
		query.WriteString(" WHERE ")
		query.WriteString(strings.Join(conditions, " AND "))
	}

	query.WriteString(" ORDER BY r.path ASC;")

	rows, err := db.QueryContext(ctx, query.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("find resources: %w", err)
	}
	defer rows.Close()

	var resources []Resource
	for rows.Next() {
		var res Resource
		var isDirInt int
		var createdUnix int64

		if err := rows.Scan(&res.ID, &res.Path, &isDirInt, &createdUnix); err != nil {
			return nil, fmt.Errorf("scan resource: %w", err)
		}
		res.IsDir = isDirInt == 1
		res.CreatedAt = time.Unix(createdUnix, 0)
		resources = append(resources, res)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate resources: %w", err)
	}

	return resources, nil
}

// escapeLike escapes SQLite LIKE wildcards (\, %, _) so segment names
// such as "Number_Theory" match literally.
func escapeLike(s string) string {
	r := strings.NewReplacer(
		`\`, `\\`,
		`%`, `\%`,
		`_`, `\_`,
	)
	return r.Replace(s)
}

// GetTagsForResource returns all tags attached to a specific path,
// sorted alphabetically.
func (db *DB) GetTagsForResource(ctx context.Context, path string) ([]string, error) {
	rows, err := db.QueryContext(
		ctx, `
		SELECT t.name
		FROM tags t
		JOIN resource_tags rt ON rt.tag_id = t.id
		JOIN resources r ON r.id = rt.resource_id
		WHERE r.path = ?
		ORDER BY t.name ASC;
		`,
		path,
	)
	if err != nil {
		return nil, fmt.Errorf("get tags for resource %q: %w", path, err)
	}
	defer rows.Close()

	var tags []string
	for rows.Next() {
		var tag string
		if err := rows.Scan(&tag); err != nil {
			return nil, fmt.Errorf("scan tag: %w", err)
		}
		tags = append(tags, tag)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tags: %w", err)
	}
	return tags, nil
}

// GetTagCounts takes raw tag segment and finds and returns distinct matching tags
// resource counts for each.
// If rawSegment is empty/whitespace, all distinct tags and their resource counts
// are returned.
func (db *DB) GetTagCounts(ctx context.Context, rawSegment string) ([]TagCount, error) {
	var query string
	var args []any

	norm := utils.NormalizeTag(rawSegment)
	if norm == "" {
		query = `
		SELECT t.name, COUNT(*) AS count
		FROM tags t
		JOIN resource_tags rt ON rt.tag_id = t.id
		GROUP BY t.id, t.name
		ORDER BY t.name ASC;
		`
	} else {
		escaped := escapeLike(norm)
		var pattern string
		if strings.HasPrefix(strings.TrimSpace(rawSegment), "/") {
			pattern = "/" + escaped + "/%"
		} else {
			pattern = "%/" + escaped + "%/"
		}

		query = `
		SELECT t.name, COUNT(*) AS count
		FROM tags t
		JOIN resource_tags rt ON rt.tag_id = t.id
		WHERE '/' || t.name || '/' LIKE ? ESCAPE '\'
		GROUP BY t.id, t.name
		ORDER BY t.name ASC;
		`
		args = append(args, pattern)
	}

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get tag counts: %w", err)
	}
	defer rows.Close()

	var counts []TagCount
	for rows.Next() {
		var tc TagCount
		if err := rows.Scan(&tc.Tag, &tc.Count); err != nil {
			return nil, fmt.Errorf("scan tag count: %w", err)
		}
		counts = append(counts, tc)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tag counts: %w", err)
	}

	return counts, nil
}

// RenameTag renames a tag and returns normalized new and old values.
// It also returns an error if rename fails.
func (db *DB) RenameTag(
	ctx context.Context,
	oldTag, newTag string,
) (RenameTagResult, error) {
	var result RenameTagResult
	oldTag = utils.NormalizeTag(oldTag)
	newTag = utils.NormalizeTag(newTag)

	if oldTag == "" || newTag == "" {
		return result, fmt.Errorf("empty or whitespace tag")
	}

	if oldTag == newTag {
		return result, fmt.Errorf("new tag %q is the same as the current tag", newTag)
	}

	var updatedTag string
	query := `
	UPDATE tags
	SET name = ?
	WHERE name = ?
	RETURNING name`

	err := db.QueryRowContext(ctx, query, newTag, oldTag).Scan(&updatedTag)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return result, fmt.Errorf("tag %q not found", oldTag)
		}
		if sqliteErr, ok := errors.AsType[*sqlite.Error](err); ok {
			if sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
				return result, fmt.Errorf("tag %q already exists", newTag)
			}
		}
		return result, fmt.Errorf("failed to rename tag %q: %w", oldTag, err)
	}
	return RenameTagResult{Old: oldTag, New: updatedTag}, nil
}
