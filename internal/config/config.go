package config

const DefaultWorkspaceRoot = "/Users/gunegg/Works"

type Config struct {
	Roots []string
}

func Default() Config {
	return Config{Roots: []string{DefaultWorkspaceRoot}}
}
