package cmd

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/domail-io/domail-cli/internal/auth"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func NewLoginCmd() *cobra.Command {
	var passwordStdin bool
	var wsPasswordStdin bool
	var loginWSUser string
	var loginWSPass string

	cmd := &cobra.Command{
		Use:   "login",
		Short: "Authenticate with Domail and securely persist session tokens",
		Long: `Authenticates against /rs/login and saves the session in the OS Keyring (Tier 1)
or an XDG-compliant permission-restricted session file (Tier 2).
Credentials can be provided interactively via masked TTY prompt, standard input (--password-stdin),
or environment variables. Direct password flags are deprecated to prevent process-table leakage.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := GetInputClient(cmd.Context())
			if err != nil {
				return err
			}

			user := username
			if user == "" {
				user = os.Getenv("DOMAIL_USERNAME")
			}

			pass := password
			if pass == "" {
				pass = os.Getenv("DOMAIL_PASSWORD")
			}

			// 1. Resolve Username
			if user == "" {
				if isInteractive(os.Stdin) {
					fmt.Fprint(os.Stderr, "Enter Domail username: ")
					reader := bufio.NewReader(os.Stdin)
					input, err := reader.ReadString('\n')
					if err != nil {
						return fmt.Errorf("failed to read username: %w", err)
					}
					user = strings.TrimSpace(input)
				} else {
					return errors.New("username is required (specify via --username or DOMAIL_USERNAME environment variable)")
				}
			}

			// 2. Resolve Password
			if passwordStdin {
				// Read password from standard input
				data, err := io.ReadAll(os.Stdin)
				if err != nil {
					return fmt.Errorf("failed to read password from stdin: %w", err)
				}
				pass = strings.TrimSpace(string(data))
			} else if pass == "" {
				if isInteractive(os.Stdin) {
					fmt.Fprintf(os.Stderr, "Enter password for %s: ", user)
					bytePass, err := term.ReadPassword(int(os.Stdin.Fd()))
					fmt.Fprintln(os.Stderr)
					if err != nil {
						return fmt.Errorf("failed to read password: %w", err)
					}
					pass = strings.TrimSpace(string(bytePass))
				} else {
					return errors.New("password required: supply via --password-stdin, DOMAIL_PASSWORD env var, or interactive TTY")
				}
			}

			if pass == "" {
				return errors.New("password cannot be empty")
			}

			// 3. Resolve Optional Ingestion REST WS Credentials
			wsUser := loginWSUser
			if wsUser == "" {
				wsUser = wsUsername
			}
			if wsUser == "" {
				wsUser = os.Getenv("DOMAIL_WS_USERNAME")
			}

			wsPass := loginWSPass
			if wsPass == "" {
				wsPass = wsPassword
			}
			if wsPass == "" {
				wsPass = os.Getenv("DOMAIL_WS_PASSWORD")
			}

			if wsUser != "" && wsPasswordStdin {
				data, err := io.ReadAll(os.Stdin)
				if err != nil {
					return fmt.Errorf("failed to read ws-password from stdin: %w", err)
				}
				wsPass = strings.TrimSpace(string(data))
			} else if wsUser != "" && wsPass == "" && isInteractive(os.Stdin) {
				fmt.Fprintf(os.Stderr, "Enter Ingestion WS password for %s: ", wsUser)
				byteWSPass, err := term.ReadPassword(int(os.Stdin.Fd()))
				fmt.Fprintln(os.Stderr)
				if err == nil {
					wsPass = strings.TrimSpace(string(byteWSPass))
				}
			}

			// 4. Authenticate upstream
			tok, err := c.Login(cmd.Context(), user, pass)
			if err != nil {
				return fmt.Errorf("login failed: %w", err)
			}

			// 5. Construct and persist session
			sess, err := auth.NewSession(c.BaseURL, user, tok)
			if err != nil {
				return fmt.Errorf("failed to parse token session: %w", err)
			}
			if wsUser != "" {
				sess.WSUsername = wsUser
				sess.WSPassword = wsPass
			}

			store, err := GetStore()
			if err != nil {
				return err
			}
			if err := store.Save(sess); err != nil {
				return fmt.Errorf("failed to persist authentication session: %w", err)
			}

			// 6. Present confirmation
			if stringsEqualFold(format, "json") {
				output := map[string]interface{}{
					"status":       "success",
					"endpoint":     c.BaseURL,
					"username":     user,
					"storage_tier": store.Tier(),
					"token":        tok,
					"expiry":       sess.Expiry.Format(time.RFC3339),
				}
				if wsUser != "" {
					output["ws_username"] = wsUser
				}
				data, _ := json.MarshalIndent(output, "", "  ")
				fmt.Println(string(data))
				return nil
			}

			fmt.Println("Login successful!")
			fmt.Printf("  Endpoint:     %s\n", c.BaseURL)
			fmt.Printf("  Identity:     %s\n", user)
			fmt.Printf("  Storage Tier: %s\n", store.Tier())
			if !sess.Expiry.IsZero() {
				remaining := time.Until(sess.Expiry)
				fmt.Printf("  Expires In:   %s (%s)\n", formatDuration(remaining), sess.Expiry.Local().Format("2006-01-02 15:04:05"))
			}
			if wsUser != "" {
				fmt.Printf("  WS Ingestion: Configured (user: %s)\n", wsUser)
			}
			fmt.Println("\nSession saved securely. Subsequent commands will authenticate automatically.")
			return nil
		},
	}

	cmd.Flags().BoolVar(&passwordStdin, "password-stdin", false, "Read password from standard input")
	cmd.Flags().BoolVar(&wsPasswordStdin, "ws-password-stdin", false, "Read Ingestion WS password from standard input")
	cmd.Flags().StringVar(&loginWSUser, "ws-user", "", "Optional Ingestion WS username to cache in session")
	cmd.Flags().StringVar(&loginWSPass, "ws-pass", "", "Optional Ingestion WS password to cache in session")

	return cmd
}

func isInteractive(f *os.File) bool {
	return term.IsTerminal(int(f.Fd()))
}
