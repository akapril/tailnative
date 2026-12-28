package tailnative

import "sync"

// Route represents one entry on a Router navigation stack.
type Route struct {
	Path   string
	Title  string
	Params map[string]string
	Data   any
}

// Router provides a minimal, thread-safe multi-page navigation stack shared
// across desktop and mobile apps without imposing any OS-specific runtime cost.
type Router struct {
	mu       sync.RWMutex
	stack    []Route
	onChange func(cur Route, action string)
}

// NewRouter creates a Router seeded with an initial route.
func NewRouter(initial Route) *Router {
	if initial.Path == "" {
		initial.Path = "/"
	}
	return &Router{
		stack: []Route{cloneRoute(initial)},
	}
}

// OnChange registers a listener invoked after Push, Pop, Replace, or Reset.
// The callback receives the new top route and action name ("push", "pop", "replace", "reset").
func (r *Router) OnChange(fn func(cur Route, action string)) *Router {
	r.mu.Lock()
	r.onChange = fn
	r.mu.Unlock()
	return r
}

// Current returns a copy of the active top route.
func (r *Router) Current() Route {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if len(r.stack) == 0 {
		return Route{Path: "/"}
	}
	return cloneRoute(r.stack[len(r.stack)-1])
}

// Depth returns the number of routes currently on the stack.
func (r *Router) Depth() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.stack)
}

// CanPop reports whether Pop can navigate back to a previous route.
func (r *Router) CanPop() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.stack) > 1
}

// Stack returns a snapshot copy of all routes from root to top.
func (r *Router) Stack() []Route {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Route, len(r.stack))
	for i, rt := range r.stack {
		out[i] = cloneRoute(rt)
	}
	return out
}

// Push appends a new route on top of the stack.
func (r *Router) Push(rt Route) Route {
	if rt.Path == "" {
		rt.Path = "/"
	}
	c := cloneRoute(rt)
	r.mu.Lock()
	r.stack = append(r.stack, c)
	cb := r.onChange
	r.mu.Unlock()
	if cb != nil {
		cb(cloneRoute(c), "push")
	}
	return c
}

// Pop removes the top route when Depth > 1 and returns the new active route and true.
// At the root route it returns (Current, false).
func (r *Router) Pop() (Route, bool) {
	r.mu.Lock()
	if len(r.stack) <= 1 {
		cur := Route{Path: "/"}
		if len(r.stack) == 1 {
			cur = cloneRoute(r.stack[0])
		}
		r.mu.Unlock()
		return cur, false
	}
	r.stack = r.stack[:len(r.stack)-1]
	cur := cloneRoute(r.stack[len(r.stack)-1])
	cb := r.onChange
	r.mu.Unlock()
	if cb != nil {
		cb(cloneRoute(cur), "pop")
	}
	return cur, true
}

// Replace swaps the top route in place without changing stack depth.
func (r *Router) Replace(rt Route) Route {
	if rt.Path == "" {
		rt.Path = "/"
	}
	c := cloneRoute(rt)
	r.mu.Lock()
	if len(r.stack) == 0 {
		r.stack = []Route{c}
	} else {
		r.stack[len(r.stack)-1] = c
	}
	cb := r.onChange
	r.mu.Unlock()
	if cb != nil {
		cb(cloneRoute(c), "replace")
	}
	return c
}

// Reset clears the stack down to a single root route.
func (r *Router) Reset(root Route) Route {
	if root.Path == "" {
		root.Path = "/"
	}
	c := cloneRoute(root)
	r.mu.Lock()
	r.stack = []Route{c}
	cb := r.onChange
	r.mu.Unlock()
	if cb != nil {
		cb(cloneRoute(c), "reset")
	}
	return c
}

func cloneRoute(rt Route) Route {
	if len(rt.Params) > 0 {
		cp := make(map[string]string, len(rt.Params))
		for k, v := range rt.Params {
			cp[k] = v
		}
		rt.Params = cp
	}
	return rt
}
