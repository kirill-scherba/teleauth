package teleauth

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/kirill-scherba/log"
)

// AuthStartRequest is a request for starting the authentication process.
type AuthStartRequest struct {
	Username string `json:"username"`
}

// HandleAuthStart is a HTTP handler for starting the authentication process.
//
// It expects a JSON body with a single field "username". If the request
// method is not POST or the body is invalid, it returns an error
// response.
//
// If the username is not found in the database, it returns a 404 status
// code with an error message.
//
// If the database query fails, it returns a 500 status code with an
// error message.
//
// If the code sending fails, it returns a 500 status code with an error
// message.
//
// On success, it returns a 200 status code with a success message.
func (t *Teleauth) HandleAuthStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")

	var req AuthStartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	// Sanitize username
	if len(req.Username) > 0 && req.Username[0] == '@' {
		req.Username = req.Username[1:]
	}

	chatID, err := t.db.GetChatID(req.Username)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warnf("username not found in db: %s", req.Username)
			http.Error(w, `{"error": "user_not_found", "message": "Please start the bot in Telegram first."}`, http.StatusNotFound)
			return
		}
		log.Errorf("database error on get chat_id: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if err := t.sendCode(chatID); err != nil {
		log.Errorf("failed to send code: %v", err)
		http.Error(w, "failed to send code", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, `{"status": "ok", "message": "code sent"}`)
}

// AuthVerifyRequest is a request for verifying the authentication code.
type AuthVerifyRequest struct {
	Username string `json:"username"`
	Code     string `json:"code"`
}

// HandleAuthVerify is a HTTP handler for verifying the authentication code.
//
// It expects a JSON body with two fields: "username" and "code". If the request
// method is not POST or the body is invalid, it returns an error response.
//
// If the username is not found in the database, it returns a 404 status code
// with an error message.
//
// If the database query fails, it returns a 500 status code with an error
// message.
//
// If the code is invalid or expired, it returns a 401 status code with an
// error message.
//
// On success, it returns a 200 status code with a success message and a real API
// token/key.
func (t *Teleauth) HandleAuthVerify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")

	var req AuthVerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	// Sanitize username
	if len(req.Username) > 0 && req.Username[0] == '@' {
		req.Username = req.Username[1:]
	}

	chatID, err := t.db.GetChatID(req.Username)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warnf("username not found in db during verify: %s", req.Username)
			http.Error(w, `{"error": "user_not_found"}`, http.StatusNotFound)
			return
		}
		log.Errorf("database error on get chat_id: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if t.verifyCode(chatID, req.Code) {
		// TODO: Generate and return a real API token/key here
		w.WriteHeader(http.StatusOK)
		// For now, just return a success message and a fake token
		fmt.Fprintln(w, `{"status": "ok", "token": "your-secret-api-token-here"}`)
		log.Infof("successful auth for @%s (chat_id: %d)", req.Username, chatID)
	} else {
		http.Error(w, "invalid code", http.StatusUnauthorized)
		log.Warnf("failed auth attempt for @%s (chat_id: %d)", req.Username, chatID)
	}
}
