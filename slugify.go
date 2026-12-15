package slugify

import (
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
	"sync"
)

// Version is the version of this module.
const Version = "0.1.0"

// Slugifier converts strings into URL-safe slugs.
//
// PHP equivalent: Cocur\Slugify\SlugifyInterface.
type Slugifier interface {
	// Slugify converts input into a slug, optionally overriding the separator.
	//
	// PHP equivalent: SlugifyInterface::slugify(string $string, ?string $separator = null): string.
	Slugify(input string, separator ...string) string

	// SlugifyWithOptions converts input into a slug with per-call Option overrides.
	//
	// PHP equivalent: SlugifyInterface::slugify(string $string, array $options): string.
	SlugifyWithOptions(input string, opts ...Option) (string, error)
}

// Slugify converts strings into URL-safe slugs using language transliteration
// rulesets, regular expression replacement, and separator trimming.
//
// A Slugify instance is safe for concurrent use by multiple goroutines.
//
// PHP equivalent: Cocur\Slugify\Slugify.
type Slugify struct {
	mu         sync.RWMutex
	providerMu sync.Mutex

	cfg      config
	provider RuleProvider
	compiled *compiledRegexp

	// rules holds the active character-to-replacement table. When rulesShared
	// is true, rules points to the shared default table and is cloned on the
	// first mutation (copy-on-write).
	rules       map[string]string
	rulesShared bool
	replacer    *strings.Replacer
}

type defaultState struct {
	rules    map[string]string
	replacer *strings.Replacer
}

var sharedDefaults = sync.OnceValue(func() defaultState {
	rules := make(map[string]string, 2048)
	for _, name := range defaultRuleSetOrder {
		for _, pair := range upstreamRuleSets[name] {
			rules[pair.from] = pair.to
		}
	}
	return defaultState{
		rules:    rules,
		replacer: buildReplacer(rules),
	}
})

// Default returns a new Slugify configured with the default options and the 21
// default cocur/slugify rulesets. Each call returns an independent instance
// backed by copy-on-write default tables, so mutating the returned instance
// never affects other callers.
func Default() *Slugify {
	d := sharedDefaults()
	return &Slugify{
		cfg:         defaultConfig(),
		provider:    NewDefaultRuleProvider(),
		compiled:    defaultCompiledRegexp,
		rules:       d.rules,
		rulesShared: true,
		replacer:    d.replacer,
	}
}

// New constructs a new Slugify configured with opts.
//
// PHP equivalent: new Cocur\Slugify\Slugify($options, $provider) and
// Cocur\Slugify\Slugify::create($options).
func New(opts ...Option) (*Slugify, error) {
	cfg := defaultConfig()
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	provider := cfg.provider
	if provider == nil {
		provider = NewDefaultRuleProvider()
	}

	var compiled *compiledRegexp
	switch {
	case cfg.regexpCompiled != nil:
		compiled = &compiledRegexp{re2: cfg.regexpCompiled}
	case cfg.hasRegexpPattern:
		var err error
		compiled, err = compilePattern(cfg.regexpPattern, cfg.regexpTimeout)
		if err != nil {
			return nil, err
		}
	default:
		compiled = defaultCompiledRegexp
	}

	// Fast path when using the default provider and default rulesets.
	_, isDefaultProvider := provider.(*DefaultRuleProvider)
	if !cfg.hasRuleSets && isDefaultProvider {
		d := sharedDefaults()
		return &Slugify{
			cfg:         cfg,
			provider:    provider,
			compiled:    compiled,
			rules:       d.rules,
			rulesShared: true,
			replacer:    d.replacer,
		}, nil
	}

	s := &Slugify{
		cfg:      cfg,
		provider: provider,
		compiled: compiled,
		rules:    make(map[string]string),
	}

	ruleSets := cfg.ruleSets
	if !cfg.hasRuleSets {
		ruleSets = defaultRuleSetOrder[:]
	}
	for _, name := range ruleSets {
		if err := s.activateRuleSetLocked(name); err != nil {
			return nil, err
		}
	}
	s.replacer = buildReplacer(s.rules)
	return s, nil
}

// MustNew is like New but panics if an option is invalid.
func MustNew(opts ...Option) *Slugify {
	s, err := New(opts...)
	if err != nil {
		panic(err)
	}
	return s
}

