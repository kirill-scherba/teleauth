package teleauth

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// Teleauth holds telegram bot token and authentification codes
type Teleauth struct {
	token string
	codes map[int]*authCode
	mutex *sync.RWMutex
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
func New(token string) (t *Teleauth, err error) {
	t = &Teleauth{
		token: token,
		codes: make(map[int]*authCode),
		mutex: &sync.RWMutex{},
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
	_, err = http.Post(url, "application/json", bytes.NewBuffer(requestBody))
	return
}

// generateCode generates a random numeric code of a given length
func (t *Teleauth) generateCode(length int) string {
	code := ""
	for range length {
		code += fmt.Sprintf("%d", rand.Intn(10))
	}
	return code
}
