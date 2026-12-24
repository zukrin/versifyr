# Changelog

All notable changes to this project will be documented in this file.

## [0.0.21] - 2026-12-24

### Security
- Bumped indirect dependency `github.com/gomarkdown/markdown` to `v0.0.0-20260724235538-61af6e1e6971` to fix a high-severity panic in `IsSafeURL` on short URLs (Dependabot alert #43).
- Bumped `github.com/go-git/go-git/v5` to 5.19.2 (#27) to fix symlink-following in worktree operations and path escape through malicious reference names.
- Upgraded other dependencies that had GitHub security alerts.

### Fixed
- Release workflow now uses a maintained action that handles existing releases.

### Known issues
- `github.com/disintegration/imaging` (transitive, through `go-term-markdown`) has a low-severity advisory for crafted TIFF files. No fixed version exists yet. Versifyr does not process TIFF input.

## [0.1.0] - 2026-03-31

### Added
- Comprehensive unit testing suite for `logging`, `configuration`, and `command` packages.
- Integration test `TestCLIWorkflow` for full CLI lifecycle validation.
- `go-test-coverage` integration for monitoring coverage thresholds.
- `golangci-lint` workflow and local `task lint` for code quality.
- Split GitHub workflows into `ci.yml` (tests/coverage), `lint.yml` (quality), and `release.yml` (build/deploy).
- Enhanced `Taskfile.yml` with tasks for testing, coverage, linting, and automated versioning.
- Coverage badge in README.md.

### Changed
- Major refactoring: extracted template application logic to `ConfigFile.ApplyTemplates` for improved testability.
- Updated `advance-version` task to fetch current version from latest git tag instead of source.
- Pinned all GitHub Actions to commit SHAs for enhanced security.
- Improved logging safety across the project using explicit format strings.

### Fixed
- `init` command now correctly returns `os.ErrExist` when the target folder already exists.
- Fixed version calculation bug in `Taskfile.yml`.
- Resolved various linting issues (unchecked errors, syntax errors in tests).
- Fixed `go-test-coverage` action SHA and `golangci-lint-action` SHA.

## [0.0.16] - 2026-03-22
- Pre-refactoring version with initial features.
