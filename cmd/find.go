/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package cmd

import (
	"context"
	"fmt"
	"os"
)

type FindCmd struct {
	Tags []string `arg:"" optional:"" help:"Tag segments to match. Omit to list all tagged files/directories."` //nolint:lll

	Files bool `short:"f" xor:"kind" help:"Only show files."`
	Dirs  bool `short:"d" xor:"kind" help:"Only show directories."`
	Null  bool `short:"0"            help:"Output NUL-delimited paths instead of newline."`
}

func (cmd *FindCmd) Run(ctx *AppContext) error {
	resources, err := ctx.DB.FindResources(context.Background(), cmd.Tags)
	if err != nil {
		return err
	}

	delimiter := "\n"
	if cmd.Null {
		delimiter = "\x00"
	}

	var matched int
	for _, r := range resources {
		if cmd.Files && r.IsDir {
			continue
		}
		if cmd.Dirs && !r.IsDir {
			continue
		}

		fmt.Print(r.Path, delimiter)
		matched++
	}

	if ctx.Verbose {
		resStr := "resources"
		if matched == 1 {
			resStr = "resource"
		}
		fmt.Fprintf(os.Stderr, "Found %d %s\n", matched, resStr)
	}
	return nil
}
