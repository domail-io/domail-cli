package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/domail-io/domail-cli/internal/client"
	"github.com/spf13/cobra"
)

// NewBlacklistCmd creates the blacklist root command
func NewBlacklistCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "blacklist",
		Aliases: []string{"bl"},
		Short:   "Query and inspect suppressed email addresses",
	}

	cmd.AddCommand(newListBlacklistCmd())
	cmd.AddCommand(newCheckBlacklistCmd())

	return cmd
}

func newListBlacklistCmd() *cobra.Command {
	var scenarioID int32
	var sinceStr string
	var toStr string
	var blType string
	var email string
	var blockedOnly bool
	var limit int
	var start int
	var sort string
	var order string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List suppressed/unsubscribed addresses with incremental filters",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			req := &client.BlacklistListRequest{
				Limit: limit,
				Start: start,
				Sort:  sort,
				Order: order,
				Filter: client.BlacklistRequestFilter{
					Type: blType,
				},
			}

			if cmd.Flags().Changed("scenario-id") {
				req.Filter.ScenarioID = &scenarioID
			}

			if email != "" {
				req.Filter.Email = strings.ToLower(strings.TrimSpace(email))
			}

			if cmd.Flags().Changed("blocked") {
				req.Filter.Blocked = &blockedOnly
			}

			if sinceStr != "" {
				t, err := parseDate(sinceStr, false)
				if err != nil {
					return fmt.Errorf("invalid --since date: %w", err)
				}
				s := t.Format("2006-01-02T15:04:05")
				req.Filter.InsertedFrom = &s
			}

			if toStr != "" {
				t, err := parseDate(toStr, true)
				if err != nil {
					return fmt.Errorf("invalid --to date: %w", err)
				}
				s := t.Format("2006-01-02T15:04:05")
				req.Filter.InsertedTo = &s
			}

			resp, err := c.ListBlacklist(cmd.Context(), req)
			if err != nil {
				return fmt.Errorf("failed to list blacklist entries: %w", err)
			}

			if format == "json" {
				data, _ := json.MarshalIndent(resp, "", "  ")
				fmt.Println(string(data))
				return nil
			}

			fmt.Printf("Total count: %d (showing %d)\n\n", resp.Count, len(resp.Data))

			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "ID\tEMAIL\tSCENARIO\tBLOCKED\tINSERTED\tREASON")
			fmt.Fprintln(w, "--\t-----\t--------\t-------\t--------\t------")

			for _, entry := range resp.Data {
				scName := entry.ScenarioName
				if scName == "" && entry.ScenarioID != nil {
					scName = fmt.Sprintf("ID:%d", *entry.ScenarioID)
				}
				if scName == "" {
					scName = "GLOBAL"
				}

				blockedStr := "NO"
				if entry.Blocked {
					blockedStr = "YES"
				}

				fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%s\n",
					entry.ID,
					truncate(entry.Email, 35),
					scName,
					blockedStr,
					formatTime(entry.Inserted),
					truncate(entry.Reason, 40),
				)
			}
			return w.Flush()
		},
	}

	cmd.Flags().Int32Var(&scenarioID, "scenario-id", 0, "Filter by scenario ID")
	cmd.Flags().StringVar(&sinceStr, "since", "", "Filter records inserted after date/time (YYYY-MM-DD or RFC3339)")
	cmd.Flags().StringVar(&toStr, "to", "", "Filter records inserted before date/time (YYYY-MM-DD or RFC3339)")
	cmd.Flags().StringVar(&blType, "type", "ALL", "Filter by unsubscription type (GLOBAL, SCENARIO, ALL)")
	cmd.Flags().StringVar(&email, "email", "", "Filter by email address")
	cmd.Flags().BoolVar(&blockedOnly, "blocked", true, "Filter by blocked status (default true)")
	cmd.Flags().IntVar(&limit, "limit", 50, "Maximum number of records to return")
	cmd.Flags().IntVar(&start, "start", 0, "Pagination start index")
	cmd.Flags().StringVar(&sort, "sort", "inserted", "Sort column name")
	cmd.Flags().StringVar(&order, "order", "DESC", "Sort order direction (ASC or DESC)")

	return cmd
}

func newCheckBlacklistCmd() *cobra.Command {
	var scenarioID int32

	cmd := &cobra.Command{
		Use:   "check <email>",
		Short: "Check whether an email address is currently blocked",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			targetEmail := strings.ToLower(strings.TrimSpace(args[0]))
			var scPtr *int32
			if cmd.Flags().Changed("scenario-id") {
				scPtr = &scenarioID
			}

			isBlocked, entry, err := c.CheckBlacklist(cmd.Context(), targetEmail, scPtr)
			if err != nil {
				return fmt.Errorf("failed to check blacklist status: %w", err)
			}

			if format == "json" {
				res := map[string]interface{}{
					"email":   targetEmail,
					"blocked": isBlocked,
				}
				if entry != nil {
					res["entry"] = entry
				}
				data, _ := json.MarshalIndent(res, "", "  ")
				fmt.Println(string(data))
				if isBlocked {
					return fmt.Errorf("email %s is blacklisted", targetEmail)
				}
				return nil
			}

			if isBlocked && entry != nil {
				scName := entry.ScenarioName
				if scName == "" && entry.ScenarioID != nil {
					scName = fmt.Sprintf("ID:%d", *entry.ScenarioID)
				}
				if scName == "" {
					scName = "GLOBAL"
				}

				fmt.Printf("Status:   BLOCKED\n")
				fmt.Printf("Email:    %s\n", entry.Email)
				fmt.Printf("Scope:    %s\n", scName)
				fmt.Printf("Reason:   %s\n", entry.Reason)
				fmt.Printf("Inserted: %s\n", entry.Inserted)
				return fmt.Errorf("email %s is blacklisted", targetEmail)
			}

			fmt.Printf("Status:   NOT BLOCKED (Clean)\n")
			fmt.Printf("Email:    %s\n", targetEmail)
			return nil
		},
	}

	cmd.Flags().Int32Var(&scenarioID, "scenario-id", 0, "Scenario ID to check against")

	return cmd
}
