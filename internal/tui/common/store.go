/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package common

import (
	"context"

	"github.com/shsiddhant/kothay/internal/db"
)

type Store interface {
	FindResources(ctx context.Context, rawTagSegments []string) ([]db.Resource, error)
	GetTagCounts(ctx context.Context, rawSegment string) ([]db.TagCount, error)
	TagResources(
		ctx context.Context,
		items []db.ResourceInput,
		rawTags []string,
	) (db.TagResult, error)
	UntagResources(
		ctx context.Context,
		paths []string,
		rawTags []string,
	) (db.UntagResult, error)
	UntagResourcesAll(ctx context.Context, paths []string) (int, error)
}
