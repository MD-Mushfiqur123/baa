package baa

import (
	"sync"
)

// DIer is an interface for baa dependency injection
type DIer interface {
	Set(name string, v any)
	Get(name string) any
}

// DI provlider a dependency injection service for baa
type DI struct {
	store map[string]any
	mutex sync.RWMutex
}

// NewDI create a DI instance
func NewDI() DIer {
	d := new(DI)
	d.store = make(map[string]any)
	return d
}

// Set register a di
// baa dependency injection must be the special interface
func (d *DI) Set(name string, v any) {
	d.mutex.Lock()
	d.store[name] = v
	d.mutex.Unlock()
}

// Get fetch a di by name, return nil when name not set.
func (d *DI) Get(name string) any {
	d.mutex.RLock()
	v := d.store[name]
	d.mutex.RUnlock()
	return v
}
