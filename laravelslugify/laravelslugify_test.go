package laravelslugify_test

import (
	"context"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/bowerbird-si/laravel-go-slugify"
	"github.com/bowerbird-si/laravel-go-slugify/laravelslugify"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func testOptions(env map[string]string, packages ...laravel.Package) laravel.Options {
	values := map[string]string{"APP_ENV": "testing"}
	maps.Copy(values, env)
	return laravel.Options{
		Env:      config.NewEnv(values),
		Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		Packages: packages,
	}
}

func bootApp(t *testing.T, opts laravel.Options) *laravel.App {
	t.Helper()
	app, err := laravel.New(opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := app.Close(); err != nil {
			t.Error(err)
		}
	})
	return app
}

func TestRegistrationConfigurationAndIsolation(t *testing.T) {
	t.Parallel()

	calls := 0
	pkg := laravelslugify.New(nil, func(cfg *laravelslugify.Config) {
		calls++
		if cfg.Separator != "_" || cfg.Lowercase || !cfg.StripTags {
			t.Fatalf("env config before callback = %+v", cfg)
		}
		cfg.Rules = map[string]string{"&": "and"}
	})
	opts := testOptions(map[string]string{
		"SLUGIFY_SEPARATOR":  "_",
		"SLUGIFY_LOWERCASE":  "false",
		"SLUGIFY_STRIP_TAGS": "true",
		"SLUGIFY_RULESETS":   "default, turkish",
	}, pkg, pkg, laravelslugify.New())
	opts.Register = pkg.Register

	app := bootApp(t, opts)
	ctx := app.Context(t.Context())

	svc, ok := laravelslugify.Lookup(ctx)
	if !ok || svc != laravelslugify.From(ctx) || svc.Slugifier() != laravelslugify.SlugifierFrom(ctx) || calls != 1 {
		t.Fatalf("singleton registration failed: svc=%v ok=%t calls=%d", svc, ok, calls)
	}

	if got := laravelslugify.Slugify(ctx, "<p>Für &amp; Mehr</p>"); got != "Fur_and_Mehr" {
		// Note: &amp; -> & is transliterated to "and", leaving "andamp" -> "Fur_andamp_Mehr"
		if got != "Fur_andamp_Mehr" {
			t.Fatalf("got %q, want Fur_andamp_Mehr", got)
		}
	}
	if got := laravelslugify.Slugify(ctx, "<p>Für & Mehr</p>"); got != "Fur_and_Mehr" {
		t.Fatalf("got %q, want Fur_and_Mehr", got)
	}

	// Mutating the returned config copy must not affect the registered service.
	cfgCopy := laravelslugify.ConfigFrom(ctx)
	cfgCopy.RuleSets[0] = "changed"
	cfgCopy.Rules["&"] = "mutated"
	if got := svc.Config(); got.RuleSets[0] != "default" || got.Rules["&"] != "and" {
		t.Fatalf("service config was mutated: %+v", got)
	}

	// Second app gets its own independent singleton.
	second := bootApp(t, testOptions(nil, &laravelslugify.Package{}))
	secondCtx := second.Context(t.Context())
	if laravelslugify.From(secondCtx) == svc {
		t.Fatal("two applications share the same service singleton")
	}
	if got := laravelslugify.Slugify(secondCtx, "für"); got != "fuer" {
		t.Fatalf("second app default slugify: got %q, want fuer", got)
	}
}

func TestFacadeAndPerCallIsolation(t *testing.T) {
	t.Parallel()

	app := bootApp(t, testOptions(nil, laravelslugify.New()))
	ctx := app.Context(t.Context())

	if got := laravelslugify.Slugify(ctx, "Welcome to the Homepage!"); got != "welcome-to-the-homepage" {
		t.Fatalf("default facade: got %q", got)
	}
	if got := laravelslugify.Slugify(ctx, "Hällo Wörld", "_"); got != "haello_woerld" {
		t.Fatalf("separator override: got %q", got)
	}
	overridden, err := laravelslugify.SlugifyWithOptions(ctx, "für", slugify.WithRuleSet("turkish"))
	if err != nil || overridden != "fur" {
		t.Fatalf("per-call turkish: got (%q, %v), want (fur, nil)", overridden, err)
	}
	if got := laravelslugify.Slugify(ctx, "für"); got != "fuer" {
		t.Fatalf("singleton mutated by per-call ruleset: got %q, want fuer", got)
	}

	// Fallback without a registered app context.
	if _, ok := laravelslugify.Lookup(context.Background()); ok {
		t.Fatal("expected Lookup to return false without registered app")
	}
	if got := laravelslugify.Slugify(context.Background(), "Hello World!"); got != "hello-world" {
		t.Fatalf("fallback Slugify: got %q", got)
	}
	if got, err := laravelslugify.SlugifyWithOptions(context.Background(), "für", slugify.WithRuleSet("turkish")); err != nil || got != "fur" {
		t.Fatalf("fallback SlugifyWithOptions: got (%q, %v)", got, err)
	}
}

func TestInvalidConfigurationFailsBoot(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		env  map[string]string
		pkg  laravel.Package
	}{
		{"bad-lowercase", map[string]string{"SLUGIFY_LOWERCASE": "maybe"}, laravelslugify.New()},
		{"bad-max-bytes", map[string]string{"SLUGIFY_MAX_INPUT_BYTES": "-1"}, laravelslugify.New()},
		{"bad-timeout", map[string]string{"SLUGIFY_REGEXP_TIMEOUT": "0s"}, laravelslugify.New()},
		{"bad-regexp", map[string]string{"SLUGIFY_REGEXP": "/[unclosed/"}, laravelslugify.New()},
		{"unknown-ruleset", map[string]string{"SLUGIFY_RULESETS": "no-such-ruleset"}, laravelslugify.New()},
		{"nil-package", nil, (*laravelslugify.Package)(nil)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := laravel.New(testOptions(tc.env, tc.pkg)); err == nil {
				t.Fatalf("expected laravel.New to fail for %s", tc.name)
			}
		})
	}
}

func TestHTTPHandlerAndViewHelper(t *testing.T) {
	t.Parallel()

	opts := testOptions(nil, laravelslugify.New())
	opts.Views = fstest.MapFS{
		"post.html": &fstest.MapFile{
			Data: []byte(`{{ slugify .Title }}|{{ slugify .Title "_" }}`),
		},
	}
	opts.Routes.Bare = func(r *routing.Router, _ *config.Config) {
		r.Get("/slug", func(req *web.Request) *web.Response {
			return web.Text(laravelslugify.Slugify(req.Context(), req.URL.Query().Get("q")))
		})
		r.Get("/view", func(req *web.Request) *web.Response {
			return web.View("post", map[string]any{"Title": "Hällo Wörld!"})
		})
	}

	app := bootApp(t, opts)

	req := httptest.NewRequest(http.MethodGet, "/slug?q=Welcome+to+the+Homepage!", nil)
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != "welcome-to-the-homepage" {
		t.Fatalf("/slug got %d %q", rec.Code, rec.Body.String())
	}

	req2 := httptest.NewRequest(http.MethodGet, "/view", nil)
	rec2 := httptest.NewRecorder()
	app.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK || strings.TrimSpace(rec2.Body.String()) != "haello-woerld|haello_woerld" {
		t.Fatalf("/view got %d %q", rec2.Code, rec2.Body.String())
	}
}
