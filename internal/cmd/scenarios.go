package cmd

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/domail-io/domail-cli/internal/client"
	"github.com/spf13/cobra"
)

func NewScenarioCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "scenario",
		Aliases: []string{"scenarios"},
		Short:   "Manage and configure Domail processing scenarios",
	}

	cmd.AddCommand(newListScenariosCmd())
	cmd.AddCommand(newGetScenarioCmd())
	cmd.AddCommand(newCreateScenarioCmd())
	cmd.AddCommand(newUpdateScenarioCmd())
	cmd.AddCommand(newDeleteScenarioCmd())
	cmd.AddCommand(newScenarioConstantsCmd())

	return cmd
}

func newListScenariosCmd() *cobra.Command {
	var limit int
	var start int
	var sortField string
	var order string
	var filterScenario string
	var filterCategory string
	var filterType string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List scenarios",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			req := &client.ScenarioListRequest{
				Start: start,
				Limit: limit,
				Sort:  sortField,
				Order: order,
				Filter: client.ScenarioRequestFilter{
					Scenario: filterScenario,
					Category: filterCategory,
					Type:     filterType,
				},
			}

			resp, err := c.ListScenarios(cmd.Context(), req)
			if err != nil {
				return fmt.Errorf("failed to list scenarios: %w", err)
			}

			out := cmd.OutOrStdout()
			if strings.EqualFold(format, "json") {
				data, _ := json.MarshalIndent(resp, "", "  ")
				fmt.Fprintln(out, string(data))
				return nil
			}

			fmt.Fprintf(out, "Total count: %d (showing %d)\n\n", resp.Count, len(resp.Data))

			w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "ID\tSCENARIO\tSCRIPT\tTEMPLATE\tTYPE\tENABLED")
			fmt.Fprintln(w, "--\t--------\t------\t--------\t----\t-------")

			for _, entry := range resp.Data {
				enabledStr := "true"
				if !entry.Enabled {
					enabledStr = "false"
				}
				fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%s\n",
					entry.ID,
					entry.Scenario,
					truncate(entry.ScriptName, 25),
					truncate(entry.TemplateName, 25),
					entry.Type,
					enabledStr,
				)
			}
			return w.Flush()
		},
	}

	cmd.Flags().IntVar(&limit, "limit", 50, "Maximum number of records to return")
	cmd.Flags().IntVar(&start, "start", 0, "Pagination start index")
	cmd.Flags().StringVar(&sortField, "sort", "scenario", "Sort field")
	cmd.Flags().StringVar(&order, "order", "ASC", "Sort order (ASC or DESC)")
	cmd.Flags().StringVar(&filterScenario, "scenario", "", "Filter by scenario name")
	cmd.Flags().StringVar(&filterCategory, "category", "", "Filter by category")
	cmd.Flags().StringVar(&filterType, "type", "", "Filter by type (STANDARD, TEMPLATE, SMTP, REPORT)")

	return cmd
}

func newGetScenarioCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Get scenario details by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid scenario ID: %s", args[0])
			}

			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			sc, err := c.GetScenario(cmd.Context(), id)
			if err != nil {
				return fmt.Errorf("failed to get scenario: %w", err)
			}

			out := cmd.OutOrStdout()
			if strings.EqualFold(format, "json") {
				data, _ := json.MarshalIndent(sc, "", "  ")
				fmt.Fprintln(out, string(data))
				return nil
			}

			fmt.Fprintf(out, "ID:          %d\n", sc.ID)
			fmt.Fprintf(out, "Scenario:    %s\n", sc.Scenario)
			fmt.Fprintf(out, "Description: %s\n", sc.Description)
			fmt.Fprintf(out, "Category:    %s\n", sc.Category)
			fmt.Fprintf(out, "Group:       %s\n", sc.Group)
			fmt.Fprintf(out, "Type:        %s\n", sc.Type)
			if sc.ScriptID != nil {
				fmt.Fprintf(out, "Script ID:   %d\n", *sc.ScriptID)
			}
			fmt.Fprintf(out, "Script Name: %s\n", sc.ScriptName)
			if sc.TemplateID != nil {
				fmt.Fprintf(out, "Template ID: %d\n", *sc.TemplateID)
			}
			fmt.Fprintf(out, "Template:    %s\n", sc.TemplateName)
			fmt.Fprintf(out, "Priority:    %t\n", sc.Priority)
			fmt.Fprintf(out, "Enabled:     %t\n", sc.Enabled)
			fmt.Fprintf(out, "Default:     %t\n", sc.IsDefault)
			if sc.ScenarioScript != "" {
				fmt.Fprintf(out, "Script(SpEL):%s\n", sc.ScenarioScript)
			}
			if sc.Created != "" {
				fmt.Fprintf(out, "Created:     %s by %s\n", sc.Created, sc.CreatedBy)
			}
			if sc.Changed != "" {
				fmt.Fprintf(out, "Changed:     %s by %s\n", sc.Changed, sc.ChangedBy)
			}
			return nil
		},
	}
}

