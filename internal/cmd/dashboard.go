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

func NewDashboardCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "dashboard",
		Short: "Query dashboard analytics and update data",
	}

	cmd.AddCommand(newDashboardChartCmd())
	cmd.AddCommand(newDashboardUpdateCmd())

	return cmd
}

func newDashboardChartCmd() *cobra.Command {
	var period string
	var scenariosStr string
	var trackLinksStr string

	cmd := &cobra.Command{
		Use:   "chart",
		Short: "Query human-opened track links chart data",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			req := &client.DashboardTrackLinkUserOpensChartRequest{
				ColumnType:     strings.ToUpper(period),
				Scenarios:      []string{},
				TrackLinkNames: []string{},
			}

			if scenariosStr != "" {
				for _, s := range strings.Split(scenariosStr, ",") {
					if trimmed := strings.TrimSpace(s); trimmed != "" {
						req.Scenarios = append(req.Scenarios, trimmed)
					}
				}
			}

			if trackLinksStr != "" {
				for _, l := range strings.Split(trackLinksStr, ",") {
					if trimmed := strings.TrimSpace(l); trimmed != "" {
						req.TrackLinkNames = append(req.TrackLinkNames, trimmed)
					}
				}
			}

			resp, err := c.GetTrackLinkUserOpensChart(cmd.Context(), req)
			if err != nil {
				return fmt.Errorf("failed to get dashboard chart: %w", err)
			}

			if format == "json" {
				data, _ := json.MarshalIndent(resp, "", "  ")
				fmt.Println(string(data))
				return nil
			}

			fmt.Printf("Dashboard Chart: Track Link User Opens (Period: %s)\n\n", resp.ColumnType)

			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			header := "SERIES"
			for _, k := range resp.DataKeys {
				header += "\t" + k
			}
			fmt.Fprintln(w, header)

			for _, item := range resp.Data {
				name := item.TrackLinkName
				if name == "" {
					name = item.Scenario
				}
				if name == "" {
					name = "All Opens"
				}
				row := name
				for _, val := range item.Data {
					if val > 0 && val <= 1 {
						row += fmt.Sprintf("\t%.1f%%", val*100)
					} else {
						row += fmt.Sprintf("\t%.0f", val)
					}
				}
				fmt.Fprintln(w, row)
			}
			return w.Flush()
		},
	}

	cmd.Flags().StringVar(&period, "period", "THIS_DAY", "Period type: TODAY, THIS_DAY, WEEK, MONTH")
	cmd.Flags().StringVar(&scenariosStr, "scenarios", "", "Comma-separated list of scenario names (optional)")
	cmd.Flags().StringVar(&trackLinksStr, "links", "", "Comma-separated list of track link names (optional)")

	return cmd
}

func newDashboardUpdateCmd() *cobra.Command {
	var from string
	var to string

	cmd := &cobra.Command{
		Use:   "update",
		Short: "Trigger recalculation of dashboard aggregation tables for a date range",
		RunE: func(cmd *cobra.Command, args []string) error {
			if from == "" || to == "" {
				return fmt.Errorf("both --from and --to are required (YYYY-MM-DD)")
			}

			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			fmt.Printf("Triggering dashboard aggregation update for %s to %s...\n", from, to)
			err = c.UpdateDashboardData(cmd.Context(), from, to)
			if err != nil {
				return fmt.Errorf("dashboard update failed: %w", err)
			}

			fmt.Println("Dashboard aggregation updated successfully.")
			return nil
		},
	}

	cmd.Flags().StringVar(&from, "from", "", "Start date YYYY-MM-DD (required)")
	cmd.Flags().StringVar(&to, "to", "", "End date YYYY-MM-DD (required)")
	_ = cmd.MarkFlagRequired("from")
	_ = cmd.MarkFlagRequired("to")

	return cmd
}
