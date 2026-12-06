/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package index

import (
	"fmt"

	"github.com/shsiddhant/kothay/internal/db"
)

type tagItem struct {
	db.TagCount
}

func (t tagItem) FilterValue() string { return t.Tag }
func (t tagItem) Title() string       { return fmt.Sprintf("%s (%d)", t.Tag, t.Count) }
func (t tagItem) Key() string         { return t.Tag }

type resourceItem struct {
	db.Resource
}

func (r resourceItem) FilterValue() string { return r.Path }
func (r resourceItem) Title() string       { return r.Path }
func (r resourceItem) Dir() bool           { return r.IsDir }
func (r resourceItem) Key() string         { return r.Path }
