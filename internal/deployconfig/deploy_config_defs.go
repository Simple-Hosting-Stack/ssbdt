package deployconfig

type RootConfig struct {
	Config       AppConfig               `toml:"config"`
	LocalScript  map[string]ScriptConfig `toml:"local-script"`
	ServerScript map[string]ScriptConfig `toml:"server-script"`
	RemoteConfig map[string]RemoteConfig `toml:"remote-config"`
}

type RemoteConfig struct {
	SSHConnectionName string `toml:"ssh-connection"`
	RemoteFolder      string `toml:"remote-folder"`
	IsVersioned       bool   `toml:"use-versioned"`
}

type AppConfig struct {
	AppName       string   `toml:"app-name"`
	UseTaskfile   bool     `toml:"use-taskfile"`
	UseMakeFile   bool     `toml:"use-makefile"`
	BuildTasks    []string `toml:"build-tasks"`
	PublishTasks  []string `toml:"publish-tasks"`
	PublishFolder string   `toml:"publish-folder"`
}

type ScriptConfig struct {
	Commands []string `toml:"commands"`
}
