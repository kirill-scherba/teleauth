package teleauth

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"

	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/kirill-scherba/log"
)

const (
	telegramApiUrl = "https://api.telegram.org/bot"
	codeLen        = 5
	codeTTL        = 5 * time.Minute
)

// Teleauth holds telegram bot token and authentification codes
type Teleauth struct {
	db    *DB               // Database
	token string            // Telegram bot token
	codes map[int]*authCode // Auth codes
	mutex sync.RWMutex      // Mutex to protect access to codes
}

// authCode holds authentification code and its creation time
type authCode struct {
	code    string
	created time.Time
}

// Database is an interface for storing and retrieving user data.
type Database interface {
	StoreUser(username string, chatID int) error
}

// New creates a new Teleauth.
// Returns a new Teleauth or an error.
// Parameters:
//  - token: Telegram bot token
//  - appConfigGroup: Configuration group name
//  - appShortName: Application short name
// The appConfigGroup and appShortName are used to get the path to the database
// file. The database file is "teleauth.db" and is created if it does not exist.
// The path to the database file make as:
//	os.UserConfigDir() + "appConfigGroup/appShortName/teleauth.db"
func New(token, appConfigGroup, appShortName string) (t *Teleauth, err error) {

	// Get path to db
	dbPath, err := ConfigPath(appConfigGroup, appShortName, "teleauth.db")
	if err != nil {
		err = fmt.Errorf("can't get db path: %v", err)
		return
	}

	// Open database
	db, err := connDB(dbPath)
	if err != nil {
		err = fmt.Errorf("failed to create database: %w", err)
		return
	}
	log.Debugf("Database created", map[string]any{"path": dbPath})

	// Create new teleauth instance
	t = &Teleauth{
		db:    db,
		token: token,
		mutex: sync.RWMutex{},
		codes: make(map[int]*authCode),
	}

	// Start polling for updates from Telegram
	// ctx, cancel := context.WithCancel(context.Background())
	// defer cancel()
	go t.startPolling(context.Background())

	return
}

// ConfigPath returns the path to a configuration file. The path is as:
//	os.UserConfigDir() + "appConfigGroup/appShortName/fileName"
// Usually this function is used to get the path to config file in the same 
// directory as the database file is stored.
func ConfigPath(appConfigGroup, appShortName, fileName string) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("can't get user config dir: %w", err)
	}
	return filepath.Join(dir, appConfigGroup, appShortName, fileName), nil
}

// sendCode sends authentification code to telegram user by chatID
func (t *Teleauth) sendCode(chatID int) (err error) {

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

// verifyCode checks if the provided code is valid for the given chatID.
// It returns true if the code is correct and not expired.
func (t *Teleauth) verifyCode(chatID int, code string) bool {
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

// startPolling starts listening for updates from Telegram.
// It should be run in a separate goroutine.
func (t *Teleauth) startPolling(ctx context.Context) {
	log.Println("Starting Telegram updates polling...")
	updateOffset := 0

	for {
		select {
		case <-ctx.Done():
			log.Println("Stopping Telegram polling.")
			return
		default:
			updates, err := t.getUpdates(updateOffset)
			if err != nil {
				log.Printf("Error getting updates: %v. Retrying in 5 seconds...", err)
				time.Sleep(5 * time.Second)
				continue
			}

			for _, update := range updates {
				if update.UpdateID >= updateOffset {
					updateOffset = update.UpdateID + 1
				}
				// Process only messages with text "/start"
				if update.Message != nil && update.Message.Text == "/start" {
					chat := update.Message.Chat
					if chat.Username == "" {
						log.Printf("User with chat_id %d pressed /start but has no username.", chat.ID)
						continue
					}
					log.Printf("Received /start from @%s (chat_id: %d)", chat.Username, chat.ID)
					if err := t.db.StoreUser(chat.Username, chat.ID); err != nil {
						log.Printf("Failed to store user @%s: %v", chat.Username, err)
					}
				}
			}
		}
	}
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

// --- Telegram API types for getUpdates ---

type tgUpdateResponse struct {
	Ok     bool       `json:"ok"`
	Result []tgUpdate `json:"result"`
}

type tgUpdate struct {
	UpdateID int        `json:"update_id"`
	Message  *tgMessage `json:"message"`
}

type tgMessage struct {
	Text string `json:"text"`
	Chat tgChat `json:"chat"`
}

type tgChat struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
}

// getUpdates retrieves new updates from Telegram API.
// It will block until new updates are available or until 60 seconds pass.
// It will return all updates with update_id greater than offset.
// If the Telegram API returns an error, or if the telegram API returned not ok,
// the function will return an error.
func (t *Teleauth) getUpdates(offset int) ([]tgUpdate, error) {
	resp, err := http.Get(fmt.Sprintf("%s%s/getUpdates?offset=%d&timeout=60", telegramApiUrl, t.token, offset))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var updateResp tgUpdateResponse
	if err := json.NewDecoder(resp.Body).Decode(&updateResp); err != nil {
		return nil, err
	}

	if !updateResp.Ok {
		return nil, fmt.Errorf("telegram API returned not ok")
	}

	return updateResp.Result, nil
}
