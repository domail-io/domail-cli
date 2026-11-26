package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/domail-io/domail-cli/internal/auth"
	"github.com/domail-io/domail-cli/internal/client"
	"github.com/spf13/cobra"
)

var (
	Version = "0.1.0"
	Commit  = "none"
	Date    = "unknown"

	apiURL     string
	apiPrefix  string
	token      string
	username   string
	password   string
	wsUsername string
	wsPassword string
	format     string

	sharedStore auth.Store
)

func NewRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "domail",
		Version: Version,
		Short:   "Domail CLI and MCP server",
		Long:    `A lightweight command line interface and MCP server to interact with Domail Cloud instances.`,
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			// Security deprecation warnings for raw password flags
			if cmd.Flags().Changed("password") {
				fmt.Fprintln(os.Stderr, "Warning: Passing secrets via --password command-line flag is deprecated and insecure. Use DOMAIL_PASSWORD, interactive prompts, or --password-stdin instead.")
			}
			if cmd.Flags().Changed("ws-password") {
				fmt.Fprintln(os.Stderr, "Warning: Passing secrets via --ws-password command-line flag is deprecated and insecure. Use DOMAIL_WS_PASSWORD, interactive prompts, or --password-stdin instead.")
			}
		},
	}

	defaultURL := os.Getenv("DOMAIL_URL")

	cmd.PersistentFlags().StringVarP(&apiURL, "url", "u", defaultURL, "Domail base URL (env: DOMAIL_URL)")
	cmd.PersistentFlags().StringVar(&apiPrefix, "api-prefix", os.Getenv("DOMAIL_API_PREFIX"), "Domail API prefix: rs (default cloud) or dr (containerized, env: DOMAIL_API_PREFIX)")
	cmd.PersistentFlags().StringVarP(&token, "token", "t", os.Getenv("DOMAIL_TOKEN"), "JWT bearer token (env: DOMAIL_TOKEN)")
	cmd.PersistentFlags().StringVar(&username, "username", os.Getenv("DOMAIL_USERNAME"), "Domail username (env: DOMAIL_USERNAME)")
	cmd.PersistentFlags().StringVar(&password, "password", os.Getenv("DOMAIL_PASSWORD"), "Domail password (DEPRECATED: use DOMAIL_PASSWORD or interactive prompt)")
	cmd.PersistentFlags().StringVar(&wsUsername, "ws-username", os.Getenv("DOMAIL_WS_USERNAME"), "Domail Ingestion/WS Basic Auth username (env: DOMAIL_WS_USERNAME)")
	cmd.PersistentFlags().StringVar(&wsPassword, "ws-password", os.Getenv("DOMAIL_WS_PASSWORD"), "Domail Ingestion/WS Basic Auth password (DEPRECATED: use DOMAIL_WS_PASSWORD)")
	cmd.PersistentFlags().StringVarP(&format, "format", "f", "table", "Output format: table or json")

	cmd.AddCommand(NewStatusCmd())
	cmd.AddCommand(NewLoginCmd())
	cmd.AddCommand(NewAuthCmd())
	cmd.AddCommand(newLogoutCmd())
	cmd.AddCommand(NewCommunicationsCmd())
	cmd.AddCommand(NewDashboardCmd())
	cmd.AddCommand(NewScenarioCmd())
	cmd.AddCommand(NewScriptCmd())
	cmd.AddCommand(NewTemplateCmd())
	cmd.AddCommand(NewBlacklistCmd())
	cmd.AddCommand(NewMcpCmd())
	cmd.AddCommand(NewSetupMCPCmd())
	cmd.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print domail version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("domail version %s (commit: %s, date: %s)\n", Version, Commit, Date)
		},
	})

	return cmd
}

// ResetFlags resets the root command flags to default/env values (useful for clean test execution)
func ResetFlags() {
	apiURL = os.Getenv("DOMAIL_URL")
	apiPrefix = os.Getenv("DOMAIL_API_PREFIX")
	token = os.Getenv("DOMAIL_TOKEN")
	username = os.Getenv("DOMAIL_USERNAME")
	password = os.Getenv("DOMAIL_PASSWORD")
	wsUsername = os.Getenv("DOMAIL_WS_USERNAME")
	wsPassword = os.Getenv("DOMAIL_WS_PASSWORD")
	format = "table"
	sharedStore = nil
}

// SetStore sets a custom store (useful for mocking during tests)
func SetStore(s auth.Store) {
	sharedStore = s
}

// GetStore returns the active TieredStore for credential persistence
func GetStore() (auth.Store, error) {
	if sharedStore != nil {
		return sharedStore, nil
	}
	store, err := auth.NewTieredStore()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize credential store: %w", err)
	}
	sharedStore = store
	return sharedStore, nil
}

func getEffectiveURL() string {
	if apiURL != "" {
		return apiURL
	}
	if envURL := os.Getenv("DOMAIL_URL"); envURL != "" {
		return envURL
	}
	return ""
}

