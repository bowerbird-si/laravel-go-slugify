package laravelslugify

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"runtime"
	"slices"
	"sync"
	"weak"

	"github.com/bowerbird-si/laravel-go-slugify"
	laravel "go.laravel.com"
)

// Package installs Slugify into a Laravel for Go application. Its zero value
// installs the default configuration.
//
// PHP equivalent: Cocur\Slugify\Bridge\Laravel\SlugifyServiceProvider.
type Package struct {
	configure []func(cfg *Config)
}

// New returns a [*Package] configured with optional callbacks. Each callback
// runs in order after SLUGIFY_* environment variables are read.
//
// PHP equivalent: Cocur\Slugify\Bridge\Laravel\SlugifyServiceProvider.
func New(configure ...func(cfg *Config)) *Package {
	return &Package{configure: slices.Clone(configure)}
}

var registered sync.Map // weak.Pointer[laravel.Registrar] -> struct{}

// Register installs the validated [*Service] singleton and registers the
// `slugify` template helper in app. The first successful registration on a
// registrar takes precedence.
//
// PHP equivalent: SlugifyServiceProvider::register().
func (p *Package) Register(app *laravel.Registrar) error {
	if p == nil {
		return errors.New("laravelslugify: package is nil; construct it with New")
	}
	if app == nil || app.Env() == nil {
		return errors.New("laravelslugify: registrar is uninitialized")
	}

	key := weak.Make(app)
	if _, ok := registered.Load(key); ok {
		return nil
	}

	cfg := DefaultConfig()
	cfg.readFrom(app.Env())
	if err := app.Env().Err(); err != nil {
		return fmt.Errorf("laravelslugify: %w", err)
	}
	for _, fn := range p.configure {
		if fn != nil {
			fn(&cfg)
		}
	}

	instance, err := cfg.build()
	if err != nil {
		return fmt.Errorf("laravelslugify: %w", err)
	}

	app.Services(&Service{
		slugifier: instance,
		config:    cfg.Clone(),
	})
	app.ViewFuncs(func(ctx context.Context) template.FuncMap {
		return template.FuncMap{
			"slugify": func(input string, separator ...string) string {
				return Slugify(ctx, input, separator...)
			},
		}
	})

	registered.Store(key, struct{}{})
	runtime.AddCleanup(app, func(key weak.Pointer[laravel.Registrar]) {
		registered.Delete(key)
	}, key)
	return nil
}

// Service holds the application's registered [*slugify.Slugify] singleton and
// its validated [Config].
//
// PHP equivalent: the 'slugify' container singleton registered by
// SlugifyServiceProvider.
type Service struct {
	slugifier *slugify.Slugify
	config    Config
}

// Slugifier returns the application's configured [*slugify.Slugify] singleton.
func (s *Service) Slugifier() *slugify.Slugify { return s.slugifier }

// Config returns a copy of the validated [Config] used to build this service.
func (s *Service) Config() Config { return s.config.Clone() }

// Slugify converts input into a slug using the service's configured options,
// optionally overriding the separator for this call.
//
// PHP equivalent: SlugifyFacade::slugify($string, $separator).
func (s *Service) Slugify(input string, separator ...string) string {
	return s.slugifier.Slugify(input, separator...)
}

// SlugifyWithOptions converts input into a slug with per-call overrides without
// mutating the application's singleton.
//
// PHP equivalent: SlugifyFacade::slugify($string, $options).
func (s *Service) SlugifyWithOptions(input string, opts ...slugify.Option) (string, error) {
	return s.slugifier.SlugifyWithOptions(input, opts...)
}

// From returns the registered [*Service] from ctx. Like [laravel.ServicesOf],
// it panics when ctx carries no application that registered [Package].
func From(ctx context.Context) *Service {
	return laravel.ServicesOf[*Service](ctx)
}

// Lookup returns the registered [*Service] from ctx, reporting whether one is
// available without panicking.
func Lookup(ctx context.Context) (svc *Service, ok bool) {
	defer func() {
		if recover() != nil {
			svc, ok = nil, false
		}
	}()
	svc = From(ctx)
	return svc, svc != nil
}

// SlugifierFrom returns the application's [*slugify.Slugify] singleton from
// ctx. Like [From], it panics when no [Package] is registered.
func SlugifierFrom(ctx context.Context) *slugify.Slugify {
	return From(ctx).Slugifier()
}

// ConfigFrom returns a copy of the registered [Config] from ctx. Like [From],
// it panics when no [Package] is registered.
func ConfigFrom(ctx context.Context) Config {
	return From(ctx).Config()
}

// Slugify converts input into a slug using the application's registered
// [*Service], falling back to [slugify.Default] when ctx has no registered
// service.
//
// PHP equivalent: Cocur\Slugify\Bridge\Laravel\SlugifyFacade::slugify().
func Slugify(ctx context.Context, input string, separator ...string) string {
	if svc, ok := Lookup(ctx); ok {
		return svc.Slugify(input, separator...)
	}
	return slugify.Default().Slugify(input, separator...)
}

// SlugifyWithOptions converts input into a slug with per-call overrides using
// the application's registered [*Service], falling back to [slugify.Default]
// when ctx has no registered service.
//
// PHP equivalent: Cocur\Slugify\Bridge\Laravel\SlugifyFacade::slugify($string, $options).
func SlugifyWithOptions(ctx context.Context, input string, opts ...slugify.Option) (string, error) {
	if svc, ok := Lookup(ctx); ok {
		return svc.SlugifyWithOptions(input, opts...)
	}
	return slugify.Default().SlugifyWithOptions(input, opts...)
}