// Slugify converts input into a slug using the instance's configured options.
// If a separator is provided, it overrides the configured separator for this
// call without mutating the instance.
//
// When an error occurs (for example, input exceeds MaxInputBytes, a configured
// constructor overlay ruleset is unknown, or a custom backtracking regexp
// times out), Slugify returns an empty string; use SlugifyWithOptions when you
// need the error.
//
// PHP equivalent: Slugify::slugify(string $string, ?string $separator = null).
func (s *Slugify) Slugify(input string, separator ...string) string {
	var opts []Option
	if len(separator) > 0 {
		opts = []Option{WithSeparator(separator[0])}
	}
	out, err := s.SlugifyWithOptions(input, opts...)
	if err != nil {
		return ""
	}
	return out
}

// SlugifyWithOptions converts input into a slug, applying any per-call options
// without mutating the Slugify instance.
//
// PHP equivalent: Slugify::slugify(string $string, array $options).
func (s *Slugify) SlugifyWithOptions(input string, opts ...Option) (string, error) {
	if s == nil {
		s = Default()
	}

	s.mu.RLock()
	cfg := s.cfg
	baseProvider := s.provider
	baseCompiled := s.compiled
	baseReplacer := s.replacer
	s.mu.RUnlock()

	if baseProvider == nil {
		baseProvider = NewDefaultRuleProvider()
	}
	if baseCompiled == nil {
		baseCompiled = defaultCompiledRegexp
	}

	// Track whether per-call options override the regexp or provider.
	origHasPattern := cfg.hasRegexpPattern
	origPattern := cfg.regexpPattern
	origCompiled := cfg.regexpCompiled
	origTimeout := cfg.regexpTimeout

	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	if cfg.maxInputBytes > 0 && len(input) > cfg.maxInputBytes {
		return "", fmt.Errorf("%w: %d bytes exceeds limit of %d", ErrInputTooLong, len(input), cfg.maxInputBytes)
	}

	provider := baseProvider
	if cfg.provider != nil {
		provider = cfg.provider
	}

	compiled := baseCompiled
	regexpChanged := cfg.hasRegexpPattern != origHasPattern ||
		cfg.regexpPattern != origPattern ||
		cfg.regexpCompiled != origCompiled ||
		cfg.regexpTimeout != origTimeout
	if regexpChanged {
		switch {
		case cfg.regexpCompiled != nil:
			compiled = &compiledRegexp{re2: cfg.regexpCompiled}
		case cfg.hasRegexpPattern:
			var err error
			compiled, err = compilePattern(cfg.regexpPattern, cfg.regexpTimeout)
			if err != nil {
				return "", err
			}
		default:
			compiled = defaultCompiledRegexp
		}
	}

	replacer := baseReplacer
	if cfg.hasRuleSet {
		var (
			overlay map[string]string
			err     error
		)
		// DefaultRuleProvider is read-only and lock-free; serialize calls on
		// custom providers attached to this Slugify instance so stateful
		// providers do not race under concurrent per-call overlays.
		if _, isDefault := provider.(*DefaultRuleProvider); isDefault {
			overlay, err = provider.Rules(cfg.ruleSet)
		} else {
			s.providerMu.Lock()
			overlay, err = provider.Rules(cfg.ruleSet)
			s.providerMu.Unlock()
		}
		if err != nil {
			return "", err
		}
		s.mu.RLock()
		merged := make(map[string]string, len(s.rules)+len(overlay))
		maps.Copy(merged, s.rules)
		s.mu.RUnlock()
		maps.Copy(merged, overlay)
		replacer = buildReplacer(merged)
	}

	result := input
	if cfg.stripTags {
		result = stripTags(result)
	}

	if replacer != nil {
		result = replacer.Replace(result)
	}

	if cfg.lowercase && !cfg.lowercaseAfterRegexp {
		result = lowerUnicode(result)
	}

	var err error
	result, err = compiled.replaceAllLiteral(result, cfg.separator)
	if err != nil {
		return "", err
	}

	if cfg.lowercase && cfg.lowercaseAfterRegexp {
		result = lowerUnicode(result)
	}

	if cfg.trim && cfg.separator != "" {
		result = trimSeparator(result, cfg.separator)
	}

	return result, nil
}

