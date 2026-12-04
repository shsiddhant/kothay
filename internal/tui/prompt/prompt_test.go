/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package prompt

import (
	"errors"
	"reflect"
	"testing"
)

func TestTokenize(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []string
		wantErr error
	}{
		{
			name:  "empty and whitespace only",
			input: "   \t\n  ",
			want:  nil,
		},
		{
			name:  "simple command without args",
			input: "quit",
			want:  []string{"quit"},
		},
		{
			name:  "command with multiple args and extra spaces",
			input: "  cd   /var/log   extra  ",
			want:  []string{"cd", "/var/log", "extra"},
		},
		{
			name:  "double quoted path with spaces",
			input: `cd "Videos/Doctor Who"`,
			want:  []string{"cd", "Videos/Doctor Who"},
		},
		{
			name:  "single quoted path with spaces and backslashes",
			input: `cd 'C:\Users\Geronimo\My Documents'`,
			want:  []string{"cd", `C:\Users\Geronimo\My Documents`},
		},
		{
			name:  "unquoted Windows path preserves backslashes",
			input: `cd C:\Users\Geronimo\Code`,
			want:  []string{"cd", `C:\Users\Geronimo\Code`},
		},
		{
			name:  "escaped spaces in unquoted path",
			input: `tag Mathematics/Algebraic\ Geometry`,
			want:  []string{"tag", "Mathematics/Algebraic Geometry"},
		},
		{
			name:  "escaped quotes and backslashes",
			input: `echo "hello \"sweetie!\"" \\path`,
			want:  []string{"echo", `hello "sweetie!"`, `\path`},
		},
		{
			name:  "adjacent quotes concatenate into single token",
			input: `cd ~/Videos/"Doctor Who"/'Series 01'`,
			want:  []string{"cd", "~/Videos/Doctor Who/Series 01"},
		},
		{
			name:  "explicit empty string arguments preserved",
			input: `set "" ''`,
			want:  []string{"set", "", ""},
		},
		{
			name:    "unclosed double quote",
			input:   `cd "Doctor Who`,
			wantErr: ErrUnclosedQuote,
		},
		{
			name:    "unclosed single quote",
			input:   `cd 'Doctor Who`,
			wantErr: ErrUnclosedQuote,
		},
		{
			name:    "trailing escape character",
			input:   `cd /var/log\`,
			wantErr: ErrTrailingEscape,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tokenize(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf(
					"tokenize(%q) error = %v, wantErr %v",
					tt.input,
					err,
					tt.wantErr,
				)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("tokenize(%q) = %#v, want %#v", tt.input, got, tt.want)
			}
		})
	}
}

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Command
		wantErr error
	}{
		{
			name:    "empty command returns ErrEmptyCommand",
			input:   "   ",
			wantErr: ErrEmptyCommand,
		},
		{
			name:  "command with no args",
			input: "q",
			want: Command{
				Name: "q",
				Args: []string{},
				Raw:  "q",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Parse(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Parse(%q) = %#v, want %#v", tt.input, got, tt.want)
			}
		})
	}
}
