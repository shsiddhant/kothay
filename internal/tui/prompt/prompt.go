/*
   SPDX-FileCopyrightText: 2026 Siddhant Sharma <sharmasiddhant@proton.me>

   SPDX-License-Identifier: GPL-3.0-or-later
*/

package prompt

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

var (
	ErrEmptyCommand   = errors.New("empty command")
	ErrUnclosedQuote  = errors.New("unclosed quote")
	ErrTrailingEscape = errors.New("trailing escape character")
)

type Command struct {
	Name string
	Args []string
	Raw  string
}

func (c Command) String() string {
	if len(c.Args) == 0 {
		return fmt.Sprintf("name=%q", c.Name)
	}
	return fmt.Sprintf("name=%q args=%q", c.Name, c.Args)
}

func tokenize(input string) ([]string, error) {
	var (
		tokens  []string
		b       strings.Builder
		quote   rune
		escaped bool
		inToken bool
	)

	flush := func() {
		if inToken {
			tokens = append(tokens, b.String())
			b.Reset()
			inToken = false
		}
	}

	for _, r := range input {
		switch {
		case escaped:
			switch r {
			case '"', '\'', '\\', ' ':
				b.WriteRune(r)
			default:
				b.WriteRune('\\')
				b.WriteRune(r)
			}
			escaped = false
			inToken = true
		case r == '\\' && quote != '\'':
			escaped = true
			inToken = true
		case quote != 0 && r == quote:
			quote = 0
		case quote != 0:
			b.WriteRune(r)
		case r == '"' || r == '\'':
			quote = r
			inToken = true
		case unicode.IsSpace(r):
			flush()
		default:
			b.WriteRune(r)
			inToken = true
		}
	}

	if escaped {
		return nil, ErrTrailingEscape
	}
	if quote != 0 {
		return nil, fmt.Errorf("%w: %c", ErrUnclosedQuote, quote)
	}

	flush()
	return tokens, nil
}

func Parse(rawCmd string) (Command, error) {
	tokens, err := tokenize(rawCmd)
	if err != nil {
		return Command{}, err
	}
	if len(tokens) == 0 {
		return Command{}, ErrEmptyCommand
	}
	return Command{Name: tokens[0], Args: tokens[1:], Raw: rawCmd}, nil
}
