package registry_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/bluescreen10/gamekit/internal/registry"
)

type backend struct {
	name string
}

func factory(name string) func() *backend {
	return func() *backend {
		return &backend{name: name}
	}
}

func TestNewUsesTheOnlyBackend(t *testing.T) {
	r := registry.Registry[*backend]{Package: "test"}
	if err := r.Register("one", factory("one")); err != nil {
		t.Fatal(err)
	}
	selected, err := r.New("")
	if err != nil {
		t.Fatalf(`New("") error = %v`, err)
	}
	if selected.name != "one" {
		t.Errorf(`New("") = %q, want one`, selected.name)
	}
}

func TestNewNeedsADefaultForManyBackends(t *testing.T) {
	r := registry.Registry[*backend]{Package: "test"}
	r.Register("one", factory("one"))
	r.Register("two", factory("two"))
	if _, err := r.New(""); err == nil || !strings.Contains(err.Error(), "multiple backends") {
		t.Fatalf(`New("") error = %v, want a multiple-backends error`, err)
	}

	if err := r.SetDefault("two"); err != nil {
		t.Fatal(err)
	}
	selected, err := r.New("")
	if err != nil || selected.name != "two" {
		t.Fatalf(`New("") = %v, %v; want two`, selected, err)
	}
	selected, err = r.New("one")
	if err != nil || selected.name != "one" {
		t.Fatalf(`New("one") = %v, %v; want one`, selected, err)
	}
}

func TestNewCallsTheFactoryEachTime(t *testing.T) {
	r := registry.Registry[*backend]{Package: "test"}
	r.Register("one", factory("one"))
	first, _ := r.New("one")
	second, _ := r.New("one")
	if first == second {
		t.Error("New returned the same backend twice, want a new backend from each call")
	}
}

func TestErrorsNameThePackage(t *testing.T) {
	r := registry.Registry[*backend]{Package: "gpu"}
	if _, err := r.New(""); err == nil || !strings.HasPrefix(err.Error(), "gpu: no backends are registered") {
		t.Errorf(`New("") error = %v, want "gpu: no backends are registered..."`, err)
	}
	if _, err := r.New("missing"); err == nil || err.Error() != `gpu: backend "missing" is not registered` {
		t.Errorf(`New("missing") error = %v, want gpu: backend "missing" is not registered`, err)
	}
}

func TestRegisterRejectsMistakes(t *testing.T) {
	r := registry.Registry[*backend]{Package: "test"}
	r.Register("one", factory("one"))
	for name, err := range map[string]error{
		"empty name":     r.Register("", factory("x")),
		"nil factory":    r.Register("two", nil),
		"duplicate name": r.Register("one", factory("one")),
		"empty default":  r.SetDefault(""),
	} {
		if err == nil {
			t.Errorf("%s: error = nil, want an error", name)
		}
	}
}

func TestNamesAreSorted(t *testing.T) {
	r := registry.Registry[*backend]{Package: "test"}
	r.Register("two", factory("two"))
	r.Register("one", factory("one"))
	if got := r.Names(); !slices.Equal(got, []string{"one", "two"}) {
		t.Errorf("Names() = %v, want [one two]", got)
	}
}

func TestResetForgetsBackends(t *testing.T) {
	r := registry.Registry[*backend]{Package: "test"}
	r.Register("one", factory("one"))
	r.SetDefault("one")
	restore := r.Reset()
	if names := r.Names(); len(names) != 0 {
		t.Fatalf("Names() after Reset = %v, want none", names)
	}
	restore()
	if selected, err := r.New(""); err != nil || selected.name != "one" {
		t.Fatalf(`New("") after restore = %v, %v; want one`, selected, err)
	}
}
