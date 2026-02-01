package main

import (
	"encoding/json"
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

type apiServer struct {
	tele *teleauth.Teleauth
}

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
	if conf.TelegramBotToken == "" {
		log.Errorf("telegram_bot_token is not set in config.json")
		os.Exit(1)
	}
	api := &apiServer{
		tele: teleauth.New(conf.TelegramBotToken),
	}
	log.Debugf("Teleauth created")

	// Register handlers
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/auth/start", api.handleAuthStart)
	mux.HandleFunc("/api/v1/auth/verify", api.handleAuthVerify)

	// Start HTTP server
	addr := fmt.Sprintf("%s:%d", conf.HTTPHost, conf.HTTPPort)
	log.Infof("starting server on %s", addr)
	err = http.ListenAndServe(addr, mux)
	if err != nil {
		log.Errorf("can't start http server, error: %v", err)
		os.Exit(1)
	}
}

type authStartRequest struct {
	ChatID int `json:"chat_id"`
}

func (a *apiServer) handleAuthStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req authStartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := a.tele.SendCode(req.ChatID); err != nil {
		log.Errorf("failed to send code: %v", err)
		http.Error(w, "failed to send code", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, `{"status": "ok", "message": "code sent"}`)
}

type authVerifyRequest struct {
	ChatID int    `json:"chat_id"`
	Code   string `json:"code"`
}

func (a *apiServer) handleAuthVerify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req authVerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if a.tele.VerifyCode(req.ChatID, req.Code) {
		// TODO: Generate and return a real API token/key here
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		// For now, just return a success message and a fake token
		fmt.Fprintln(w, `{"status": "ok", "token": "your-secret-api-token-here"}`)
		log.Infof("successful auth for chat_id: %d", req.ChatID)
	} else {
		http.Error(w, "invalid code", http.StatusUnauthorized)
		log.Warnf("failed auth attempt for chat_id: %d", req.ChatID)
	}
}
