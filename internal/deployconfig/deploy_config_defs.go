package deployconfig

type RootConfig struct {
	Config      AppConfig               `toml:"config"`
	LocalScript map[string]ScriptConfig `toml:"local-script"`
}

type AppConfig struct {
	AppName      string   `toml:"app-name"`
	UseTaskfile  bool     `toml:"use-taskfile"`
	BuildTasks   []string `toml:"build-tasks"`
	PublishTasks []string `toml:"publish-tasks"`
}

type ScriptConfig struct {
	Commands []string `toml:"commands"`
}
