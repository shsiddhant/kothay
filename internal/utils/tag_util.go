/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package utils

import "strings"

// NormalizeTag cleans up slashes and whitespace in tags.
// For example, "//Algebra/Group_Theory" -> "Algebra/Group_Theory"
func NormalizeTag(raw string) string {
	parts := strings.Split(raw, "/")
	cleaned := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			cleaned = append(cleaned, trimmed)
		}
	}
	return strings.Join(cleaned, "/")
}

// NormalizeTags normalizes and deduplicates a slice of tag strings.
func NormalizeTags(rawTags []string) []string {
	seen := make(map[string]struct{})
	normalized := make([]string, 0, len(rawTags))

	for _, raw := range rawTags {
		norm := NormalizeTag(raw)
		if norm == "" {
			continue
		}
		key := strings.ToLower(norm)
		if _, ok := seen[key]; !ok {
			seen[key] = struct{}{}
			normalized = append(normalized, norm)
		}
	}

	return normalized
}
