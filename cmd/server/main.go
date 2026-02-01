package main

import (
	"fmt"
	"os"

	"github.com/kirill-scherba/log"
	"github.com/kirill-scherba/teleauth"
)

const appName = "Telegram authentication server app"
const appShortName = "teleauth-server-app"
const appConfigGroup = "teleauth"
const appVersion = "0.0.1"

func main() {

	// Print app info
	fmt.Printf("%s %s\n", appName, appVersion)

	// Get application config
	conf, err := NewConfig(appConfigGroup, appShortName)
	if err != nil {
		log.Errorf(err.Error())
		os.Exit(1)
	}
	log.Debugf("Config loaded", map[string]any{"conf": *conf})

	// Create new teleauth
	_, err = teleauth.New(conf.TelegramBotToken)
	if err != nil {
		log.Errorf(err.Error())
		os.Exit(1)
	}
	log.Debugf("Teleauth created")

}
