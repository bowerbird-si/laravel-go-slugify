# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

### Added

- Core `slugify` package with all 41 generated `cocur/slugify` v4.8.0 language rulesets, customizable options (`separator`, `lowercase`, `lowercase_after_regexp`, `trim`, `strip_tags`, `regexp`, `rulesets`, per-call `ruleset`), custom rule registration (`AddRule`, `AddRules`, `ActivateRuleSet`), and rule providers (`DefaultRuleProvider`, `FileRuleProvider`, `MapRuleProvider`).
- Laravel for Go adapter package (`laravelslugify`) with `Package` service provider, `Config` (`SLUGIFY_*` environment variables), `Service`, context facade helpers (`Slugify`, `SlugifyWithOptions`, `From`, `Lookup`), and the `slugify` template helper.
- Upstream ruleset sync script (`scripts/sync-rulesets.py`) pinned to `cocur/slugify` v4.8.0.
