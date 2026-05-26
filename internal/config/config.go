package config

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/bayar101/rss/internal/database"
)

type Config struct {
	DbURL string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
	CurrentUser database.User `json:"current_user"`
}


const (
	configFileName = ".gatorconfig.json"
)

func Read () (*Config, error) {
	filePath, err := getConfigPath()
	if err != nil {
		return nil, err
	}
	data, err :=os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	var config Config
	json.Unmarshal(data, &config)

	return &config, nil
}

func (c *Config) SetUser(user database.User) (config *Config, err error) {
	c.CurrentUser = user
	err = write(*c)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func write(cfg Config) error {
	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}

	filePath, err := getConfigPath()
	if err != nil {
		return err
	}
	err = os.WriteFile(filePath, data, 0644)
	if err != nil {
		return err
	}
	return nil
} 

func getConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, configFileName), nil
}