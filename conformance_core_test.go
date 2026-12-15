package slugify_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-slugify"
)

type fixtureManifest struct {
	Files      map[string]int `json:"files"`
	TotalCases int            `json:"total_cases"`
}

type fixtureFile struct {
	Group string        `json:"group"`
	Cases []fixtureCase `json:"cases"`
}

type fixtureCase struct {
	ID  string          `json:"id"`
	In  fixtureInput    `json:"in"`
	Out json.RawMessage `json:"out"`
}

type fixtureInput struct {
	ID                 string                       `json:"id"`
	Fn                 string                       `json:"fn"`
	UseCreate          bool                         `json:"use_create"`
	Input              string                       `json:"input"`
	InputRepeat        int                          `json:"input_repeat"`
	HashOutput         bool                         `json:"hash_output"`
	ConstructorOptions map[string]any               `json:"constructor_options"`
	CallOptions        any                          `json:"call_options"`
	ActivateRuleSets   []string                     `json:"activate_rulesets"`
	AddRule            [][2]string                  `json:"add_rule"`
	AddRules           map[string]string            `json:"add_rules"`
	FollowUp           *fixtureFollowUp             `json:"follow_up"`
	Files              map[string]map[string]string `json:"files"`
	Mode               string                       `json:"mode"`
	RuleSet            string                       `json:"ruleset"`
}

type fixtureFollowUp struct {
	Input string `json:"input"`
}

type slugOut struct {
	Slug         string `json:"slug"`
	FollowUpSlug string `json:"follow_up_slug"`
	SlugSHA256   string `json:"slug_sha256"`
	SlugLen      int    `json:"slug_len"`
	SlugPrefix   string `json:"slug_prefix"`
	SlugSuffix   string `json:"slug_suffix"`
}

type errorOut struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

type metaOut struct {
	ConstLowercaseNumbersDashes string         `json:"const_lowercase_numbers_dashes"`
	RuleSetCount                int            `json:"ruleset_count"`
	RuleSets                    map[string]int `json:"rulesets"`
}

func loadFixtureFile(t *testing.T, name string) fixtureFile {
	t.Helper()
	path := filepath.Join("testdata", "conformance", name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var f fixtureFile
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatalf("unmarshal %s: %v", path, err)
	}
	if len(f.Cases) == 0 {
		t.Fatalf("%s has no cases", path)
	}
	return f
}

func buildOptionsFromMap(t *testing.T, raw map[string]any) []slugify.Option {
	t.Helper()
	if len(raw) == 0 {
		return nil
	}
	var opts []slugify.Option
	for k, v := range raw {
		switch k {
		case "separator":
			opts = append(opts, slugify.WithSeparator(v.(string)))
		case "lowercase":
			opts = append(opts, slugify.WithLowercase(v.(bool)))
		case "lowercase_after_regexp":
			opts = append(opts, slugify.WithLowercaseAfterRegexp(v.(bool)))
		case "trim":
			opts = append(opts, slugify.WithTrim(v.(bool)))
		case "strip_tags":
			opts = append(opts, slugify.WithStripTags(v.(bool)))
		case "regexp":
			opts = append(opts, slugify.WithRegexpPattern(v.(string)))
		case "ruleset":
			opts = append(opts, slugify.WithRuleSet(v.(string)))
		case "rulesets":
			arr, ok := v.([]any)
			if !ok {
				t.Fatalf("rulesets must be array, got %T", v)
			}
			names := make([]string, len(arr))
			for i, item := range arr {
				names[i] = item.(string)
			}
			opts = append(opts, slugify.WithRuleSets(names...))
		default:
			t.Fatalf("unhandled fixture option key %q", k)
		}
	}
	return opts
}

