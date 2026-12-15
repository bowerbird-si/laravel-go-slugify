# Configuration and reference

Reference for every core Option, Laravel for Go Config field, SLUGIFY_* environment variable, and sentinel error returned by laravel-go-slugify.

## Core options

Pass functional options to `slugify.New(opts...)` to configure an instance, or to `s.SlugifyWithOptions(input, opts...)` to override settings for a single call without mutating `s`.

| Option | Default | PHP equivalent | Behaviour |
| --- | --- | --- | --- |
| `WithSeparator(sep)` | `"-"` | `separator` | String inserted in place of regex matches |
| `WithLowercase(bool)` | `true` | `lowercase` | Lowercase output using Unicode full case mapping |
| `WithLowercaseAfterRegexp(bool)` | `false` | `lowercase_after_regexp` | Run lowercasing after regex replacement instead of before |
| `WithTrim(bool)` | `true` | `trim` | Strip complete leading and trailing separator occurrences |
| `WithStripTags(bool)` | `false` | `strip_tags` | Remove HTML tags, comments, and PHP tags before transliteration |
| `WithRegexp(re)` | `/[^A-Za-z0-9]+/` | `regexp` | Precompiled Go `*regexp.Regexp` (RE2, linear-time) |
| `WithRegexpPattern(pattern)` | `LowercaseNumbersDashes` | `regexp` | PCRE delimited pattern (for example `/.../u`) or raw Go RE2 pattern |
| `WithRuleSets(names...)` | 21 defaults | `rulesets` | Ordered rulesets activated in `New` (empty disables all) |
| `WithRuleSet(name)` | none | `ruleset` | Per-call ruleset overlay without mutating active rules |
| `WithRuleProvider(provider)` | `DefaultRuleProvider` | `$provider` | Source for resolving ruleset names |
| `WithMaxInputBytes(limit)` | `16 MiB` (`16777216`) | Go addition | Caps input length in bytes (`0` disables the limit) |
| `WithRegexpTimeout(d)` | `2s` | Go addition | Timeout for backtracking patterns evaluated by the PCRE fallback |

### Regular expression handling

When `WithRegexpPattern` receives a pattern:

1. Recognized PCRE delimiters (`/`, `#`, `~`, `!`, `%`, `@`, `|`, `;`, and `{...}`) and modifiers (`i`, `m`, `s`, `U`, `x`, `u`) are parsed; unknown modifiers return `ErrInvalidRegexp`.
2. Patterns compatible with Go's standard `regexp` package run in RE2 in guaranteed linear time.
3. Patterns that use lookbehind, lookahead, or `/x` (such as `/(?<=[[:^upper:]])(?=[[:upper:]])/`) fall back to a backtracking PCRE-compatible engine bounded by `RegexpTimeout`.
4. The separator is always inserted literally; `$1` or similar sequences inside `separator` are not expanded as backreferences.

## Laravel for Go configuration

`laravelslugify.New(configure...)` reads `SLUGIFY_*` environment variables first, then runs each `func(cfg *laravelslugify.Config)` callback in order. Invalid environment values or configuration stop application startup from `laravel.New`.

| Config field | Environment variable | Default | Notes |
| --- | --- | --- | --- |
| `Separator` | `SLUGIFY_SEPARATOR` | `"-"` | Empty string is allowed |
| `Lowercase` | `SLUGIFY_LOWERCASE` | `true` | Parsed as boolean |
| `LowercaseAfterRegexp` | `SLUGIFY_LOWERCASE_AFTER_REGEXP` | `false` | Parsed as boolean |
| `Trim` | `SLUGIFY_TRIM` | `true` | Parsed as boolean |
| `StripTags` | `SLUGIFY_STRIP_TAGS` | `false` | Parsed as boolean |
| `Regexp` | `SLUGIFY_REGEXP` | `slugify.LowercaseNumbersDashes` | Validated at boot |
| `RuleSets` | `SLUGIFY_RULESETS` | `slugify.DefaultRuleSets()` | Comma-separated names; empty or `none` activates no rulesets |
| `Rules` | code only | `nil` | Custom rules added after `RuleSets` |
| `Provider` | code only | `DefaultRuleProvider` | Custom `slugify.RuleProvider` |
| `MaxInputBytes` | `SLUGIFY_MAX_INPUT_BYTES` | `16777216` | Non-negative integer (`0` disables limit) |
| `RegexpTimeout` | `SLUGIFY_REGEXP_TIMEOUT` | `2s` | Positive Go duration (for example `500ms`, `2s`) |

## Errors

All fallible functions return errors that wrap one of these sentinel values so callers can match them with `errors.Is`:

| Sentinel | Trigger | Recovery |
| --- | --- | --- |
| `slugify.ErrUnknownRuleSet` | Requested ruleset name is not found in the active `RuleProvider` | Check spelling against `slugify.AvailableRuleSets()` or verify the JSON file exists |
| `slugify.ErrInvalidRegexp` | Empty pattern, unknown PCRE modifier, or invalid regular expression syntax | Fix the pattern syntax or pass a precompiled `*regexp.Regexp` |
| `slugify.ErrInvalidRuleFile` | Unsafe ruleset name (path traversal) or malformed JSON in `FileRuleProvider` | Use plain ruleset names and ensure the file contains a flat JSON object of string values |
| `slugify.ErrRegexpTimeout` | Backtracking custom regex exceeded `RegexpTimeout` | Simplify the regular expression or raise `WithRegexpTimeout` |
| `slugify.ErrInputTooLong` | Input string exceeds `MaxInputBytes` | Truncate untrusted input or configure `WithMaxInputBytes` |

`Slugify(input, separator...)` is a convenience method for valid, already-configured instances; when an error occurs (such as exceeding `MaxInputBytes`), it returns `""`. Use `SlugifyWithOptions` whenever you want to inspect and handle errors explicitly.
