package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

type MCPServerConfig struct {
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env,omitempty"`
}

func NewSetupMCPCmd() *cobra.Command {
	var clientName string

	cmd := &cobra.Command{
		Use:   "setup-mcp",
		Short: "Register Domail MCP server into AI client configurations",
		Long:  `Automatically configures the Domail MCP server in local AI assistant tools like Claude Desktop, Antigravity, and Cursor.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			exePath, err := os.Executable()
			if err != nil {
				exePath = "domail"
			}

			serverCfg := MCPServerConfig{
				Command: exePath,
				Args:    []string{"mcp"},
				Env:     make(map[string]string),
			}
			if apiURL != "" {
				serverCfg.Env["DOMAIL_URL"] = apiURL
			}
			if token != "" {
				serverCfg.Env["DOMAIL_TOKEN"] = token
			}

			home, err := os.UserHomeDir()
			if err != nil {
				return fmt.Errorf("could not determine home dir: %w", err)
			}

			type TargetConfig struct {
				Name string
				Path string
			}

			targets := []TargetConfig{
				{
					Name: "Claude Desktop",
					Path: filepath.Join(getAppDataDir(home), "Claude", "claude_desktop_config.json"),
				},
				{
					Name: "Antigravity",
					Path: filepath.Join(home, ".gemini", "antigravity", "mcp_config.json"),
				},
			}

			for _, target := range targets {
				if clientName != "" && clientName != "all" && clientName != target.Name {
					continue
				}

				if err := updateConfigFile(target.Path, "domail", serverCfg); err != nil {
					fmt.Printf("Notice: Could not configure %s (%v)\n", target.Name, err)
				} else {
					fmt.Printf("Successfully registered Domail MCP server in %s: %s\n", target.Name, target.Path)
				}
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&clientName, "client", "all", "Target AI client: claude, antigravity, or all")
	return cmd
}

func getAppDataDir(home string) string {
	if appData := os.Getenv("APPDATA"); appData != "" {
		return appData
	}
	return filepath.Join(home, "AppData", "Roaming")
}

func updateConfigFile(path string, serverName string, serverCfg MCPServerConfig) error {
	dir := filepath.Dir(path)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return fmt.Errorf("directory does not exist: %s", dir)
	}

	configMap := make(map[string]interface{})
	if content, err := os.ReadFile(path); err == nil && len(content) > 0 {
		_ = json.Unmarshal(content, &configMap)
	}

	var mcpServers map[string]interface{}
	if existing, ok := configMap["mcpServers"].(map[string]interface{}); ok {
		mcpServers = existing
	} else {
		mcpServers = make(map[string]interface{})
		configMap["mcpServers"] = mcpServers
	}

	mcpServers[serverName] = serverCfg

	data, err := json.MarshalIndent(configMap, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}