// AddRule adds or overrides a single character transliteration rule and returns
// the receiver for chaining. Empty keys are ignored, matching PHP's strtr().
//
// PHP equivalent: Slugify::addRule(string $character, string $replacement).
func (s *Slugify) AddRule(character, replacement string) *Slugify {
	s.mu.Lock()
	defer s.mu.Unlock()
	if character == "" {
		return s
	}
	s.ensureMutableRulesLocked()
	s.rules[character] = replacement
	s.replacer = buildReplacer(s.rules)
	return s
}

// AddRules adds or overrides multiple character transliteration rules and
// returns the receiver for chaining. Empty keys are ignored.
//
// PHP equivalent: Slugify::addRules(array $rules).
func (s *Slugify) AddRules(rules map[string]string) *Slugify {
	if len(rules) == 0 {
		return s
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureMutableRulesLocked()
	changed := false
	for k, v := range rules {
		if k == "" {
			continue
		}
		s.rules[k] = v
		changed = true
	}
	if changed {
		s.replacer = buildReplacer(s.rules)
	}
	return s
}

// ActivateRuleSet loads the named ruleset from the configured RuleProvider and
// merges its rules into the instance, overriding any existing rules for the
// same keys.
//
// PHP equivalent: Slugify::activateRuleSet(string $ruleSet).
func (s *Slugify) ActivateRuleSet(ruleset string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.activateRuleSetLocked(ruleset); err != nil {
		return err
	}
	s.replacer = buildReplacer(s.rules)
	return nil
}

func (s *Slugify) activateRuleSetLocked(ruleset string) error {
	provider := s.provider
	if provider == nil {
		provider = NewDefaultRuleProvider()
	}
	var (
		rules map[string]string
		err   error
	)
	if _, isDefault := provider.(*DefaultRuleProvider); isDefault {
		rules, err = provider.Rules(ruleset)
	} else {
		s.providerMu.Lock()
		rules, err = provider.Rules(ruleset)
		s.providerMu.Unlock()
	}
	if err != nil {
		return err
	}
	s.ensureMutableRulesLocked()
	for k, v := range rules {
		if k == "" {
			continue
		}
		s.rules[k] = v
	}
	return nil
}

func (s *Slugify) ensureMutableRulesLocked() {
	if s.rules == nil {
		s.rules = make(map[string]string)
		s.rulesShared = false
		return
	}
	if s.rulesShared {
		s.rules = maps.Clone(s.rules)
		s.rulesShared = false
	}
}

// Clone returns an independent copy of s with the same options, provider, and
// active transliteration rules.
func (s *Slugify) Clone() *Slugify {
	if s == nil {
		return Default()
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	cfgCopy := s.cfg
	cfgCopy.ruleSets = slices.Clone(s.cfg.ruleSets)
	return &Slugify{
		cfg:         cfgCopy,
		provider:    s.provider,
		compiled:    s.compiled,
		rules:       maps.Clone(s.rules),
		rulesShared: false,
		replacer:    s.replacer,
	}
}

// buildReplacer builds a *strings.Replacer sorted by descending key byte length
// so that longer keys always match before shorter prefixes, matching PHP's
// strtr($string, $replace_pairs) longest-key-first semantics.
func buildReplacer(rules map[string]string) *strings.Replacer {
	if len(rules) == 0 {
		return nil
	}
	keys := make([]string, 0, len(rules))
	for k := range rules {
		if k == "" {
			continue
		}
		keys = append(keys, k)
	}
	if len(keys) == 0 {
		return nil
	}
	sort.Slice(keys, func(i, j int) bool {
		if len(keys[i]) != len(keys[j]) {
			return len(keys[i]) > len(keys[j])
		}
		return keys[i] < keys[j]
	})
	pairs := make([]string, 0, len(keys)*2)
	for _, k := range keys {
		pairs = append(pairs, k, rules[k])
	}
	return strings.NewReplacer(pairs...)
}

// trimSeparator strips complete leading and trailing occurrences of sep,
// matching PHP's preg_replace('~\A(?:'.$sep.')+|(?:'.$sep.')+\z~', ”, $s).
func trimSeparator(s, sep string) string {
	if sep == "" {
		return s
	}
	for strings.HasPrefix(s, sep) {
		s = s[len(sep):]
	}
	for strings.HasSuffix(s, sep) {
		s = s[:len(s)-len(sep)]
	}
	return s
}
