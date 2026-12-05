# Changelog

All notable changes to this project will be documented in this file.

## [Unreleased]

## [1.1.0] - 2026-12-05

### Compatibility

- The minimum Go version is now 1.24.0 (previously 1.14). The public API is
  unchanged, but a module that depends on this release must build with Go
  1.24.0 or later. With Go 1.21 or later and the default `GOTOOLCHAIN=auto`,
  the go command downloads the required toolchain automatically; Go 1.20 and
  earlier cannot build it ([8b68f39], [#3], [9ea4527], [#24])
- `olivere/elastic/v7` is bumped from 7.0.24 to 7.0.32, so dependents
  resolve to at least 7.0.32 ([bf11e73], [#7])

### Added

- Changelog ([fe33b64], [#3])
- Makefile, `.golangci.yml`, `AGENTS.md`, and a script checking that the
  commit references in the changelog exist ([8b68f39], [#3])
- Dependabot configuration for Go module and GitHub Actions updates
  ([8b68f39], [#3])
- zizmor linting of GitHub Actions workflows in CI ([8b68f39], [#3])

### Changed

- Replaced the internal CI configuration with a GitHub Actions workflow
  ([8b68f39], [#3])
- Pinned all GitHub Actions to commit hashes and scoped workflow
  permissions ([8b68f39], [#3])
- Raised the Go directive from 1.14 to 1.24.0, and fixed staticcheck and
  gofmt findings in the lexer ([8b68f39], [#3], [9ea4527], [#24])
- CI builds and tests on every supported Go version, from the 1.24.0 minimum
  to the latest 1.26.x, and runs lint and govulncheck on the latest stable Go
  ([9ea4527], [#24])
- Bumped `olivere/elastic/v7` from 7.0.24 to 7.0.32 ([bf11e73], [#7])
- Bumped `zizmorcore/zizmor-action` from 0.6.1 to 0.6.3 ([247d75e], [#4])
- Bumped `actions/setup-go` from 5.6.0 to 7.0.0 and
  `actions/checkout` from 4.4.0 to 7.0.1 ([a68b6fd], [#8])
- Added `cooldown: default-days: 7` to dependabot updates to satisfy the
  zizmor `dependabot-cooldown` audit ([3498c6f], [#9])
- Removed extra spaces in the README description ([81fcabf], [#16])

### Fixed

- Treat every Unicode whitespace character (newline, tab, carriage return,
  vertical tab, form feed), not only the space, as a separator between query
  terms ([80e3b5f], [#15])

## [1.0.0] - 2021-07-03

Also tagged as `v1.0.0-alpha.1`, on the same commit.

### Fixed

- Nested support for default fields ([1b979bb])
- Unquoting of lexer values ([5661172])
- Quote state reset when already in quote state ([04e6329])
- Default fields use a match query ([5aa9bbf])
- Quoted terms use a match phrase query ([1add022], [#1])

### Added

- MIT license ([29e8357])

### Changed

- README: fixed the `MustNot` operator (`-`, not `=`) and wording
  ([9f47eb4], [28b8d49])

## [0.1.0] - 2021-06-01

### Added

- Initial release: YQL lexer/parser producing Elasticsearch DSL queries
  ([b9add0f])
- README documenting the `+`, `-` and field operators (`>`, `<`, `=`, `~`)
  ([2bc0956])

### Removed

- Debug logging in the lexer ([3a8ca8c])

<!-- Release links -->

[Unreleased]: https://github.com/LeakIX/yql-elastic/compare/v1.1.0...HEAD
[1.1.0]: https://github.com/LeakIX/yql-elastic/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/LeakIX/yql-elastic/compare/v0.1.0...v1.0.0
[0.1.0]: https://github.com/LeakIX/yql-elastic/releases/tag/v0.1.0

<!-- Commit links -->

[b9add0f]: https://github.com/LeakIX/yql-elastic/commit/b9add0f
[2bc0956]: https://github.com/LeakIX/yql-elastic/commit/2bc0956
[3a8ca8c]: https://github.com/LeakIX/yql-elastic/commit/3a8ca8c
[9f47eb4]: https://github.com/LeakIX/yql-elastic/commit/9f47eb4
[29e8357]: https://github.com/LeakIX/yql-elastic/commit/29e8357
[28b8d49]: https://github.com/LeakIX/yql-elastic/commit/28b8d49
[1b979bb]: https://github.com/LeakIX/yql-elastic/commit/1b979bb
[5661172]: https://github.com/LeakIX/yql-elastic/commit/5661172
[04e6329]: https://github.com/LeakIX/yql-elastic/commit/04e6329
[5aa9bbf]: https://github.com/LeakIX/yql-elastic/commit/5aa9bbf
[1add022]: https://github.com/LeakIX/yql-elastic/commit/1add022
[8b68f39]: https://github.com/LeakIX/yql-elastic/commit/8b68f39
[fe33b64]: https://github.com/LeakIX/yql-elastic/commit/fe33b64
[bf11e73]: https://github.com/LeakIX/yql-elastic/commit/bf11e73
[247d75e]: https://github.com/LeakIX/yql-elastic/commit/247d75e
[a68b6fd]: https://github.com/LeakIX/yql-elastic/commit/a68b6fd
[3498c6f]: https://github.com/LeakIX/yql-elastic/commit/3498c6f
[80e3b5f]: https://github.com/LeakIX/yql-elastic/commit/80e3b5f
[81fcabf]: https://github.com/LeakIX/yql-elastic/commit/81fcabf
[9ea4527]: https://github.com/LeakIX/yql-elastic/commit/9ea4527

<!-- PR links -->

[#1]: https://github.com/LeakIX/yql-elastic/pull/1
[#3]: https://github.com/LeakIX/yql-elastic/pull/3
[#4]: https://github.com/LeakIX/yql-elastic/pull/4
[#7]: https://github.com/LeakIX/yql-elastic/pull/7
[#8]: https://github.com/LeakIX/yql-elastic/pull/8
[#9]: https://github.com/LeakIX/yql-elastic/pull/9
[#15]: https://github.com/LeakIX/yql-elastic/pull/15
[#16]: https://github.com/LeakIX/yql-elastic/pull/16
[#24]: https://github.com/LeakIX/yql-elastic/pull/24
