package slugify

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// RuleProvider supplies character transliteration maps for named rulesets.
//
// Implementations shared across multiple [Slugify] instances (or passed to
// per-call options from concurrent goroutines) must be safe for concurrent use
// and must not mutate a returned map after returning it. Built-in providers
// ([DefaultRuleProvider], [FileRuleProvider], and [MapRuleProvider]) are safe
// for concurrent use and return fresh maps on every call.
//
// PHP equivalent: Cocur\Slugify\RuleProvider\RuleProviderInterface.
type RuleProvider interface {
	// Rules returns the character-to-replacement map for the named ruleset.
	//
	// PHP equivalent: RuleProviderInterface::getRules(string $ruleset): array.
	Rules(ruleset string) (map[string]string, error)
}

var defaultRuleSetOrder = [...]string{
	"default",
	// Languages are preferred if they appear later, matching cocur/slugify's
	// default rulesets ordering.
	"yiddish",
	"armenian",
	"azerbaijani",
	"burmese",
	"hindi",
	"georgian",
	"norwegian",
	"vietnamese",
	"ukrainian",
	"latvian",
	"finnish",
	"greek",
	"czech",
	"arabic",
	"slovak",
	"turkish",
	"polish",
	"german",
	"russian",
	"romanian",
}

// DefaultRuleSets returns a copy of the 21 ruleset names activated by default,
// in PHP precedence order (later rulesets override earlier ones).
func DefaultRuleSets() []string {
	return slices.Clone(defaultRuleSetOrder[:])
}

// AvailableRuleSets returns a sorted copy of all 41 built-in ruleset names
// bundled from cocur/slugify.
func AvailableRuleSets() []string {
	return slices.Clone(upstreamRuleSetNames[:])
}

// DefaultRuleProvider serves the 41 built-in language rulesets bundled from
// cocur/slugify.
//
// PHP equivalent: Cocur\Slugify\RuleProvider\DefaultRuleProvider.
type DefaultRuleProvider struct{}

// NewDefaultRuleProvider returns a DefaultRuleProvider backed by the bundled
// cocur/slugify rulesets.
func NewDefaultRuleProvider() *DefaultRuleProvider {
	return &DefaultRuleProvider{}
}

// Rules returns a fresh map of transliteration rules for the named ruleset, or
// an error wrapping ErrUnknownRuleSet if the ruleset does not exist.
//
// PHP equivalent: DefaultRuleProvider::getRules(string $ruleset).
func (p *DefaultRuleProvider) Rules(ruleset string) (map[string]string, error) {
	pairs, ok := upstreamRuleSets[ruleset]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnknownRuleSet, ruleset)
	}
	out := make(map[string]string, len(pairs))
	for _, pair := range pairs {
		out[pair.from] = pair.to
	}
	return out, nil
}

// RuleSets returns a sorted copy of all ruleset names supported by
// DefaultRuleProvider.
func (p *DefaultRuleProvider) RuleSets() []string {
	return AvailableRuleSets()
}

// FileRuleProvider loads ruleset JSON files (<ruleset>.json) from a filesystem
// directory or an io/fs.FS.
//
// PHP equivalent: Cocur\Slugify\RuleProvider\FileRuleProvider.
type FileRuleProvider struct {
	dir  string
	fsys fs.FS
}

// NewFileRuleProvider returns a FileRuleProvider that reads <ruleset>.json
// files from dir.
//
// PHP equivalent: new Cocur\Slugify\RuleProvider\FileRuleProvider($directoryName).
func NewFileRuleProvider(dir string) *FileRuleProvider {
	return &FileRuleProvider{dir: dir}
}

// NewFSRuleProvider returns a FileRuleProvider that reads <ruleset>.json files
// from fsys (for example, an embed.FS).
func NewFSRuleProvider(fsys fs.FS) *FileRuleProvider {
	return &FileRuleProvider{fsys: fsys}
}

// Rules reads and decodes <ruleset>.json from the configured directory or
// filesystem. Ruleset names containing path separators, "..", or NUL bytes are
// rejected with ErrInvalidRuleFile.
//
// PHP equivalent: FileRuleProvider::getRules(string $ruleset).
func (p *FileRuleProvider) Rules(ruleset string) (map[string]string, error) {
	if p == nil {
		return nil, fmt.Errorf("%w: provider is nil", ErrInvalidRuleFile)
	}
	if !isSafeRuleSetName(ruleset) {
		return nil, fmt.Errorf("%w: invalid ruleset name %q", ErrInvalidRuleFile, ruleset)
	}

	fileName := ruleset + ".json"
	var (
		data []byte
		err  error
	)
	if p.fsys != nil {
		data, err = fs.ReadFile(p.fsys, fileName)
	} else {
		if p.dir == "" {
			return nil, fmt.Errorf("%w: directory is empty", ErrInvalidRuleFile)
		}
		data, err = os.ReadFile(filepath.Join(p.dir, fileName))
	}
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("%w: %q: %w", ErrUnknownRuleSet, ruleset, err)
		}
		return nil, fmt.Errorf("%w: read %s: %w", ErrInvalidRuleFile, fileName, err)
	}

	var rules map[string]string
	if err := json.Unmarshal(data, &rules); err != nil {
		return nil, fmt.Errorf("%w: decode %s: %w", ErrInvalidRuleFile, fileName, err)
	}
	if rules == nil {
		return nil, fmt.Errorf("%w: %s must contain a JSON object", ErrInvalidRuleFile, fileName)
	}
	return rules, nil
}

func isSafeRuleSetName(name string) bool {
	if name == "" || name == "." || name == ".." {
		return false
	}
	if strings.ContainsAny(name, `/\:`+"\x00") {
		return false
	}
	if strings.Contains(name, "..") {
		return false
	}
	return filepath.Base(name) == name
}

// MapRuleProvider serves rulesets from an in-memory map. It is useful for
// custom rulesets and testing without filesystem access.
type MapRuleProvider struct {
	rulesets map[string]map[string]string
}

// NewMapRuleProvider returns a MapRuleProvider holding a defensive copy of
// rulesets.
func NewMapRuleProvider(rulesets map[string]map[string]string) *MapRuleProvider {
	cloned := make(map[string]map[string]string, len(rulesets))
	for name, rules := range rulesets {
		cloned[name] = maps.Clone(rules)
	}
	return &MapRuleProvider{rulesets: cloned}
}

// Rules returns a fresh copy of the rules for ruleset, or ErrUnknownRuleSet if
// ruleset is not present.
func (p *MapRuleProvider) Rules(ruleset string) (map[string]string, error) {
	if p == nil {
		return nil, fmt.Errorf("%w: %q", ErrUnknownRuleSet, ruleset)
	}
	rules, ok := p.rulesets[ruleset]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnknownRuleSet, ruleset)
	}
	if rules == nil {
		return map[string]string{}, nil
	}
	return maps.Clone(rules), nil
}
