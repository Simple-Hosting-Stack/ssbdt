package deployconfig

import (
	"os"

	"github.com/pelletier/go-toml/v2"
)

func LoadDeployConfig(file string) (*DeployConfig, error) {
	cfg := &DeployConfig{} // stays non-nil for an empty file
	data, errLoadingDeployConfigFile := os.ReadFile(file)
	if errLoadingDeployConfigFile != nil {
		return nil, errLoadingDeployConfigFile
	}

	errUnmarshallingDeployConfig := toml.Unmarshal(data, cfg)
	if errUnmarshallingDeployConfig != nil {
		return nil, errUnmarshallingDeployConfig
	}

	return cfg, nil
}

func (cfg *DeployConfig) SaveDeployConfig(file string) error {
	data, errMarshallingDeployConfig := toml.Marshal(cfg)
	if errMarshallingDeployConfig != nil {
		return errMarshallingDeployConfig
	}

	errSavingDeployConfigFile := os.WriteFile(file, data, 0644)
	if errSavingDeployConfigFile != nil {
		return errSavingDeployConfigFile
	}

	return nil
}
