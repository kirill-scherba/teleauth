package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
)

var startCmd = &cobra.Command{
	Use:   "start [username]",
	Short: "Start the authentication process",
	Long:  `Sends a request to the teleauth server to start the authentication process. The server will then send a code to the user's Telegram.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		username := args[0]
		url := serverURL + "/api/v1/auth/start"

		payload, err := json.Marshal(map[string]string{"username": username})
		if err != nil {
			return fmt.Errorf("failed to create request payload: %w", err)
		}

		resp, err := http.Post(url, "application/json", bytes.NewBuffer(payload))
		if err != nil {
			return fmt.Errorf("failed to send request to server: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("server returned an error: %s", resp.Status)
		}

		fmt.Println("Successfully requested code. Please check your Telegram messages.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(startCmd)
	startCmd.Flags().StringVar(&serverURL, "url", "http://localhost:8050", "Teleauth server URL")
}