func newCreateScenarioCmd() *cobra.Command {
	var scenarioName string
	var altName string
	var description string
	var category string
	var group string
	var scenarioType string
	var scriptID int64
	var templateID int64
	var priority bool
	var fromAddress string
	var fromName string
	var returnPathAddress string
	var bounceScenario string

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new scenario",
		RunE: func(cmd *cobra.Command, args []string) error {
			targetName := scenarioName
			if targetName == "" && altName != "" {
				targetName = altName
			}
			if targetName == "" {
				return fmt.Errorf("scenario name (--scenario or --name) is required")
			}
			if scriptID <= 0 {
				return fmt.Errorf("associated script ID (--script-id) is required")
			}

			if scenarioType == "" {
				scenarioType = "STANDARD"
			}

			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			newSc := &client.NewScenario{
				Scenario:    targetName,
				Description: description,
				Category:    category,
				Group:       group,
				Type:        scenarioType,
				ScriptID:    scriptID,
				Priority:    priority,
			}
			if cmd.Flags().Changed("template-id") {
				newSc.TemplateID = &templateID
			}

			res, err := c.CreateScenario(cmd.Context(), newSc)
			if err != nil {
				return fmt.Errorf("failed to create scenario: %w", err)
			}

			// Automatically configure scenario constants if provided
			var constantsToSet []client.ScenarioConstant
			if fromAddress != "" {
				constantsToSet = append(constantsToSet, client.ScenarioConstant{Name: "from.address", Value: fromAddress})
			}
			if fromName != "" {
				constantsToSet = append(constantsToSet, client.ScenarioConstant{Name: "from.name", Value: fromName})
			}
			if returnPathAddress != "" {
				constantsToSet = append(constantsToSet, client.ScenarioConstant{Name: "returnPath.address", Value: returnPathAddress})
			}
			if bounceScenario != "" {
				constantsToSet = append(constantsToSet, client.ScenarioConstant{Name: "monitorUndelivered.reporting.scenario", Value: bounceScenario})
			}

			if len(constantsToSet) > 0 {
				if _, setErr := c.SetScenarioConstants(cmd.Context(), res.ID, constantsToSet); setErr != nil {
					return fmt.Errorf("scenario created (ID: %d), but failed to set constants: %w", res.ID, setErr)
				}
			}

			out := cmd.OutOrStdout()
			if strings.EqualFold(format, "json") {
				data, _ := json.MarshalIndent(res, "", "  ")
				fmt.Fprintln(out, string(data))
				return nil
			}

			fmt.Fprintf(out, "Scenario successfully created (ID: %d, Name: %s)\n", res.ID, res.Scenario)
			if len(constantsToSet) > 0 {
				fmt.Fprintf(out, "Configured %d initial scenario constant(s).\n", len(constantsToSet))
			}
			fmt.Fprintf(out, "\nNOTE: Newly created scenarios are disabled by default.\nVerify script/template bindings and enable via:\n  domail scenario update %d --enabled\n", res.ID)
			return nil
		},
	}

	cmd.Flags().StringVar(&scenarioName, "scenario", "", "Scenario name (required)")
	cmd.Flags().StringVar(&altName, "name", "", "Alias for --scenario")
	cmd.Flags().StringVar(&description, "description", "", "Scenario description")
	cmd.Flags().StringVar(&category, "category", "", "Category name")
	cmd.Flags().StringVar(&group, "group", "", "Group name")
	cmd.Flags().StringVar(&scenarioType, "type", "STANDARD", "Scenario type (STANDARD, TEMPLATE, SMTP, REPORT)")
	cmd.Flags().Int64Var(&scriptID, "script-id", 0, "Associated script ID (required)")
	cmd.Flags().Int64Var(&templateID, "template-id", 0, "Associated template ID")
	cmd.Flags().BoolVar(&priority, "priority", false, "Set priority scenario flag")
	cmd.Flags().StringVar(&fromAddress, "from", "", "Initial default from.address constant")
	cmd.Flags().StringVar(&fromName, "from-name", "", "Initial default from.name constant")
	cmd.Flags().StringVar(&returnPathAddress, "return-path", "", "Initial default returnPath.address constant")
	cmd.Flags().StringVar(&bounceScenario, "bounce-scenario", "", "Initial default monitorUndelivered.reporting.scenario constant")

	_ = cmd.MarkFlagRequired("script-id")

	return cmd
}

