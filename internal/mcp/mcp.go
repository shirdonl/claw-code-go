
package mcp

type Registry struct {
    items map[string]string
}

func New() *Registry {
    return &Registry{items: map[string]string{}}
}

func (r *Registry) Register(k, v string) {
    r.items[k] = v
}
