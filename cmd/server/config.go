package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/kirill-scherba/teleauth"
)

// Config holds application configuration data and telegram bot token
type Config struct {
	HTTPPort         int    `json:"http_port"`
	HTTPHost         string `json:"http_host"`
	TelegramBotToken string `json:"telegram_bot_token"`
}

// NewConfig creates a new Config instance and loads it from the config file.
func NewConfig(appConfigGroup, appShortName string) (conf *Config, err error) {
	conf = &Config{}
	err = conf.load(appConfigGroup, appShortName)
	return
}

// Load loads application configuration from the config file.
//
// Parameters:
//  - appConfigGroup: Configuration group name
//  - appShortName: Application short name
//
// Returns:
//  - err: Error if configuration file can't be loaded or parsed.
func (config *Config) load(appConfigGroup, appShortName string) (err error) {

	// Get config file name
	name, err := teleauth.ConfigPath(appConfigGroup, appShortName, "config.json")
	if err != nil {
		err = fmt.Errorf("can't get user config name: %v", err)
		return
	}

	// Open config file
	file, err := os.Open(name)
	if err != nil {
		err = fmt.Errorf("can't open config file: %v", err)
		return
	}

	// Parse config file
	err = json.NewDecoder(file).Decode(config)
	if err != nil {
		err = fmt.Errorf("can't parse config file: %v", err)
		return
	}

	return
}
