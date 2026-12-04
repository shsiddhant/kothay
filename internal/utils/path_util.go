/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func ResolvePath(p string) (string, error) {
	absPath, err := filepath.Abs(p)
	if err != nil {
		return "", fmt.Errorf("resolve path %q: %w", p, err)
	}

	realPath, err := filepath.EvalSymlinks(absPath)
	if err != nil {
		return "", fmt.Errorf("eval symlinks %q: %w", absPath, err)
	}

	return realPath, err
}

func ExpandUser(p string) (string, error) {
	if p == "~" {
		return os.UserHomeDir()
	}
	if strings.HasPrefix(p, "~/") || strings.HasPrefix(p, "~\\") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, p[2:]), nil
	}
	return p, nil
}

func ResolveRelativePath(currentDir string, p string) (string, error) {
	targetPath, err := ExpandUser(p)
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(targetPath) {
		targetPath = filepath.Join(currentDir, targetPath)
	}
	return filepath.Clean(targetPath), nil
}