// GetInputClient returns a client configured for Ingestion REST endpoints
func GetInputClient(ctx context.Context) (*client.Client, error) {
	effectiveURL := getEffectiveURL()
	if effectiveURL == "" {
		return nil, errors.New("missing required Domail base URL; specify via --url or DOMAIL_URL=https://<tenant>.cloud.domail.io")
	}

	// 1. Resolve Token: Priority Flag -> Env
	effectiveToken := token
	if effectiveToken == "" {
		effectiveToken = os.Getenv("DOMAIL_TOKEN")
	}

	// 2. Resolve Stored Session if Token is not explicitly passed
	var session *auth.Session
	store, err := GetStore()
	if err == nil && store != nil {
		sess, err := store.Load(effectiveURL)
		if err == nil && sess != nil {
			session = sess
			if effectiveToken == "" && !sess.IsExpired(auth.DefaultExpirySkew) {
				effectiveToken = sess.AccessToken
			}
		}
	}

	c := client.New(effectiveURL, effectiveToken)

	effectivePrefix := apiPrefix
	if effectivePrefix == "" {
		effectivePrefix = os.Getenv("DOMAIL_API_PREFIX")
	}
	if effectivePrefix != "" {
		c.SetAPIPrefix(effectivePrefix)
	}

	// 3. Resolve WS Ingestion Credentials
	effectiveWSUser := wsUsername
	if effectiveWSUser == "" {
		effectiveWSUser = os.Getenv("DOMAIL_WS_USERNAME")
	}
	effectiveWSPass := wsPassword
	if effectiveWSPass == "" {
		effectiveWSPass = os.Getenv("DOMAIL_WS_PASSWORD")
	}

	// Priority 1: explicitly passed --ws-username / --ws-password (or env)
	if effectiveWSUser != "" {
		c.SetWSAuth(effectiveWSUser, effectiveWSPass)
	} else if session != nil && session.WSUsername != "" && session.WSPassword != "" {
		// Priority 2: credentials loaded from securely persisted session
		c.SetWSAuth(session.WSUsername, session.WSPassword)
	} else {
		// Priority 3: fallback to global username/password
		effectiveUser := username
		if effectiveUser == "" {
			effectiveUser = os.Getenv("DOMAIL_USERNAME")
		}
		effectivePass := password
		if effectivePass == "" {
			effectivePass = os.Getenv("DOMAIL_PASSWORD")
		}
		if c.WSUsername == "" && effectiveUser != "" {
			c.SetWSAuth(effectiveUser, effectivePass)
		}
	}

	return c, nil
}

// GetClient returns a configured Domail API client, resolving tokens via Flag -> Env -> Keyring/Session -> Auto-Login
func GetClient(ctx context.Context) (*client.Client, error) {
	c, err := GetInputClient(ctx)
	if err != nil {
		return nil, err
	}

	// If client already has a valid token (from flag, env, or unexpired stored session), return it
	if c.Token != "" {
		return c, nil
	}

	// Check if session exists but was expired
	effectiveURL := getEffectiveURL()
	store, _ := GetStore()
	if store != nil {
		if sess, err := store.Load(effectiveURL); err == nil && sess != nil && sess.IsExpired(0) {
			// Session is expired
			// Check if username and password were provided to re-authenticate
			effectiveUser := username
			if effectiveUser == "" {
				effectiveUser = os.Getenv("DOMAIL_USERNAME")
			}
			effectivePass := password
			if effectivePass == "" {
				effectivePass = os.Getenv("DOMAIL_PASSWORD")
			}
			if effectiveUser != "" && effectivePass != "" {
				tok, err := c.Login(ctx, effectiveUser, effectivePass)
				if err != nil {
					return nil, fmt.Errorf("re-authentication failed: %w", err)
				}
				c.SetToken(tok)
				if newSess, err := auth.NewSession(effectiveURL, effectiveUser, tok); err == nil {
					newSess.WSUsername = sess.WSUsername
					newSess.WSPassword = sess.WSPassword
					_ = store.Save(newSess)
				}
				return c, nil
			}
			return nil, fmt.Errorf("session for %s expired on %s. Run 'domail login'", effectiveURL, sess.Expiry.Local().Format("2006-01-02 15:04:05"))
		}
	}

	// Fallback auto-login if user provided username & password via flags/env
	effectiveUser := username
	if effectiveUser == "" {
		effectiveUser = os.Getenv("DOMAIL_USERNAME")
	}
	effectivePass := password
	if effectivePass == "" {
		effectivePass = os.Getenv("DOMAIL_PASSWORD")
	}

	if effectiveUser != "" && effectivePass != "" {
		tok, err := c.Login(ctx, effectiveUser, effectivePass)
		if err != nil {
			return nil, fmt.Errorf("auto-login failed: %w", err)
		}
		c.SetToken(tok)
		if store != nil {
			if newSess, err := auth.NewSession(effectiveURL, effectiveUser, tok); err == nil {
				_ = store.Save(newSess)
			}
		}
		return c, nil
	}

	return nil, errors.New("unauthenticated: no active session found. Run 'domail login'")
}
