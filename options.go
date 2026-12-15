package slugify

import (
	"regexp"
	"slices"
	"time"
)

const (
	// LowercaseNumbersDashes is the default PHP PCRE pattern used to replace
	// non-alphanumeric runs with the separator.
	//
	// PHP equivalent: Cocur\Slugify\Slugify::LOWERCASE_NUMBERS_DASHES.
	LowercaseNumbersDashes = "/[^A-Za-z0-9]+/"

	// DefaultSeparator is the default separator string ("-").
	DefaultSeparator = "-"

	// DefaultLowercase is the default value of the lowercase option (true).
	DefaultLowercase = true

	// DefaultLowercaseAfterRegexp is the default value of the
	// lowercase_after_regexp option (false).
	DefaultLowercaseAfterRegexp = false

	// DefaultTrim is the default value of the trim option (true).
	DefaultTrim = true

	// DefaultStripTags is the default value of the strip_tags option (false).
	DefaultStripTags = false

	// DefaultMaxInputBytes is the default maximum input length in bytes (16 MiB).
	// Set WithMaxInputBytes(0) to disable the limit.
	DefaultMaxInputBytes = 16 * 1024 * 1024

	// DefaultRegexpTimeout is the default evaluation timeout applied to custom
	// backtracking regular expressions that require the PCRE fallback engine.
	DefaultRegexpTimeout = 2 * time.Second
)

type config struct {
	separator            string
	lowercase            bool
	lowercaseAfterRegexp bool
	trim                 bool
	stripTags            bool

	hasRegexpPattern bool
	regexpPattern    string
	regexpCompiled   *regexp.Regexp

	hasRuleSets bool
	ruleSets    []string

	hasRuleSet bool
	ruleSet    string

	provider      RuleProvider
	maxInputBytes int
	regexpTimeout time.Duration
}

func defaultConfig() config {
	return config{
		separator:            DefaultSeparator,
		lowercase:            DefaultLowercase,
		lowercaseAfterRegexp: DefaultLowercaseAfterRegexp,
		trim:                 DefaultTrim,
		stripTags:            DefaultStripTags,
		maxInputBytes:        DefaultMaxInputBytes,
		regexpTimeout:        DefaultRegexpTimeout,
	}
}

// Option configures a Slugify instance in New or overrides options for a single
// call in SlugifyWithOptions.
type Option func(*config)

// WithSeparator sets the separator string used to replace non-matching runs.
//
// PHP equivalent: 'separator' option (default '-').
func WithSeparator(separator string) Option {
	return func(c *config) {
		c.separator = separator
	}
}

// WithLowercase controls whether the slug is converted to lowercase.
//
// PHP equivalent: 'lowercase' option (default true).
func WithLowercase(enabled bool) Option {
	return func(c *config) {
		c.lowercase = enabled
	}
}

// WithLowercaseAfterRegexp controls whether lowercasing happens after the
// regular expression replacement instead of before it.
//
// PHP equivalent: 'lowercase_after_regexp' option (default false).
func WithLowercaseAfterRegexp(enabled bool) Option {
	return func(c *config) {
		c.lowercaseAfterRegexp = enabled
	}
}

// WithTrim controls whether complete leading and trailing separator occurrences
// are removed from the result.
//
// PHP equivalent: 'trim' option (default true).
func WithTrim(enabled bool) Option {
	return func(c *config) {
		c.trim = enabled
	}
}

// WithStripTags controls whether HTML and PHP tags are stripped from the input
// before transliteration.
//
// PHP equivalent: 'strip_tags' option (default false).
func WithStripTags(enabled bool) Option {
	return func(c *config) {
		c.stripTags = enabled
	}
}

// WithRegexp sets a precompiled Go RE2 regular expression for replacing
// characters with the separator. Passing nil restores the default pattern.
//
// PHP equivalent: 'regexp' option.
func WithRegexp(re *regexp.Regexp) Option {
	return func(c *config) {
		c.regexpCompiled = re
		c.hasRegexpPattern = false
		c.regexpPattern = ""
	}
}

// WithRegexpPattern sets a regular expression pattern string. Both PHP PCRE
// delimited patterns (for example "/[^A-Za-z0-9]+/" or
// "/(?<=[[:^upper:]])(?=[[:upper:]])/") and plain Go RE2 patterns are accepted.
//
// PHP equivalent: 'regexp' option (default Slugify::LOWERCASE_NUMBERS_DASHES).
func WithRegexpPattern(pattern string) Option {
	return func(c *config) {
		c.hasRegexpPattern = true
		c.regexpPattern = pattern
		c.regexpCompiled = nil
	}
}

// WithRuleSets sets the ordered list of rulesets activated when constructing a
// Slugify instance. Later rulesets override earlier ones. Passing no arguments
// activates no built-in rulesets (matching PHP's ['rulesets' => []]).
//
// PHP equivalent: 'rulesets' constructor option.
func WithRuleSets(rulesets ...string) Option {
	cloned := slices.Clone(rulesets)
	return func(c *config) {
		c.hasRuleSets = true
		c.ruleSets = cloned
	}
}

// WithRuleSet overlays a single named ruleset onto the active rules without
// mutating the Slugify instance. Passing an empty string clears a configured
// overlay.
//
// PHP equivalent: 'ruleset' option passed to slugify() or the constructor.
func WithRuleSet(ruleset string) Option {
	return func(c *config) {
		if ruleset == "" {
			c.hasRuleSet = false
			c.ruleSet = ""
			return
		}
		c.hasRuleSet = true
		c.ruleSet = ruleset
	}
}

// WithRuleProvider sets the RuleProvider used to resolve ruleset names.
// Passing nil uses DefaultRuleProvider.
//
// PHP equivalent: the $provider parameter of Slugify::__construct().
func WithRuleProvider(provider RuleProvider) Option {
	return func(c *config) {
		c.provider = provider
	}
}

// WithMaxInputBytes sets the maximum allowed input length in bytes. A value of
// 0 disables the limit. Negative values are treated as 0.
func WithMaxInputBytes(limit int) Option {
	if limit < 0 {
		limit = 0
	}
	return func(c *config) {
		c.maxInputBytes = limit
	}
}

// WithRegexpTimeout sets the match timeout for custom backtracking regular
// expressions evaluated by the PCRE fallback engine. Non-positive values use
// DefaultRegexpTimeout.
func WithRegexpTimeout(timeout time.Duration) Option {
	return func(c *config) {
		if timeout > 0 {
			c.regexpTimeout = timeout
		}
	}
}
