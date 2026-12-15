package laravelslugify_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/bowerbird-si/laravel-go-slugify"
	"github.com/bowerbird-si/laravel-go-slugify/laravelslugify"
)

type laravelFixtureFile struct {
	Cases []struct {
		ID string `json:"id"`
		In struct {
			Action      string `json:"action"`
			Input       string `json:"input"`
			CallOptions any    `json:"call_options"`
			FollowUp    *struct {
				Input string `json:"input"`
			} `json:"follow_up"`
		} `json:"in"`
		Out struct {
			Provides     []string `json:"provides"`
			SameInstance bool     `json:"same_instance"`
			Slug         string   `json:"slug"`
			FollowUpSlug string   `json:"follow_up_slug"`
		} `json:"out"`
	} `json:"cases"`
}

func TestConformanceLaravelFixtures(t *testing.T) {
	t.Parallel()

	path := filepath.Join("..", "testdata", "conformance", "laravel.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var ff laravelFixtureFile
	if err := json.Unmarshal(data, &ff); err != nil {
		t.Fatalf("unmarshal %s: %v", path, err)
	}
	if len(ff.Cases) == 0 {
		t.Fatal("laravel.json has no cases")
	}

	for _, tc := range ff.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			t.Parallel()
			app := bootApp(t, testOptions(nil, laravelslugify.New()))
			ctx := app.Context(t.Context())

			switch tc.In.Action {
			case "provides":
				svc, ok := laravelslugify.Lookup(ctx)
				if !ok || svc == nil {
					t.Fatal("expected laravelslugify.Service to be registered")
				}
				if len(tc.Out.Provides) != 1 || tc.Out.Provides[0] != "slugify" {
					t.Fatalf("unexpected fixture provides: %v", tc.Out.Provides)
				}

			case "singleton":
				first := laravelslugify.From(ctx)
				second := laravelslugify.From(ctx)
				if (first == second) != tc.Out.SameInstance {
					t.Errorf("same_instance = %t, want %t", first == second, tc.Out.SameInstance)
				}
				if got := first.Slugify(tc.In.Input); got != tc.Out.Slug {
					t.Errorf("slug = %q, want %q", got, tc.Out.Slug)
				}

			case "facade":
				var (
					got string
					err error
				)
				switch co := tc.In.CallOptions.(type) {
				case nil:
					got = laravelslugify.Slugify(ctx, tc.In.Input)
				case string:
					got = laravelslugify.Slugify(ctx, tc.In.Input, co)
				case map[string]any:
					var opts []slugify.Option
					if rs, ok := co["ruleset"].(string); ok {
						opts = append(opts, slugify.WithRuleSet(rs))
					}
					if sep, ok := co["separator"].(string); ok {
						opts = append(opts, slugify.WithSeparator(sep))
					}
					got, err = laravelslugify.SlugifyWithOptions(ctx, tc.In.Input, opts...)
					if err != nil {
						t.Fatalf("SlugifyWithOptions: %v", err)
					}
				default:
					t.Fatalf("unexpected call_options type %T", tc.In.CallOptions)
				}
				if got != tc.Out.Slug {
					t.Errorf("slug = %q, want %q", got, tc.Out.Slug)
				}
				if tc.In.FollowUp != nil {
					if followGot := laravelslugify.Slugify(ctx, tc.In.FollowUp.Input); followGot != tc.Out.FollowUpSlug {
						t.Errorf("follow_up_slug = %q, want %q", followGot, tc.Out.FollowUpSlug)
					}
				}

			default:
				t.Fatalf("unknown laravel fixture action %q", tc.In.Action)
			}
		})
	}
}
