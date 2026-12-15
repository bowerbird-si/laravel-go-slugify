package laravelslugify_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/bowerbird-si/laravel-go-slugify"
	"github.com/bowerbird-si/laravel-go-slugify/laravelslugify"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func TestCookbookRecipes(t *testing.T) {
	t.Parallel()

	t.Run("handler-and-template", func(t *testing.T) {
		t.Parallel()
		opts := testOptions(nil, laravelslugify.New())
		opts.Views = fstest.MapFS{
			"article.html": &fstest.MapFile{
				Data: []byte(`<a href="/posts/{{ slugify .Title }}">{{ .Title }}</a>`),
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
		app := bootApp(t, opts)

		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/slug?title=Hello+World!", nil))
		if rec.Code != http.StatusOK || rec.Body.String() != "hello-world" {
			t.Fatalf("/api/slug = %d %q", rec.Code, rec.Body.String())
		}

		rec2 := httptest.NewRecorder()
		app.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/articles/preview", nil))
		want := `<a href="/posts/ueber-grosse-aepfel">Über große Äpfel!</a>`
		if rec2.Code != http.StatusOK || strings.TrimSpace(rec2.Body.String()) != want {
			t.Fatalf("/articles/preview = %d %q, want %q", rec2.Code, rec2.Body.String(), want)
		}
	})

	t.Run("locale-specific-slug", func(t *testing.T) {
		t.Parallel()
		app := bootApp(t, testOptions(nil, laravelslugify.New()))
		ctx := app.Context(t.Context())
		slugForLocale := func(ctx context.Context, locale, title string) (string, error) {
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
		gotTR, err := slugForLocale(ctx, "tr", "für")
		if err != nil || gotTR != "fur" {
			t.Fatalf("tr: got (%q, %v), want (fur, nil)", gotTR, err)
		}
		gotDE, err := slugForLocale(ctx, "de", "für")
		if err != nil || gotDE != "fuer" {
			t.Fatalf("de: got (%q, %v), want (fuer, nil)", gotDE, err)
		}
	})

	t.Run("camel-case", func(t *testing.T) {
		t.Parallel()
		s, err := slugify.New(
			slugify.WithRegexpPattern(`/(?<=[[:^upper:]])(?=[[:upper:]])/`),
			slugify.WithLowercase(true),
			slugify.WithLowercaseAfterRegexp(true),
			slugify.WithSeparator("_"),
		)
		if err != nil {
			t.Fatal(err)
		}
		if got := s.Slugify("FooBarBaz"); got != "foo_bar_baz" {
			t.Fatalf("got %q, want foo_bar_baz", got)
		}
	})

	t.Run("strip-tags", func(t *testing.T) {
		t.Parallel()
		s, err := slugify.New(slugify.WithStripTags(true))
		if err != nil {
			t.Fatal(err)
		}
		input := `<p>Release</p><!-- draft --> <a href="#notes">Notes &amp; Guide</a>`
		if got := s.Slugify(input); got != "release-notes-amp-guide" {
			t.Fatalf("got %q, want release-notes-amp-guide", got)
		}
	})

	t.Run("embedded-rulesets", func(t *testing.T) {
		t.Parallel()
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
			t.Fatal(err)
		}
		if got := s.Slugify("Coffee & Tea™ — 5€"); got != "coffee-and-tea-5eur" {
			t.Fatalf("got %q, want coffee-and-tea-5eur", got)
		}
	})
}
