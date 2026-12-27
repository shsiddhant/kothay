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

type RenameCmd struct {
	Old string `arg:"" required:"" help:"Existing tag to rename"`
	New string `arg:"" required:"" help:"New value for the tag"`
}

func (cmd *RenameCmd) Run(ctx *AppContext) error {
	res, err := ctx.DB.RenameTag(context.Background(), cmd.Old, cmd.New)
	if err != nil {
		return err
	}
	if ctx.Verbose {
		fmt.Fprintf(os.Stderr, "renamed tag %q to %q", res.Old, res.New)
	}
	return nil
}
