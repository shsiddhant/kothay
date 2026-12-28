# Changelog

## [0.4.0] - 2026-12-28

### Added

- Select all items in lists with `ctrl+a` keybinding.
- `rename` command for renaming existing tags.
- `KOTHAY_DB`environment variable to override the default database path.

### Internal

- Normalize tag storage into a dedicated `tags` table with automated migration and pre-migration database backup.

## [0.3.0] - 2026-12-10

### Added

- **Index tab:** Resources multi-selection and `:untag` command for removing tags from resources.
- **Browser tab:** Toggle to show hidden files/directories (dotfiles) in browser tab.
- **Status Line**: Display the current mode and active list info (item counts - visible/total/selected/hidden selected).

### Changed

- Primary Color changed from ANSI 5 (magenta) to ANSI 12 (bright blue) to improve consistency and legibility across terminal themes.

### Fixed

- Clear browser item selection when current directory changes so that items with matching names in a different directory aren't accidentally selected.
- Clear stale item selection when lists update.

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
