# Migrating from PHP

Side-by-side guide for moving code from PHP's cocur/slugify v4.8.0 to laravel-go-slugify, covering API equivalents, Laravel wiring, and deliberate differences.

## Core usage before and after

PHP:

```php
use Cocur\Slugify\Slugify;

$slugify = new Slugify(['separator' => '_']);
$slug = $slugify->slugify('Hello World!');
$turkish = $slugify->slugify('für', ['ruleset' => 'turkish']);
```

Go:

```go
import "github.com/bowerbird-si/laravel-go-slugify"

s, err := slugify.New(slugify.WithSeparator("_"))
if err != nil {
	return err
}
slug := s.Slugify("Hello World!")
turkish, err := s.SlugifyWithOptions("für", slugify.WithRuleSet("turkish"))
```

## Laravel integration before and after

PHP (`config/app.php` and controller):

```php
'providers' => [Cocur\Slugify\Bridge\Laravel\SlugifyServiceProvider::class],
'aliases'   => ['Slugify' => Cocur\Slugify\Bridge\Laravel\SlugifyFacade::class],

$slug = Slugify::slugify('Welcome to the Homepage!');
```

Go:

```go
app, err := laravel.New(laravel.Options{
	Packages: []laravel.Package{
		laravelslugify.New(),
	},
})

slug := laravelslugify.Slugify(ctx, "Welcome to the Homepage!")
```

## API mapping

| PHP (`cocur/slugify`) | Go (`laravel-go-slugify`) |
| --- | --- |
| `Slugify::LOWERCASE_NUMBERS_DASHES` | `slugify.LowercaseNumbersDashes` |
| `new Slugify($options, $provider)` / `Slugify::create($options)` | `slugify.New(opts...)` / `slugify.Default()` |
| `$slugify->slugify($s)` | `s.Slugify(input)` |
| `$slugify->slugify($s, '_')` | `s.Slugify(input, "_")` |
| `$slugify->slugify($s, ['lowercase' => false, ...])` | `s.SlugifyWithOptions(input, slugify.WithLowercase(false), ...)` |
| `$slugify->addRule($char, $repl)` | `s.AddRule(char, repl)` |
| `$slugify->addRules($rules)` | `s.AddRules(rules)` |
| `$slugify->activateRuleSet($name)` | `s.ActivateRuleSet(name)` |
| `SlugifyInterface` | `slugify.Slugifier` |
| `RuleProviderInterface` | `slugify.RuleProvider` |
| `DefaultRuleProvider` | `slugify.DefaultRuleProvider` |
| `FileRuleProvider` | `slugify.FileRuleProvider` (`NewFileRuleProvider`, `NewFSRuleProvider`) |
| `Bridge\Laravel\SlugifyServiceProvider` | `laravelslugify.Package` (`laravelslugify.New()`) |
| `Bridge\Laravel\SlugifyFacade::slugify(...)` | `laravelslugify.Slugify(ctx, ...)` / `laravelslugify.SlugifyWithOptions(ctx, ...)` |

## Deliberate differences from PHP

- **Non-Laravel framework bridges omitted:** PHP's `cocur/slugify` bundles bridges for Symfony, Twig, Zend Framework 2, Nette, Latte, League Container, Pimple, and Plum. This package targets Go and Laravel for Go (`laravelslugify`), including a `slugify` template helper in `app.ViewFuncs`; the other PHP framework bridges do not apply in Go.
- **Supported PCRE subset and RE2 stepping:** Standard patterns (including `/u` Unicode shorthands `\d`, `\w`, `\s` and `/uU`) run on Go's linear-time RE2 engine, while lookaround and `/x` use a bounded PCRE-compatible fallback engine. Patterns that match both empty and non-empty runs (such as `/a*/` on `"baac"` with `trim = false`) follow RE2's zero-length match stepping (`"-b-c-"`) rather than PCRE's (`"-b--c-"`). Unsupported PHP modifiers (such as `/e`) and `/U` combined with backtracking patterns return `ErrInvalidRegexp`.
- **Empty per-call ruleset (`WithRuleSet("")`):** PHP throws `OutOfBoundsException` for `['ruleset' => '']`. Go uses `WithRuleSet("")` to clear a previously configured overlay.
- **Path validation in `FileRuleProvider`:** PHP concatenates `$directoryName . DIRECTORY_SEPARATOR . $ruleset . '.json'` directly. Go's `FileRuleProvider` rejects empty names, path separators (`/`, `\`), `:`, `..`, and NUL bytes with `ErrInvalidRuleFile`.
- **Literal separator replacement:** PHP passes `$options['separator']` directly to `preg_replace()`, where `$1` or `\1` is interpreted as a backreference. Go inserts the separator literally, so separators containing `$` or `\` never expand capture groups.
- **Bounded input size and regex timeout:** Go defaults to `DefaultMaxInputBytes` (`16 MiB`) and `DefaultRegexpTimeout` (`2s` for backtracking PCRE patterns). Set `WithMaxInputBytes(0)` to remove the input limit.
- **Typed errors instead of exceptions/warnings:** Unknown rulesets, invalid patterns, and unreadable rule files return sentinel errors (`ErrUnknownRuleSet`, `ErrInvalidRegexp`, `ErrInvalidRuleFile`) rather than throwing `OutOfBoundsException` or emitting PHP warnings.

## Migration traps

- **Mutating the application singleton:** In PHP a single request owns its container instance, so calling `activateRuleSet()` on the resolved service only affects that request. In Go a `laravel.App` serves concurrent requests from the same `*slugify.Slugify` singleton. Use `SlugifyWithOptions(ctx, input, slugify.WithRuleSet(...))` or `SlugifierFrom(ctx).Clone()` instead of mutating the shared instance in handlers.
- **Ignoring errors on dynamic options:** `s.Slugify(input)` returns `""` if an error occurs. Whenever options come from configuration or runtime input (such as a dynamic ruleset name or custom regexp), call `s.SlugifyWithOptions(input, ...)` and check `err`.
- **Unsupported PCRE modifiers:** Modifiers `i`, `m`, `s`, `x`, and `u` are supported; `U` works with RE2-compatible patterns. Obsolete or unsupported PHP modifiers such as `e` return `ErrInvalidRegexp`.
