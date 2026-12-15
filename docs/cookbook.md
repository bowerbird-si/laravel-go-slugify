# Cookbook

Task-oriented recipes for building multilingual URL slugs in Laravel for Go handlers, templates, camelCase identifiers, HTML inputs, and embedded ruleset files.

## 1. Generate slugs in HTTP handlers and templates

**Goal:** Register `laravelslugify` once at boot and generate URL slugs in both route handlers and HTML templates using the `slugify` view helper.

**Setup:** Import `github.com/bowerbird-si/laravel-go-slugify/laravelslugify` and add `laravelslugify.New()` to `laravel.Options.Packages`.

**Complete code:**

```go
opts := laravel.Options{
	Env: config.NewEnv(map[string]string{"APP_ENV": "testing"}),
	Packages: []laravel.Package{
		laravelslugify.New(),
	},
	Views: fstest.MapFS{
		"article.html": &fstest.MapFile{
			Data: []byte(`<a href="/posts/{{ slugify .Title }}">{{ .Title }}</a>`),
		},
	},
}
opts.Routes.Bare = func(r *routing.Router, _ *config.Config) {
	r.Get("/api/slug", func(req *web.Request) *web.Response {
		title := req.URL.Query().Get("title")
		return web.Text(laravelslugify.Slugify(req.Context(), title))
	})
	r.Get("/articles/preview", func(req *web.Request) *web.Response {
		return web.View("article", map[string]any{"Title": "Über große Äpfel!"})
	})
}
```

**How it works and pitfalls:**

- `laravelslugify.New()` registers one thread-safe `*laravelslugify.Service` per application and installs `slugify` in `app.ViewFuncs`.
- The template helper accepts either one argument (`{{ slugify .Title }}`) or two (`{{ slugify .Title "_" }}`).
- `laravelslugify.Slugify(ctx, ...)` falls back to `slugify.Default()` if called outside a registered application context, while `laravelslugify.From(ctx)` panics to surface wiring mistakes early.

## 2. Generate locale-specific slugs without mutating the singleton

**Goal:** Produce Turkish or Danish slugs for localized routes while keeping the application's default German-first ruleset intact for concurrent requests.

**Setup:** Keep the default `laravelslugify.New()` registration and map request locales to bundled ruleset names.

**Complete code:**

```go
func slugForLocale(ctx context.Context, locale, title string) (string, error) {
	rulesets := map[string]string{
		"tr": "turkish",
		"da": "danish",
		"sv": "swedish",
	}
	if rs, ok := rulesets[locale]; ok {
		return laravelslugify.SlugifyWithOptions(ctx, title, slugify.WithRuleSet(rs))
	}
	return laravelslugify.SlugifyWithOptions(ctx, title)
}
```

**How it works and pitfalls:**

- Never call `laravelslugify.SlugifierFrom(ctx).ActivateRuleSet(...)` inside a request handler: that mutates the shared singleton for every subsequent request.
- `slugify.WithRuleSet(rs)` overlays `rs` onto a snapshot of the active rules for that call only, leaving the singleton unchanged.
- Validate the locale against an allowlist before passing it to `WithRuleSet`; unknown ruleset names return an error wrapping `slugify.ErrUnknownRuleSet`.

## 3. Split camelCase identifiers with `lowercase_after_regexp`

**Goal:** Convert camelCase or PascalCase names such as `FooBarBaz` into `foo_bar_baz`.

**Setup:** Core `slugify` package only.

**Complete code:**

```go
s, err := slugify.New(
	slugify.WithRegexpPattern(`/(?<=[[:^upper:]])(?=[[:upper:]])/`),
	slugify.WithLowercase(true),
	slugify.WithLowercaseAfterRegexp(true),
	slugify.WithSeparator("_"),
)
if err != nil {
	panic(err)
}
fmt.Println(s.Slugify("FooBarBaz")) // foo_bar_baz
```

**How it works and pitfalls:**

- By default, `slugify` lowercases the string before applying the regular expression (`lowercase_after_regexp = false`), so `FooBarBaz` becomes `foobarbaz` before the regex sees any uppercase letters.
- Setting `WithLowercaseAfterRegexp(true)` runs the lookaround regex first (`Foo_Bar_Baz`) and lowercases afterward (`foo_bar_baz`).
- Because lookbehind and lookahead are outside RE2, `slugify` automatically evaluates this pattern with its PCRE fallback engine bounded by `WithRegexpTimeout`.

## 4. Strip HTML markup from rich titles

**Goal:** Turn HTML headings containing inline links and comments into clean slugs without tag names leaking into the URL.

**Setup:** Core `slugify` package or `SLUGIFY_STRIP_TAGS=true` in Laravel for Go.

**Complete code:**

```go
s, err := slugify.New(slugify.WithStripTags(true))
if err != nil {
	panic(err)
}
input := `<p>Release</p><!-- draft --> <a href="#notes">Notes &amp; Guide</a>`
fmt.Println(s.Slugify(input)) // release-notes-amp-guide
```

**How it works and pitfalls:**

- Tag stripping runs before transliteration and regex replacement, matching PHP's `strip_tags()`.
- `<script>` and `<style>` tags have their tags removed while keeping inner text, matching PHP's `strip_tags()`. Do not use `WithStripTags` as an HTML sanitizer for rendering untrusted markup.
- An unclosed `<tag` at the end of a string is stripped through end of input, whereas `<` followed by whitespace (as in `a < b`) is kept as text.

## 5. Load custom rulesets from embedded JSON files

**Goal:** Ship domain-specific transliteration tables inside your binary using Go's `embed.FS` and `slugify.NewFSRuleProvider`.

**Setup:** Core `slugify` package and an `io/fs.FS` containing `<name>.json` files.

**Complete code:**

```go
fsys := fstest.MapFS{
	"brand.json": &fstest.MapFile{
		Data: []byte(`{"&": "and", "™": "", "€": "eur"}`),
	},
}

provider := slugify.NewFSRuleProvider(fsys)
s, err := slugify.New(
	slugify.WithRuleProvider(provider),
	slugify.WithRuleSets("brand"),
)
if err != nil {
	panic(err)
}
fmt.Println(s.Slugify("Coffee & Tea™ — 5€")) // coffee-and-tea-5eur
```

**How it works and pitfalls:**

- In production, pass an `embed.FS` (or `fs.Sub(embedded, "rules")`) to `NewFSRuleProvider`, or pass a directory path to `NewFileRuleProvider`.
- When you replace the provider, only rulesets provided by that provider can be activated through `WithRuleSets` or `WithRuleSet`. Combine custom rules with built-in rulesets by constructing with the default provider and calling `AddRules`, or by wrapping `DefaultRuleProvider` in your own `RuleProvider`.
