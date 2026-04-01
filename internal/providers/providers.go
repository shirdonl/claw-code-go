
package providers

type Provider interface {
    Generate(string) string
}

type Mock struct{}

func (m Mock) Generate(p string) string {
    return "mock: " + p
}