func newUpdateScenarioCmd() *cobra.Command {
	var scenarioName string
	var altName string
	var description string
	var category string
	var group string
	var scriptID int64
	var templateID int64
	var priority bool
	var enabled bool
	var scenarioScript string
	var scriptFile string
	var altScriptFile string

	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update an existing scenario",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid scenario ID: %s", args[0])
			}

			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			// Fetch existing scenario to keep existing values for omitted flags
			existing, err := c.GetScenario(cmd.Context(), id)
			if err != nil {
				return fmt.Errorf("failed to fetch scenario %d: %w", id, err)
			}

			targetName := scenarioName
			if targetName == "" && altName != "" {
				targetName = altName
			}

			targetScriptID := scriptID
			if !cmd.Flags().Changed("script-id") && existing.ScriptID != nil {
				targetScriptID = *existing.ScriptID
			}

			targetDesc := existing.Description
			if cmd.Flags().Changed("description") {
				targetDesc = description
			}

			targetCat := existing.Category
			if cmd.Flags().Changed("category") {
				targetCat = category
			}

			targetGroup := existing.Group
			if cmd.Flags().Changed("group") {
				targetGroup = group
			}

			targetPrio := existing.Priority
			if cmd.Flags().Changed("priority") {
				targetPrio = priority
			}

			targetEnabled := existing.Enabled
			if cmd.Flags().Changed("enabled") {
				targetEnabled = enabled
			}

			targetSpel := existing.ScenarioScript
			targetFile := scriptFile
			if targetFile == "" && altScriptFile != "" {
				targetFile = altScriptFile
			}
			if targetFile != "" {
				data, err := os.ReadFile(targetFile)
				if err != nil {
					return fmt.Errorf("failed to read scenario script file %q: %w", targetFile, err)
				}
				targetSpel = string(data)
			} else if cmd.Flags().Changed("script") {
				targetSpel = scenarioScript
			}

			editSc := &client.EditScenario{
				Scenario:       existing.Scenario,
				Description:    targetDesc,
				Category:       targetCat,
				Group:          targetGroup,
				Priority:       targetPrio,
				Enabled:        targetEnabled,
				ScenarioScript: targetSpel,
				ScriptID:       targetScriptID,
				TemplateID:     existing.TemplateID,
			}
			if targetName != "" {
				editSc.Scenario = targetName
			}
			if cmd.Flags().Changed("template-id") {
				editSc.TemplateID = &templateID
			}

			res, err := c.UpdateScenario(cmd.Context(), id, editSc)
			if err != nil {
				return fmt.Errorf("failed to update scenario: %w", err)
			}

			out := cmd.OutOrStdout()
			if strings.EqualFold(format, "json") {
				data, _ := json.MarshalIndent(res, "", "  ")
				fmt.Fprintln(out, string(data))
				return nil
			}

			fmt.Fprintf(out, "Scenario successfully updated (ID: %d, Name: %s)\n", res.ID, res.Scenario)
			return nil
		},
	}

	cmd.Flags().StringVar(&scenarioName, "scenario", "", "Scenario name")
	cmd.Flags().StringVar(&altName, "name", "", "Alias for --scenario")
	cmd.Flags().StringVar(&description, "description", "", "Scenario description")
	cmd.Flags().StringVar(&category, "category", "", "Category name")
	cmd.Flags().StringVar(&group, "group", "", "Group name")
	cmd.Flags().Int64Var(&scriptID, "script-id", 0, "Associated script ID")
	cmd.Flags().Int64Var(&templateID, "template-id", 0, "Associated template ID")
	cmd.Flags().BoolVar(&priority, "priority", false, "Set priority scenario flag")
	cmd.Flags().BoolVar(&enabled, "enabled", true, "Enable scenario")
	cmd.Flags().StringVar(&scenarioScript, "script", "", "Scenario SpEL expression script")
	cmd.Flags().StringVarP(&scriptFile, "file", "F", "", "Path to file containing SpEL script")
	cmd.Flags().StringVar(&altScriptFile, "script-file", "", "Alias for --file")

	return cmd
}

