package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/kirill-scherba/log"
	"github.com/kirill-scherba/teleauth"
)

const appName = "Telegram authentication server app"
const appShortName = "teleauth-server-app"
const appConfigGroup = "teleauth"
const appVersion = "0.0.1"

// Teleauth server sample app main function.
//
// How to use:
//
// 1. Create telegram bot and get bot token (@teleauth_app_bot)
// 2. Set telegram bot token in config.json: { "http_port": 8050, "telegram_bot_token": "12345:QQQhhhppp" }
// 2. Run `go run ./cmd/server` from main project directory
//
// How to connect from terminal:
//
// 1. Go to https://core.telegram.org/bots/api
// 2. curl -X POST -H "Content-Type: application/json" http://localhost:8050/api/v1/auth/start -d '{"username": "KirillScherba"}'
// 3. curl -X POST -H "Content-Type: application/json" http://localhost:8050/api/v1/auth/verify -d '{"username": "KirillScherba", "code": "26085"}'
//
func main() {

	// Print app info
	fmt.Printf("%s %s\n", appName, appVersion)

	// Get application config
	conf, err := NewConfig(appConfigGroup, appShortName)
	if err != nil {
		log.Errorf(err.Error())
		os.Exit(1)
	}
	log.Debugf("config loaded", map[string]any{"conf": *conf})

	// Check telegram bot token is set in config
	if conf.TelegramBotToken == "" {
		log.Errorf("telegram_bot_token is not set in config.json")
		os.Exit(1)
	}

	// Create new teleauth instance
	tele, err := teleauth.New(conf.TelegramBotToken, appConfigGroup, appShortName)
	if err != nil {
		log.Errorf("can't create teleauth: %v", err)
		os.Exit(1)
	}
	log.Debugf("teleauth created")

	// Register teleauth handlers
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/auth/start", tele.HandleAuthStart)
	mux.HandleFunc("/api/v1/auth/verify", tele.HandleAuthVerify)

	// Start HTTP server
	addr := fmt.Sprintf("%s:%d", conf.HTTPHost, conf.HTTPPort)
	log.Infof("starting server on %s", addr)
	err = http.ListenAndServe(addr, mux)
	if err != nil {
		log.Errorf("can't start http server, error: %v", err)
		os.Exit(1)
	}
}
