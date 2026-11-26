package cmd

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/domail-io/domail-cli/internal/auth"
	"github.com/spf13/cobra"
)

func NewAuthCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Manage authentication sessions and credentials",
		Long:  `Inspect active authentication status, inspect storage tiers, and log out of Domail Cloud sessions.`,
	}

	cmd.AddCommand(newAuthStatusCmd())
	cmd.AddCommand(newLogoutCmd())

	return cmd
}

func newAuthStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Display active identity, token expiration, and storage tier",
		RunE: func(cmd *cobra.Command, args []string) error {
			store, err := GetStore()
			if err != nil {
				return err
			}

			endpoint := getEffectiveURL()
			sess, err := store.Load(endpoint)

			if stringsEqualFold(format, "json") {
				output := map[string]interface{}{
					"endpoint":     endpoint,
					"storage_tier": store.Tier(),
				}
				if err != nil || sess == nil {
					output["authenticated"] = false
					output["status"] = "unauthenticated"
				} else {
					output["authenticated"] = true
					output["username"] = sess.Username
					output["expiry"] = sess.Expiry.Format(time.RFC3339)
					output["expired"] = sess.IsExpired(auth.DefaultExpirySkew)
					output["ws_configured"] = sess.WSUsername != ""
					if sess.WSUsername != "" {
						output["ws_username"] = sess.WSUsername
					}
				}
				data, _ := json.MarshalIndent(output, "", "  ")
				fmt.Println(string(data))
				return nil
			}

			fmt.Println("Domail Cloud Identity Context:")
			fmt.Printf("  Endpoint:     %s\n", endpoint)
			fmt.Printf("  Storage Tier: %s\n", store.Tier())

			if err != nil || sess == nil {
				fmt.Println("  Token Status: Unauthenticated. Run 'domail login'.")
				return nil
			}

			fmt.Printf("  Username:     %s\n", sess.Username)

			if sess.Expiry.IsZero() {
				fmt.Println("  Token Status: Valid (No expiration timestamp)")
			} else if sess.IsExpired(0) {
				fmt.Printf("  Token Status: Expired (on %s)\n", sess.Expiry.Local().Format("2006-01-02 15:04:05"))
			} else if sess.IsExpired(auth.DefaultExpirySkew) {
				fmt.Printf("  Token Status: Expiring soon (within 60s window, expires %s)\n", sess.Expiry.Local().Format("2006-01-02 15:04:05"))
			} else {
				remaining := time.Until(sess.Expiry)
				fmt.Printf("  Token Status: Valid (Active)\n")
				fmt.Printf("  Expires In:   %s (%s)\n", formatDuration(remaining), sess.Expiry.Local().Format("2006-01-02 15:04:05"))
			}

			if sess.WSUsername != "" {
				fmt.Printf("  WS Ingestion: Configured (user: %s)\n", sess.WSUsername)
			} else {
				fmt.Println("  WS Ingestion: Not configured (run 'domail login --ws-username ...')")
			}

			return nil
		},
	}
}

func newLogoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Purge active session tokens and cached credentials",
		RunE: func(cmd *cobra.Command, args []string) error {
			store, err := GetStore()
			if err != nil {
				return err
			}

			endpoint := getEffectiveURL()
			if err := store.Delete(endpoint); err != nil {
				return fmt.Errorf("failed to remove session: %w", err)
			}

			fmt.Printf("Successfully logged out from %s.\nActive session purged from %s.\n", endpoint, store.Tier())
			return nil
		},
	}
}

func formatDuration(d time.Duration) string {
	d = d.Round(time.Minute)
	days := d / (24 * time.Hour)
	d -= days * 24 * time.Hour
	hours := d / time.Hour
	d -= hours * time.Hour
	minutes := d / time.Minute

	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	return fmt.Sprintf("%dm", minutes)
}

func stringsEqualFold(s1, s2 string) bool {
	return len(s1) == len(s2) && (s1 == s2 || (len(s1) > 0 && (s1[0]|0x20) == (s2[0]|0x20) && (s1 == "json" || s2 == "json")))
}