func newDeleteScenarioCmd() *cobra.Command {
	var autoConfirm bool

	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a scenario by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid scenario ID: %s", args[0])
			}

			if !autoConfirm {
				fmt.Printf("Are you sure you want to delete scenario ID %d? [y/N]: ", id)
				reader := bufio.NewReader(os.Stdin)
				input, _ := reader.ReadString('\n')
				input = strings.TrimSpace(strings.ToLower(input))
				if input != "y" && input != "yes" {
					fmt.Println("Aborted.")
					return nil
				}
			}

			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			if err := c.DeleteScenario(cmd.Context(), id); err != nil {
				return fmt.Errorf("failed to delete scenario: %w", err)
			}

			fmt.Printf("Scenario %d successfully deleted.\n", id)
			return nil
		},
	}

	cmd.Flags().BoolVarP(&autoConfirm, "yes", "y", false, "Automatically confirm deletion")
	return cmd
}

func newScenarioConstantsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "constants",
		Aliases: []string{"constant", "const"},
		Short:   "Manage scenario constants and view system constant definitions",
	}

	cmd.AddCommand(newGetScenarioConstantsCmd())
	cmd.AddCommand(newSetScenarioConstantsCmd())
	cmd.AddCommand(newListConstantDefinitionsCmd())

	return cmd
}

func newGetScenarioConstantsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <scenario-id>",
		Short: "Get configured constants for a scenario",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid scenario ID: %s", args[0])
			}

			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			constants, err := c.GetScenarioConstants(cmd.Context(), id)
			if err != nil {
				return fmt.Errorf("failed to get constants for scenario %d: %w", id, err)
			}

			out := cmd.OutOrStdout()
			if strings.EqualFold(format, "json") {
				data, _ := json.MarshalIndent(constants, "", "  ")
				fmt.Fprintln(out, string(data))
				return nil
			}

			if len(constants) == 0 {
				fmt.Fprintf(out, "No custom constants configured for scenario %d.\n", id)
				return nil
			}

			w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "NAME\tVALUE\tDISPLAY NAME")
			fmt.Fprintln(w, "----\t-----\t------------")
			for _, item := range constants {
				disp := ""
				if item.DisplayName != nil {
					disp = *item.DisplayName
				}
				fmt.Fprintf(w, "%s\t%s\t%s\n", item.Name, item.Value, disp)
			}
			return w.Flush()
		},
	}
}

func newSetScenarioConstantsCmd() *cobra.Command {
	var pairs []string

	cmd := &cobra.Command{
		Use:   "set <scenario-id>",
		Short: "Set or update constants for a scenario",
		Long:  "Set constants using --constant name=value flags (e.g. --constant from.address=sender@domail.io)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid scenario ID: %s", args[0])
			}

			if len(pairs) == 0 {
				return fmt.Errorf("at least one constant must be specified via --constant name=value")
			}

			var toSet []client.ScenarioConstant
			for _, p := range pairs {
				parts := strings.SplitN(p, "=", 2)
				if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" {
					return fmt.Errorf("invalid constant format %q, expected name=value", p)
				}
				toSet = append(toSet, client.ScenarioConstant{
					Name:  strings.TrimSpace(parts[0]),
					Value: parts[1],
				})
			}

			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			res, err := c.SetScenarioConstants(cmd.Context(), id, toSet)
			if err != nil {
				return fmt.Errorf("failed to set constants for scenario %d: %w", id, err)
			}

			out := cmd.OutOrStdout()
			if strings.EqualFold(format, "json") {
				data, _ := json.MarshalIndent(res, "", "  ")
				fmt.Fprintln(out, string(data))
				return nil
			}

			fmt.Fprintf(out, "Successfully updated constants for scenario %d (%d configured):\n\n", id, len(res))
			w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "NAME\tVALUE")
			fmt.Fprintln(w, "----\t-----")
			for _, item := range res {
				fmt.Fprintf(w, "%s\t%s\n", item.Name, item.Value)
			}
			return w.Flush()
		},
	}

	cmd.Flags().StringSliceVarP(&pairs, "constant", "c", nil, "Constant in name=value format (can be specified multiple times)")
	_ = cmd.MarkFlagRequired("constant")

	return cmd
}

func newListConstantDefinitionsCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "list-definitions",
		Aliases: []string{"definitions", "defaults"},
		Short:   "List all available system scenario constant definitions and defaults",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			defs, err := c.GetAvailableConstants(cmd.Context())
			if err != nil {
				return fmt.Errorf("failed to get constant definitions: %w", err)
			}

			out := cmd.OutOrStdout()
			if strings.EqualFold(format, "json") {
				data, _ := json.MarshalIndent(defs, "", "  ")
				fmt.Fprintln(out, string(data))
				return nil
			}

			w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "NAME\tDEFAULT VALUE\tDISPLAY NAME")
			fmt.Fprintln(w, "----\t-------------\t------------")
			for _, d := range defs {
				fmt.Fprintf(w, "%s\t%s\t%s\n", d.Name, d.DefaultValue, d.DisplayName)
			}
			return w.Flush()
		},
	}
}
