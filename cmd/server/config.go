package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	HTTPPort         int    `json:"http_port"`
	HTTPHost         string `json:"http_host"`
	TelegramBotToken string `json:"telegram_bot_token"`
}

func NewConfig(appConfigGroup, appShortName string) (conf *Config, err error) {
	conf = &Config{}
	err = conf.load(appConfigGroup, appShortName)
	return
}

func (config *Config) load(appConfigGroup, appShortName string) (err error) {

	// Get default go config folder
	dir, err := os.UserConfigDir()
	if err != nil {
		err = fmt.Errorf("can't get user config dir: %v", err)
		return
	}

	// Open config file
	name := dir + "/" + appConfigGroup + "/" + appShortName + "/config.json"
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
