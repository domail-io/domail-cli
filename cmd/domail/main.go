package main

import (
	"context"
	"fmt"
	"os"

	"github.com/domail-io/domail-cli/internal/cmd"
)

func main() {
	ctx := context.Background()
	rootCmd := cmd.NewRootCmd()

	if err := rootCmd.ExecuteContext(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
