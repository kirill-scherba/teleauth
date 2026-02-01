package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/spf13/cobra"
)

var verifyCmd = &cobra.Command{
	Use:   "verify [username] [code]",
	Short: "Verify the authentication code",
	Long:  `Sends the username and the one-time code to the server to get an API token.`,
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		username := args[0]
		code := args[1]
		url := serverURL + "/api/v1/auth/verify"

		payload, err := json.Marshal(map[string]string{
			"username": username,
			"code":     code,
		})
		if err != nil {
			return fmt.Errorf("failed to create request payload: %w", err)
		}

		resp, err := http.Post(url, "application/json", bytes.NewBuffer(payload))
		if err != nil {
			return fmt.Errorf("failed to send request to server: %w", err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("failed to read server response: %w", err)
		}

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("server returned an error: %s - %s", resp.Status, string(body))
		}

		var result map[string]string
		if err := json.Unmarshal(body, &result); err != nil {
			return fmt.Errorf("failed to parse server response: %w", err)
		}

		fmt.Println("Authentication successful!")
		fmt.Printf("Your token: %s\n", result["token"])

		return nil
	},
}

func init() {
	rootCmd.AddCommand(verifyCmd)
	verifyCmd.Flags().StringVar(&serverURL, "url", "http://localhost:8050", "Teleauth server URL")
}
