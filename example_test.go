package slugify_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-slugify"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	s := slugify.Default()
	fmt.Println(s.Slugify("Hello World!"))
	fmt.Println(s.Slugify("Hällo Wörld!", "_"))
	// Output:
	// hello-world
	// haello_woerld
}

func ExampleSlugify_SlugifyWithOptions() {
	s := slugify.Default()
	slug, err := s.SlugifyWithOptions("für", slugify.WithRuleSet("turkish"))
	if err != nil {
		panic(err)
	}
	fmt.Println(slug)
	fmt.Println(s.Slugify("für"))
	// Output:
	// fur
	// fuer
}

func ExampleSlugify_ActivateRuleSet() {
	s := slugify.Default()
	if err := s.ActivateRuleSet("danish"); err != nil {
		panic(err)
	}
	fmt.Println(s.Slugify("Æ Ø Å"))
	// Output:
	// ae-oe-aa
}
