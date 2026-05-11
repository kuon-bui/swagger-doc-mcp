package loader

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

// Registry holds multiple named Loaders, each representing a different API spec.
// It is safe for concurrent use.
type Registry struct {
	mu      sync.RWMutex
	loaders map[string]*Loader
}

// NewRegistry creates an empty Registry.
func NewRegistry() *Registry {
	return &Registry{loaders: make(map[string]*Loader)}
}

// Add registers a named spec file path.
// Returns an error if the name is already registered.
func (r *Registry) Add(name, path string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.loaders[name]; exists {
		return fmt.Errorf("registry: spec %q already registered", name)
	}
	r.loaders[name] = New(path)
	return nil
}

// LoadAll parses all registered specs, replacing any cached versions.
// All errors are collected and returned as a single combined error.
func (r *Registry) LoadAll() error {
	r.mu.RLock()
	snapshot := make(map[string]*Loader, len(r.loaders))
	for k, v := range r.loaders {
		snapshot[k] = v
	}
	r.mu.RUnlock()

	var msgs []string
	for name, l := range snapshot {
		if err := l.Load(); err != nil {
			msgs = append(msgs, fmt.Sprintf("%s: %v", name, err))
		}
	}
	if len(msgs) > 0 {
		return fmt.Errorf("registry load errors: %s", strings.Join(msgs, "; "))
	}
	return nil
}

// Names returns all registered spec names in sorted order.
func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.loaders))
	for k := range r.loaders {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}

// Get returns the Loader for the given name, or (nil, false) if not found.
func (r *Registry) Get(name string) (*Loader, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	l, ok := r.loaders[name]
	return l, ok
}

// Specs returns all loaded specs keyed by name in sorted name order.
// It calls Spec() on each loader, triggering a lazy load if needed.
func (r *Registry) Specs() (map[string]*Spec, error) {
	r.mu.RLock()
	snapshot := make(map[string]*Loader, len(r.loaders))
	for k, v := range r.loaders {
		snapshot[k] = v
	}
	r.mu.RUnlock()

	specs := make(map[string]*Spec, len(snapshot))
	for name, l := range snapshot {
		spec, err := l.Spec()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		specs[name] = spec
	}
	return specs, nil
}
