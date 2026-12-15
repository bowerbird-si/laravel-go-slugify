# Troubleshooting

Diagnose unexpected transliterations, regular expression errors, ruleset lookup failures, and Laravel for Go setup mistakes in laravel-go-slugify.

## German umlauts produce `ae`/`oe`/`ue` instead of `a`/`o`/`u`

- **Symptom:** `Default().Slugify("für")` returns `"fuer"` instead of `"fur"`.
- **Cause:** The default ruleset order places `german` after `turkish`, matching `cocur/slugify`'s precedence rules.
- **Fix:** Pass `slugify.WithRuleSet("turkish")` to `SlugifyWithOptions` for a single call, or construct with `slugify.New(slugify.WithRuleSets("default", "turkish"))`.

## CamelCase input is not split when using `WithLowercaseAfterRegexp`

- **Symptom:** `SlugifyWithOptions("FooBar", slugify.WithRegexpPattern("/(?<=[[:^upper:]])(?=[[:upper:]])/"), slugify.WithSeparator("_"))` returns `"foobar"` instead of `"foo_bar"`.
- **Cause:** `lowercase_after_regexp` defaults to `false`, so the string is lowercased before the regular expression runs.
- **Fix:** Pass `slugify.WithLowercaseAfterRegexp(true)` alongside `slugify.WithLowercase(true)`.

## `ErrUnknownRuleSet` returned from `New`, `ActivateRuleSet`, or `SlugifyWithOptions`

- **Symptom:** An error matching `errors.Is(err, slugify.ErrUnknownRuleSet)` is returned.
- **Cause:** The requested ruleset name is misspelled, does not exist in `slugify.AvailableRuleSets()`, or its `<name>.json` file is missing from a `FileRuleProvider`.
- **Fix:** Verify the ruleset name against `slugify.AvailableRuleSets()` (names are lowercase, such as `"portuguese-brazil"` and `"custom-fonts"`), or check that `<name>.json` exists in your custom provider.

## `ErrInvalidRegexp` when passing a custom pattern

- **Symptom:** `slugify.New(slugify.WithRegexpPattern(...))` or `laravel.New(...)` fails with `slugify.ErrInvalidRegexp`.
- **Cause:** The pattern is empty, has unbalanced brackets, uses an unsupported PCRE modifier (such as `/e`), or combines PCRE `/U` (ungreedy) with a backtracking lookaround pattern.
- **Fix:** Check the pattern syntax, remove unsupported modifiers, or precompile a Go RE2 expression with `regexp.Compile` and pass it to `slugify.WithRegexp`.

## `ErrInvalidRuleFile` from `FileRuleProvider`

- **Symptom:** `FileRuleProvider.Rules(name)` fails with `slugify.ErrInvalidRuleFile`.
- **Cause:** Either `name` contains a disallowed path character (`/`, `\`, `:`, `..`, or NUL), or the `<name>.json` file is not a valid JSON object mapping strings to strings.
- **Fix:** Pass a bare ruleset name (for example `"german"`, not `"./german.json"`), and verify that the JSON file contains a flat string-to-string object such as `{"ä": "a"}`.

## `ErrInputTooLong` or `ErrRegexpTimeout`

- **Symptom:** `SlugifyWithOptions` returns `ErrInputTooLong` or `ErrRegexpTimeout`, or `Slugify` returns `""`.
- **Cause:** Input exceeded `MaxInputBytes` (default `16 MiB`), or a custom backtracking regular expression took longer than `RegexpTimeout` (default `2s`).
- **Fix:** Raise or disable the input cap with `WithMaxInputBytes(0)` (or `SLUGIFY_MAX_INPUT_BYTES=0`), and simplify backtracking custom patterns or raise `WithRegexpTimeout`.

## `laravelslugify.From(ctx)` panics

- **Symptom:** `laravelslugify.From(ctx)` panics with a missing service error.
- **Cause:** `laravelslugify.New()` was not added to `laravel.Options.Packages`, or `ctx` is a bare `context.Background()` rather than an application or request context.
- **Fix:** Add `laravelslugify.New()` to `laravel.Options.Packages` and pass `app.Context(ctx)` or `req.Context()`, or use `laravelslugify.Lookup(ctx)` / `laravelslugify.Slugify(ctx, input)` when the service is optional.
