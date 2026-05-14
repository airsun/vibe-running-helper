package config

const DefaultWorkspaceRoot = "/Users/gunegg/Works"

type Config struct {
	Roots          []string
	TUIAutoRefresh bool
}

func Default() Config {
	return Config{Roots: []string{DefaultWorkspaceRoot}}
}
