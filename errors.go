package slugify

import "errors"

var (
	// ErrUnknownRuleSet reports that a requested ruleset name does not exist in
	// the configured RuleProvider.
	//
	// PHP equivalent: OutOfBoundsException thrown by DefaultRuleProvider::getRules().
	ErrUnknownRuleSet = errors.New("slugify: unknown ruleset")

	// ErrInvalidRegexp reports that a regexp option pattern could not be parsed
	// or compiled.
	ErrInvalidRegexp = errors.New("slugify: invalid regexp")

	// ErrInvalidRuleFile reports that a FileRuleProvider ruleset name is invalid
	// or its JSON file could not be read or decoded as a string map.
	ErrInvalidRuleFile = errors.New("slugify: invalid rule file")

	// ErrRegexpTimeout reports that evaluating a custom backtracking regular
	// expression exceeded the configured timeout.
	ErrRegexpTimeout = errors.New("slugify: regexp match timed out")

	// ErrInputTooLong reports that the input string exceeds the configured
	// maximum byte length.
	ErrInputTooLong = errors.New("slugify: input exceeds maximum length")
)
