package laravelslugify_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"

	"github.com/bowerbird-si/laravel-go-slugify"
	"github.com/bowerbird-si/laravel-go-slugify/laravelslugify"
	laravel "go.laravel.com"
	"go.laravel.com/config"
)

func Example() {
	app, err := laravel.New(laravel.Options{
		Env:    config.NewEnv(map[string]string{"APP_ENV": "testing"}),
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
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
	// Output:
	// welcome-to-the-homepage
	// fur
}
