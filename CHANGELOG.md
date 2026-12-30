# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.4.0] - 2026-12-30

### Changed

- **Breaking:** The exported Version constant now matches the module release. A test compares it with the latest release entry.

### Migration from 0.3

The expression slugify.Version previously returned "0.1.0" and now returns "0.4.0". Update any snapshots that include the version. The value remains a string constant.

## [0.3.0] - 2026-12-28

Requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Migration from 0.2

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-slugify v0.2.0
    go.laravel.com v0.4.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.7.0 github.com/bowerbird-si/laravel-go-slugify@v0.3.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-slugify v0.3.0
    go.laravel.com v0.7.0
)
```

No package API changes are needed.

## [0.2.0] - 2026-12-17

Requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Migration from 0.1

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-slugify v0.1.0
    go.laravel.com v0.3.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.4.0 github.com/bowerbird-si/laravel-go-slugify@v0.2.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-slugify v0.2.0
    go.laravel.com v0.4.0
)
```

No package API changes are needed.

## [0.1.0] - 2026-12-15

Requires Go 1.27 or newer (and `go.laravel.com` v0.3.0 for `laravelslugify`).

### Added

- Core `slugify` package with all 41 generated `cocur/slugify` v4.8.0 language rulesets, customizable options (`separator`, `lowercase`, `lowercase_after_regexp`, `trim`, `strip_tags`, `regexp`, `rulesets`, per-call `ruleset`, `MaxInputBytes`, `RegexpTimeout`), custom rule registration (`AddRule`, `AddRules`, `ActivateRuleSet`), and rule providers (`DefaultRuleProvider`, `FileRuleProvider`, `MapRuleProvider`).
- Laravel for Go adapter package (`laravelslugify`) with `Package` service provider, `Config` (`SLUGIFY_*` environment variables), `Service`, context facade helpers (`Slugify`, `SlugifyWithOptions`, `From`, `Lookup`), and the `slugify` template helper.
- Upstream ruleset sync script (`scripts/sync-rulesets.py`) pinned to `cocur/slugify` v4.8.0 (`63c4ca114ad5369422c9ca7b1db1cf337f2166e5`).
- Full PHP parity conformance suite verified against 142 shared PHP 8.5 fixtures (63 covered, 2 diverged, 0 planned) and user documentation in `docs/`.
