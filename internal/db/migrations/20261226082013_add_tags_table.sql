-- +goose Up
CREATE TABLE
    tags (
        id INTEGER PRIMARY KEY,
        name TEXT NOT NULL COLLATE NOCASE UNIQUE CHECK (length (name) > 0)
    ) STRICT;

INSERT INTO
    tags (name)
SELECT DISTINCT
    tag
FROM
    resource_tags;

CREATE TABLE
    resource_tags_new (
        resource_id INTEGER NOT NULL,
        tag_id INTEGER NOT NULL,
        PRIMARY KEY (resource_id, tag_id),
        FOREIGN KEY (resource_id) REFERENCES resources (id) ON DELETE CASCADE,
        FOREIGN KEY (tag_id) REFERENCES tags (id) ON DELETE CASCADE
    ) STRICT;

INSERT INTO
    resource_tags_new (resource_id, tag_id)
SELECT
    rt.resource_id,
    t.id
FROM
    resource_tags rt
    JOIN tags t on rt.tag = t.name;

DROP TABLE resource_tags;

ALTER TABLE resource_tags_new
RENAME TO resource_tags;

CREATE INDEX idx_resource_tags_tag_id ON resource_tags (tag_id);

-- +goose Down
CREATE TABLE
    resource_tags_old (
        resource_id INTEGER NOT NULL,
        tag TEXT NOT NULL COLLATE NOCASE CHECK (length (tag) > 0),
        PRIMARY KEY (resource_id, tag),
        FOREIGN KEY (resource_id) REFERENCES resources (id) ON DELETE CASCADE
    ) STRICT;

INSERT INTO
    resource_tags_old (resource_id, tag)
SELECT
    rt.resource_id,
    t.name
FROM
    resource_tags rt
    JOIN tags t ON rt.tag_id = t.id;

DROP TABLE resource_tags;

ALTER TABLE resource_tags_old
RENAME TO resource_tags;

CREATE INDEX idx_resource_tags_tag ON resource_tags (tag);

DROP TABLE tags;