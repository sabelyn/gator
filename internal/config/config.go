package config

import (
	"encoding/json"
	"os"
)

const (
	configFilename = ".gatorconfig.json"
)

type Config struct{
	DbUrl string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}
func(cfg *Config) SetUser(name string) error {
	if name == cfg.CurrentUserName {
		return nil
	}
	cfg.CurrentUserName = name
	err := writeConfig(cfg)
	if err != nil {
		return err
	}
	return nil
}

func Read() (Config, error) {
	var cfg Config
	path, err := getConfigPath()
	if err != nil {
		return cfg, err
	}

	file, err := os.Open(path)
	if err != nil {
		return cfg, err
	}

	defer file.Close()

	data := make([]byte, 1024)
	bytes, err := file.Read(data)
	if err != nil {
		return cfg, err
	}

	err = json.Unmarshal(data[:bytes], &cfg)
	if err != nil {
		return cfg, err
	}

	return cfg, nil
}

func getConfigPath() (string, error) {
	dir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	path := dir + string(os.PathSeparator) + configFilename
	return path, nil
}

func writeConfig(cfg *Config) error {
	path, err := getConfigPath()
	if err != nil {
		return err
	}

	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}

	file, err := os.Create(path)
	if err != nil {
		return err
	}

	defer file.Close()
	_, err = file.Write(data)
	if err != nil {
		return err
	}

	return nil
}
