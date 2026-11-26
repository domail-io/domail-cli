package cmd

import (
	"log"
	"log/slog"
	"os"

	domailmcp "github.com/domail-io/domail-cli/internal/mcp"
	"github.com/spf13/cobra"
)

func initMCPServerLogging() {
	// Rebind standard Go logger to Stderr
	log.SetOutput(os.Stderr)
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds | log.Lshortfile)

	// Configure structured slog output to write exclusively to Stderr
	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	slog.SetDefault(slog.New(handler))
}

func NewMcpCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "mcp",
		Short: "Start Domail stdio MCP server",
		Long: `Starts the Model Context Protocol server communicating over standard input and output (stdio).
All diagnostic messages and logs are routed strictly to standard error (stderr), keeping
standard output (stdout) dedicated exclusively to JSON-RPC 2.0 framing frames.`,
		Run: func(cmd *cobra.Command, args []string) {
			initMCPServerLogging()
			slog.Info("initializing domail mcp server process", "pid", os.Getpid(), "version", Version)

			c, err := GetClient(cmd.Context())
			if err != nil {
				log.Fatalf("Failed to initialize Domail client: %v", err)
			}

			server := domailmcp.NewServer(Version, c)
			if err := server.Run(cmd.Context()); err != nil {
				log.Fatalf("MCP server failed: %v", err)
			}
		},
	}
}
