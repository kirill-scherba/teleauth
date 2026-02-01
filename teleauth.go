package teleauth

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// Teleauth holds telegram bot token and authentification codes
type Teleauth struct {
	token string
	codes map[int]*authCode
	mutex sync.RWMutex
}

type authCode struct {
	code    string
	created time.Time
}

const (
	telegramApiUrl = "https://api.telegram.org/bot"
	codeLen        = 5
	codeTTL        = 5 * time.Minute
)

// New creates a new Teleauth
func New(token string) (t *Teleauth) {
	t = &Teleauth{
		token: token,
		codes: make(map[int]*authCode),
		mutex: sync.RWMutex{},
	}
	return
}

// SendCode sends authentification code to telegram user by chatID
func (t *Teleauth) SendCode(chatID int) (err error) {

	// Generate and save code
	code := t.generateCode(codeLen)
	t.mutex.Lock()
	t.codes[chatID] = &authCode{code: code, created: time.Now()}
	t.mutex.Unlock()

	// Send code to telegram
	url := telegramApiUrl + t.token + "/sendMessage"
	message := map[string]string{
		"chat_id": strconv.Itoa(chatID),
		"text":    "Your authentification code: " + code,
	}
	requestBody, _ := json.Marshal(message)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(requestBody))
	if err != nil {
		return fmt.Errorf("failed to send request to telegram: %w", err)
	}
	defer resp.Body.Close()

	// Check if Telegram API returned an error
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("telegram API error: status %s, body: %s", resp.Status, string(body))
	}

	// Optional: You can even parse the JSON response to check the "ok" field
	var tgResp struct {
		Ok bool `json:"ok"`
	}
	if json.NewDecoder(resp.Body).Decode(&tgResp); err == nil && !tgResp.Ok {
		// This part is for extra safety, usually status code check is enough
		return fmt.Errorf("telegram API reports failure, but with status 200 OK")
	}

	return nil
}

// VerifyCode checks if the provided code is valid for the given chatID.
// It returns true if the code is correct and not expired.
func (t *Teleauth) VerifyCode(chatID int, code string) bool {
	t.mutex.RLock()
	auth, ok := t.codes[chatID]
	t.mutex.RUnlock()

	if !ok {
		return false
	}

	if time.Since(auth.created) > codeTTL {
		// Code expired, remove it
		t.mutex.Lock()
		delete(t.codes, chatID)
		t.mutex.Unlock()
		return false
	}

	if auth.code == code {
		// Code is correct, remove it to prevent reuse
		t.mutex.Lock()
		delete(t.codes, chatID)
		t.mutex.Unlock()
		return true
	}

	return false
}

// generateCode generates a random numeric code of a given length
func (t *Teleauth) generateCode(length int) string {
	b := make([]byte, length)
	n, err := io.ReadAtLeast(rand.Reader, b, length)
	if n != length || err != nil {
		// Fallback to less secure random for the rare case crypto/rand fails
		return fmt.Sprintf("%0*d", length, time.Now().UnixNano()%100000)
	}
	for i := 0; i < len(b); i++ {
		b[i] = (b[i] % 10) + '0'
	}
	return string(b)
}
