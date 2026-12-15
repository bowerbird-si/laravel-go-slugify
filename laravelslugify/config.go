package laravelslugify

import (
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bowerbird-si/laravel-go-slugify"
	"go.laravel.com/config"
)

// Config holds the Laravel for Go settings used to construct the application's
// [slugify.Slugify] singleton. [New] reads SLUGIFY_* environment variables
// first, then runs each configure callback in order.
type Config struct {
	// Separator is the separator string between words (SLUGIFY_SEPARATOR, default "-").
	Separator string

	// Lowercase controls whether output is lowercased (SLUGIFY_LOWERCASE, default true).
	Lowercase bool

	// LowercaseAfterRegexp controls whether lowercasing runs after the regular
	// expression replacement (SLUGIFY_LOWERCASE_AFTER_REGEXP, default false).
	LowercaseAfterRegexp bool

	// Trim removes complete leading and trailing separator occurrences
	// (SLUGIFY_TRIM, default true).
	Trim bool

	// StripTags removes HTML and PHP tags before transliteration
	// (SLUGIFY_STRIP_TAGS, default false).
	StripTags bool

	// Regexp is the regular expression pattern replacing non-matching runs
	// (SLUGIFY_REGEXP, default slugify.LowercaseNumbersDashes).
	Regexp string

	// RuleSets is the ordered list of rulesets activated on startup
	// (SLUGIFY_RULESETS, comma-separated, default slugify.DefaultRuleSets()).
	// An explicit empty slice activates no built-in rulesets.
	RuleSets []string

	// Rules holds additional custom character transliteration rules applied
	// after RuleSets.
	Rules map[string]string

	// Provider supplies named rulesets. When nil, slugify.NewDefaultRuleProvider()
	// is used.
	Provider slugify.RuleProvider

	// MaxInputBytes caps input length in bytes (SLUGIFY_MAX_INPUT_BYTES,
	// default slugify.DefaultMaxInputBytes; 0 disables the limit).
	MaxInputBytes int

	// RegexpTimeout bounds evaluation time for backtracking PCRE patterns
	// (SLUGIFY_REGEXP_TIMEOUT, default slugify.DefaultRegexpTimeout).
	RegexpTimeout time.Duration
}

// DefaultConfig returns a [Config] matching cocur/slugify's defaults.
func DefaultConfig() Config {
	return Config{
		Separator:            slugify.DefaultSeparator,
		Lowercase:            slugify.DefaultLowercase,
		LowercaseAfterRegexp: slugify.DefaultLowercaseAfterRegexp,
		Trim:                 slugify.DefaultTrim,
		StripTags:            slugify.DefaultStripTags,
		Regexp:               slugify.LowercaseNumbersDashes,
		RuleSets:             slugify.DefaultRuleSets(),
		MaxInputBytes:        slugify.DefaultMaxInputBytes,
		RegexpTimeout:        slugify.DefaultRegexpTimeout,
	}
}

// Clone returns an independent copy of c.
func (c Config) Clone() Config {
	c.RuleSets = slices.Clone(c.RuleSets)
	c.Rules = maps.Clone(c.Rules)
	return c
}

// Validate checks that c can construct a valid [*slugify.Slugify].
func (c Config) Validate() error {
	_, err := c.build()
	return err
}

func (c Config) build() (*slugify.Slugify, error) {
	if c.MaxInputBytes < 0 {
		return nil, errors.New("max input bytes must be non-negative")
	}
	if c.RegexpTimeout < 0 {
		return nil, errors.New("regexp timeout must be non-negative")
	}
	opts := []slugify.Option{
		slugify.WithSeparator(c.Separator),
		slugify.WithLowercase(c.Lowercase),
		slugify.WithLowercaseAfterRegexp(c.LowercaseAfterRegexp),
		slugify.WithTrim(c.Trim),
		slugify.WithStripTags(c.StripTags),
		slugify.WithMaxInputBytes(c.MaxInputBytes),
	}
	if c.RegexpTimeout > 0 {
		opts = append(opts, slugify.WithRegexpTimeout(c.RegexpTimeout))
	}
	if c.Regexp != "" {
		opts = append(opts, slugify.WithRegexpPattern(c.Regexp))
	}
	if c.Provider != nil {
		opts = append(opts, slugify.WithRuleProvider(c.Provider))
	}
	if c.RuleSets != nil {
		opts = append(opts, slugify.WithRuleSets(c.RuleSets...))
	}

	instance, err := slugify.New(opts...)
	if err != nil {
		return nil, err
	}
	if len(c.Rules) > 0 {
		instance.AddRules(c.Rules)
	}
	return instance, nil
}

func (c *Config) readFrom(env *config.Env) {
	if env == nil {
		return
	}
	if sep, ok := env.Lookup("SLUGIFY_SEPARATOR"); ok {
		c.Separator = sep
	}
	c.Lowercase = env.Bool("SLUGIFY_LOWERCASE", c.Lowercase)
	c.LowercaseAfterRegexp = env.Bool("SLUGIFY_LOWERCASE_AFTER_REGEXP", c.LowercaseAfterRegexp)
	c.Trim = env.Bool("SLUGIFY_TRIM", c.Trim)
	c.StripTags = env.Bool("SLUGIFY_STRIP_TAGS", c.StripTags)
	if pattern, ok := env.Lookup("SLUGIFY_REGEXP"); ok {
		c.Regexp = pattern
	}
	if rawSets, ok := env.Lookup("SLUGIFY_RULESETS"); ok {
		trimmed := strings.TrimSpace(rawSets)
		if trimmed == "" || strings.EqualFold(trimmed, "none") {
			c.RuleSets = []string{}
		} else {
			parts := strings.Split(trimmed, ",")
			sets := make([]string, 0, len(parts))
			for _, p := range parts {
				if name := strings.TrimSpace(p); name != "" {
					sets = append(sets, name)
				}
			}
			c.RuleSets = sets
		}
	}
	c.MaxInputBytes = env.Value("SLUGIFY_MAX_INPUT_BYTES", c.MaxInputBytes, parseNonNegativeInt)
	c.RegexpTimeout = env.Value("SLUGIFY_REGEXP_TIMEOUT", c.RegexpTimeout, parsePositiveDuration)
}

func parseNonNegativeInt(raw string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n < 0 {
		return 0, errors.New("isn't a non-negative whole number")
	}
	return n, nil
}

func parsePositiveDuration(raw string) (time.Duration, error) {
	d, err := time.ParseDuration(strings.TrimSpace(raw))
	if err != nil || d <= 0 {
		return 0, errors.New("isn't a positive Go duration")
	}
	return d, nil
}
