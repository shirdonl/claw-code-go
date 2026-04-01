
package plugins

type Hook func(string) string

type Pipeline struct {
    hooks []Hook
}

func New() *Pipeline {
    return &Pipeline{}
}

func (p *Pipeline) Use(h Hook) {
    p.hooks = append(p.hooks, h)
}

func (p *Pipeline) Run(input string) string {
    out := input
    for _, h := range p.hooks {
        out = h(out)
    }
    return out
}
