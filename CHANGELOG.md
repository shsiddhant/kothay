# Changelog

## [0.2.0] - 2026-12-06

### Added

- Interactive TUI (`kothay tui`) with tabbed navigation (`Index` and `Browser` tabs).
- **Index tab:** Two-pane view with a multi-select 'Tags' pane and a 'Resources' pane with `xdg-open` integration.
- **Browser tab:** Single-column, ranger-like file browser for navigating the filesystem and multi-selecting paths.
- Command mode (`:`) with a custom command tokenizer and parser.
- Global TUI commands (`:q`, `:quit`) to quit.
- Browser tab commands `:cd` and `:tag` for changing directories and tagging current or selected path(s) respectively.
- Top-right toast notifications for success and error feedback.
- `find` command option `--null` (`-0`) for NUL-delimited output.

## [0.1.0] - 2026-11-25

### Added

- Initial release of `kothay`.
- `tag` command to attach repeatable or comma-separated tags to files and directories.
- `untag` command to remove specific tags or clear all tags (`--all`) from paths.
- `find` command to search tagged resources by tag segments, with `--files` and `--dirs` filters.
- `ls` command to inspect tags for a specific path or list all tags in the database.
- `version` command and `--version` flag with build metadata injection.
