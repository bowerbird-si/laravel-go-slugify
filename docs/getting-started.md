# Getting started

Install laravel-go-slugify, generate slugs with the framework-free core package, and register the Laravel for Go service provider in under five minutes.

## Prerequisites

- Go 1.27 or newer.
- Optional: Laravel for Go (`go.laravel.com` v0.4.0) when using the `laravelslugify` adapter package.

## Install

```shellscript
go get github.com/bowerbird-si/laravel-go-slugify
```

## Generate your first slug

The root `slugify` package has no dependency on Laravel for Go. Create a default instance with `slugify.Default()` and call `Slugify`:

```go
package main

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-slugify"
)

func main() {
	s := slugify.Default()
	fmt.Println(s.Slugify("Hello World!"))
	fmt.Println(s.Slugify("Hällo Wörld!", "_"))
}
```

Output:

```text
hello-world
haello_woerld
```

`slugify.Default()` activates the 21 default language rulesets in the same precedence order as `cocur/slugify`, uses `"-"` as the separator, lowercases the result, and trims complete leading and trailing separators.

## Register the Laravel for Go adapter

Add `laravelslugify.New()` to `laravel.Options.Packages` to install the application singleton and register the `slugify` template helper:

```go
app, err := laravel.New(laravel.Options{
	Packages: []laravel.Package{
		laravelslugify.New(),
	},
})
if err != nil {
	panic(err)
}
defer func() { _ = app.Close() }()

ctx := app.Context(context.Background())
fmt.Println(laravelslugify.Slugify(ctx, "Welcome to the Homepage!"))

turkish, err := laravelslugify.SlugifyWithOptions(ctx, "für", slugify.WithRuleSet("turkish"))
if err != nil {
	panic(err)
}
fmt.Println(turkish)
```

Output:

```text
welcome-to-the-homepage
fur
```

The per-call `slugify.WithRuleSet("turkish")` option overrides the ruleset for one call without mutating the shared application singleton.

## Next

- Read [Rulesets and providers](rulesets.md) to activate language rulesets or load JSON rule files.
- Read [Configuration and reference](configuration.md) for all options, `SLUGIFY_*` environment variables, and error sentinels.
- Read [Cookbook](cookbook.md) for full handler, view, and custom provider recipes.
