// Package registry keeps the backends that a package can create, by name.
// Packages ui and gpu use it, so that both select their backends in the same
// way. A backend package registers a factory from init. A default package
// selects the backend of the platform. The application can ask for any
// registered backend by name.
package registry

import (
	"fmt"
	"sort"
	"sync"
)

// Registry holds the factories of the backends of a package. Its zero value
// with Package set is ready for use, and it is safe for concurrent use.
type Registry[T any] struct {
	// Package is the name of the package that owns the registry. It starts
	// the text of each error, such as "ui: backend "x" is not registered".
	Package string

	mu          sync.RWMutex
	factories   map[string]func() T
	defaultName string
}

// Register makes a backend available to New under a name. It returns an
// error for an empty name, a nil factory, or a name that is registered.
func (r *Registry[T]) Register(name string, factory func() T) error {
	if name == "" {
		return fmt.Errorf("%s: backend name is empty", r.Package)
	}
	if factory == nil {
		return fmt.Errorf("%s: backend %q has no factory", r.Package, name)
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if r.factories == nil {
		r.factories = map[string]func() T{}
	}
	if _, exists := r.factories[name]; exists {
		return fmt.Errorf("%s: backend %q is already registered", r.Package, name)
	}
	r.factories[name] = factory
	return nil
}

// SetDefault selects the backend that New creates for an empty name. The
// backend need not be registered yet.
func (r *Registry[T]) SetDefault(name string) error {
	if name == "" {
		return fmt.Errorf("%s: default backend name is empty", r.Package)
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	r.defaultName = name
	return nil
}

// New creates the backend of a name. An empty name is the default backend,
// or the only registered backend when there is no default. Each call creates
// a new backend. New returns an error when the factory returns nil.
func (r *Registry[T]) New(name string) (T, error) {
	var none T
	factory, err := r.factory(name)
	if err != nil {
		return none, err
	}
	backend := factory()
	if any(backend) == nil {
		return none, fmt.Errorf("%s: backend factory returned nil", r.Package)
	}
	return backend, nil
}

// factory returns the factory of the backend that New creates for a name.
func (r *Registry[T]) factory(name string) (func() T, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if name == "" {
		name = r.defaultName
	}
	if name == "" {
		switch len(r.factories) {
		case 0:
			return nil, fmt.Errorf("%s: no backends are registered; import a backend or %s/default", r.Package,
				r.Package)
		case 1:
			for _, factory := range r.factories {
				return factory, nil
			}
		}
		return nil, fmt.Errorf("%s: multiple backends are registered; select one by name or import %s/default",
			r.Package, r.Package)
	}

	factory, exists := r.factories[name]
	if !exists {
		return nil, fmt.Errorf("%s: backend %q is not registered", r.Package, name)
	}
	return factory, nil
}

// Names returns the names of the registered backends in sorted order.
func (r *Registry[T]) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.factories))
	for name := range r.factories {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Reset empties the registry until the returned function restores it. Tests
// use it to observe a registry without the backends that their test binary
// imports.
func (r *Registry[T]) Reset() (restore func()) {
	r.mu.Lock()
	saved, savedDefault := r.factories, r.defaultName
	r.factories, r.defaultName = nil, ""
	r.mu.Unlock()
	return func() {
		r.mu.Lock()
		r.factories, r.defaultName = saved, savedDefault
		r.mu.Unlock()
	}
}