func runCoreFixtureCase(t *testing.T, tc fixtureCase) {
	t.Helper()

	switch tc.In.Fn {
	case "slugify", "file_provider":
		var ctorOpts []slugify.Option
		if tc.In.Fn == "file_provider" {
			dir := t.TempDir()
			for name, rules := range tc.In.Files {
				payload, err := json.Marshal(rules)
				if err != nil {
					t.Fatalf("marshal %s.json: %v", name, err)
				}
				if err := os.WriteFile(filepath.Join(dir, name+".json"), payload, 0o600); err != nil {
					t.Fatalf("write %s.json: %v", name, err)
				}
			}
			ctorOpts = append(ctorOpts, slugify.WithRuleProvider(slugify.NewFileRuleProvider(dir)))
		}
		ctorOpts = append(ctorOpts, buildOptionsFromMap(t, tc.In.ConstructorOptions)...)

		s, err := slugify.New(ctorOpts...)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		for _, rs := range tc.In.ActivateRuleSets {
			if err := s.ActivateRuleSet(rs); err != nil {
				t.Fatalf("ActivateRuleSet(%q): %v", rs, err)
			}
		}
		if len(tc.In.AddRules) > 0 {
			s.AddRules(tc.In.AddRules)
		}
		for _, pair := range tc.In.AddRule {
			s.AddRule(pair[0], pair[1])
		}

		input := tc.In.Input
		if tc.In.InputRepeat > 1 {
			input = strings.Repeat(input, tc.In.InputRepeat)
		}

		var got string
		switch co := tc.In.CallOptions.(type) {
		case nil:
			got = s.Slugify(input)
		case string:
			got = s.Slugify(input, co)
		case map[string]any:
			got, err = s.SlugifyWithOptions(input, buildOptionsFromMap(t, co)...)
			if err != nil {
				t.Fatalf("SlugifyWithOptions: %v", err)
			}
		default:
			t.Fatalf("unexpected call_options type %T", tc.In.CallOptions)
		}

		var want slugOut
		if err := json.Unmarshal(tc.Out, &want); err != nil {
			t.Fatalf("unmarshal slugOut: %v", err)
		}
		if tc.In.HashOutput {
			sum := sha256.Sum256([]byte(got))
			gotHash := hex.EncodeToString(sum[:])
			if gotHash != want.SlugSHA256 {
				t.Errorf("slug_sha256 = %q, want %q", gotHash, want.SlugSHA256)
			}
			if len(got) != want.SlugLen {
				t.Errorf("slug_len = %d, want %d", len(got), want.SlugLen)
			}
			if !strings.HasPrefix(got, want.SlugPrefix) {
				t.Errorf("slug does not start with %q", want.SlugPrefix)
			}
			if !strings.HasSuffix(got, want.SlugSuffix) {
				t.Errorf("slug does not end with %q", want.SlugSuffix)
			}
		} else if got != want.Slug {
			t.Errorf("slug = %q, want %q", got, want.Slug)
		}
		if tc.In.FollowUp != nil {
			followGot := s.Slugify(tc.In.FollowUp.Input)
			if followGot != want.FollowUpSlug {
				t.Errorf("follow_up_slug = %q, want %q", followGot, want.FollowUpSlug)
			}
		}

	case "unknown_ruleset":
		var want errorOut
		if err := json.Unmarshal(tc.Out, &want); err != nil {
			t.Fatalf("unmarshal errorOut: %v", err)
		}
		if want.Error != "OutOfBoundsException" {
			t.Fatalf("unexpected expected error %q", want.Error)
		}
		var err error
		switch tc.In.Mode {
		case "construct":
			_, err = slugify.New(slugify.WithRuleSets(tc.In.RuleSet))
		case "activate":
			s := slugify.Default()
			err = s.ActivateRuleSet(tc.In.RuleSet)
		case "per_call":
			s := slugify.Default()
			_, err = s.SlugifyWithOptions("test", slugify.WithRuleSet(tc.In.RuleSet))
		case "provider":
			_, err = slugify.NewDefaultRuleProvider().Rules(tc.In.RuleSet)
		default:
			t.Fatalf("unknown mode %q", tc.In.Mode)
		}
		if !errors.Is(err, slugify.ErrUnknownRuleSet) {
			t.Errorf("mode %q: got err %v, want ErrUnknownRuleSet", tc.In.Mode, err)
		}

	case "default_provider_meta":
		var want metaOut
		if err := json.Unmarshal(tc.Out, &want); err != nil {
			t.Fatalf("unmarshal metaOut: %v", err)
		}
		if slugify.LowercaseNumbersDashes != want.ConstLowercaseNumbersDashes {
			t.Errorf("LowercaseNumbersDashes = %q, want %q", slugify.LowercaseNumbersDashes, want.ConstLowercaseNumbersDashes)
		}
		dp := slugify.NewDefaultRuleProvider()
		names := dp.RuleSets()
		if len(names) != want.RuleSetCount {
			t.Fatalf("ruleset count = %d, want %d", len(names), want.RuleSetCount)
		}
		for name, wantCount := range want.RuleSets {
			rules, err := dp.Rules(name)
			if err != nil {
				t.Errorf("Rules(%q): %v", name, err)
				continue
			}
			if len(rules) != wantCount {
				t.Errorf("Rules(%q) len = %d, want %d", name, len(rules), wantCount)
			}
		}

	default:
		t.Fatalf("unsupported fixture fn %q", tc.In.Fn)
	}
}

func TestConformanceManifestCounts(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(filepath.Join("testdata", "conformance", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m fixtureManifest
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	sum := 0
	for file, count := range m.Files {
		ff := loadFixtureFile(t, file)
		if len(ff.Cases) != count {
			t.Errorf("%s: got %d cases, manifest claims %d", file, len(ff.Cases), count)
		}
		sum += len(ff.Cases)
	}
	if sum != m.TotalCases {
		t.Fatalf("total cases = %d, manifest claims %d", sum, m.TotalCases)
	}
}

func TestConformanceDefaultFixtures(t *testing.T) {
	t.Parallel()
	ff := loadFixtureFile(t, "default.json")
	for _, tc := range ff.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			t.Parallel()
			runCoreFixtureCase(t, tc)
		})
	}
}

func TestConformanceOptionsFixtures(t *testing.T) {
	t.Parallel()
	ff := loadFixtureFile(t, "options.json")
	for _, tc := range ff.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			t.Parallel()
			runCoreFixtureCase(t, tc)
		})
	}
}

func TestConformanceRuleSetsFixtures(t *testing.T) {
	t.Parallel()
	ff := loadFixtureFile(t, "rulesets.json")
	for _, tc := range ff.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			t.Parallel()
			runCoreFixtureCase(t, tc)
		})
	}
}

func TestConformanceCustomRulesFixtures(t *testing.T) {
	t.Parallel()
	ff := loadFixtureFile(t, "custom_rules.json")
	for _, tc := range ff.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			t.Parallel()
			runCoreFixtureCase(t, tc)
		})
	}
}
