package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

func NewStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Check Domail API status and connectivity",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := GetClient(cmd.Context())
			if err != nil {
				c, err = GetInputClient(cmd.Context())
				if err != nil {
					return err
				}
			}

			res, err := c.IsAlive(cmd.Context())
			if err != nil {
				return fmt.Errorf("server is unreachable or returned error: %w", err)
			}

			if format == "json" {
				data, _ := json.MarshalIndent(res, "", "  ")
				fmt.Println(string(data))
				return nil
			}

			fmt.Printf("Domail API at %s is %s\n", c.BaseURL, res.Status)
			return nil
		},
	}
}
