# laravel-go-slugify

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-slugify/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-slugify/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-slugify) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-slugify/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20142%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`cocur/slugify`](https://github.com/cocur/slugify): multilingual URL slug generator with language rulesets.

It produces the same output as the PHP package on Laravel for Go, tested against fixtures
that PHP itself generates.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-slugify
```

```go
package slugify_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-slugify"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	s := slugify.Default()
	fmt.Println(s.Slugify("Hello World!"))
	fmt.Println(s.Slugify("Hällo Wörld!", "_"))
	// Output:
	// hello-world
	// haello_woerld
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [cocur/slugify](https://github.com/cocur/slugify) 4.8.0 (commit `63c4ca114ad5`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 65 | 63 | 2 | 0 | 142 | 2026-12-15 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-slugify/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- **Input, regex, empty overlay, and path bounds (`slugify.bounds`):** `slugify` enforces configurable limits on input length (default 16 MiB via `WithMaxInputBytes`) and backtracking PCRE pattern evaluation (default 2s via `WithRegexpTimeout`), evaluates RE2-compatible patterns (including `/u` Unicode shorthands and `/uU`) with Go's linear-time RE2 engine (which differs from PCRE on empty-match stepping such as `/a*/` on `"baac"`) while falling back to a bounded PCRE-compatible engine for lookaround and `/x`, inserts separator strings literally without backreference expansion, treats `WithRuleSet("")` as clearing a configured overlay rather than an error, and rejects path traversal characters in `FileRuleProvider` ruleset names with typed sentinel errors.
- **Non-Laravel PHP bridges (`bridge.non_laravel`):** PHP's `cocur/slugify` includes bridges for Symfony, Twig, Zend Framework 2, Nette, Latte, League Container, Pimple, and Plum. This module provides the Laravel for Go adapter (`laravelslugify`, including a `slugify` template helper) and a framework-free core package that works with any Go framework or template engine.

## Installation and configuration

See the [guide](https://github.com/bowerbird-si/laravel-go-slugify/blob/main/docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-slugify` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
29 tests · 142 PHP fixtures (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-slugify`](https://github.com/bowerbird-si/laravel-rust-slugify): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [cocur/slugify](https://github.com/cocur/slugify). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
