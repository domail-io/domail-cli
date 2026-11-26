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

func NewScriptCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "script",
		Aliases: []string{"scripts"},
		Short:   "Manage and configure Domail processing scripts",
	}

	cmd.AddCommand(newListScriptsCmd())
	cmd.AddCommand(newGetScriptCmd())
	cmd.AddCommand(newCreateScriptCmd())
	cmd.AddCommand(newUpdateScriptCmd())
	cmd.AddCommand(newDeleteScriptCmd())

	return cmd
}

func newListScriptsCmd() *cobra.Command {
	var limit int
	var start int
	var sortField string
	var order string
	var filterName string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List scripts",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			req := &client.ScriptListRequest{
				Start: start,
				Limit: limit,
				Sort:  sortField,
				Order: order,
				Filter: client.ScriptRequestFilter{
					Name: filterName,
				},
			}

			resp, err := c.ListScripts(cmd.Context(), req)
			if err != nil {
				return fmt.Errorf("failed to list scripts: %w", err)
			}

			out := cmd.OutOrStdout()
			if strings.EqualFold(format, "json") {
				data, _ := json.MarshalIndent(resp, "", "  ")
				fmt.Fprintln(out, string(data))
				return nil
			}

			fmt.Fprintf(out, "Total count: %d (showing %d)\n\n", resp.Count, len(resp.Data))

			w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "ID\tNAME\tDESCRIPTION\tCOAR\tSEND EMAIL\tSEND SMS")
			fmt.Fprintln(w, "--\t----\t-----------\t----\t----------\t--------")

			for _, entry := range resp.Data {
				coarStr := "false"
				if entry.SaveToCoar {
					coarStr = "true"
				}
				sendEmailStr := "false"
				if entry.SendEmail {
					sendEmailStr = "true"
				}
				sendSmsStr := "false"
				if entry.SendSMS {
					sendSmsStr = "true"
				}
				fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%s\n",
					entry.ID,
					entry.Name,
					truncate(entry.Description, 35),
					coarStr,
					sendEmailStr,
					sendSmsStr,
				)
			}
			return w.Flush()
		},
	}

	cmd.Flags().IntVar(&limit, "limit", 50, "Maximum number of records to return")
	cmd.Flags().IntVar(&start, "start", 0, "Pagination start index")
	cmd.Flags().StringVar(&sortField, "sort", "name", "Sort field")
	cmd.Flags().StringVar(&order, "order", "ASC", "Sort order (ASC or DESC)")
	cmd.Flags().StringVar(&filterName, "name", "", "Filter by script name")

	return cmd
}

func newGetScriptCmd() *cobra.Command {
	var outFile string

	cmd := &cobra.Command{
		Use:   "get <id>",
		Short: "Get script details and source code by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid script ID: %s", args[0])
			}

			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			sc, err := c.GetScript(cmd.Context(), id)
			if err != nil {
				return fmt.Errorf("failed to get script: %w", err)
			}

			if outFile != "" {
				if err := os.WriteFile(outFile, []byte(sc.Script), 0644); err != nil {
					return fmt.Errorf("failed to write script code to %q: %w", outFile, err)
				}
				fmt.Fprintf(cmd.OutOrStdout(), "Script code successfully saved to %s\n", outFile)
				return nil
			}

			out := cmd.OutOrStdout()
			if strings.EqualFold(format, "json") {
				data, _ := json.MarshalIndent(sc, "", "  ")
				fmt.Fprintln(out, string(data))
				return nil
			}

			fmt.Fprintf(out, "ID:          %d\n", sc.ID)
			fmt.Fprintf(out, "Name:        %s\n", sc.Name)
			fmt.Fprintf(out, "Description: %s\n", sc.Description)
			fmt.Fprintf(out, "SaveToCoar:  %t\n", sc.SaveToCoar)
			fmt.Fprintf(out, "SendEmail:   %t\n", sc.SendEmail)
			fmt.Fprintf(out, "SendSms:     %t\n", sc.SendSMS)
			if sc.Created != "" {
				fmt.Fprintf(out, "Created:     %s by %s\n", sc.Created, sc.CreatedBy)
			}
			if sc.Changed != "" {
				fmt.Fprintf(out, "Changed:     %s by %s\n", sc.Changed, sc.ChangedBy)
			}
			fmt.Fprintln(out, "\n--- SCRIPT SOURCE ---")
			fmt.Fprintln(out, sc.Script)
			return nil
		},
	}

	cmd.Flags().StringVarP(&outFile, "out", "o", "", "Write script source code to local file")
	return cmd
}

func newCreateScriptCmd() *cobra.Command {
	var name string
	var description string
	var fileFlag string
	var scriptFileFlag string
	var inlineScript string
	var saveToCoar bool
	var sendEmail bool
	var sendSms bool

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new script",
		Long: `Creates a script configuration in Domail.
Script content can be loaded from a local file via --file / --script-file, or provided inline with --script.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if name == "" {
				return fmt.Errorf("script name (--name) is required")
			}

			targetFile := fileFlag
			if targetFile == "" && scriptFileFlag != "" {
				targetFile = scriptFileFlag
			}

			var scriptContent string
			if targetFile != "" {
				data, err := os.ReadFile(targetFile)
				if err != nil {
					return fmt.Errorf("failed to read script file %q: %w", targetFile, err)
				}
				scriptContent = string(data)
			} else if inlineScript != "" {
				scriptContent = inlineScript
			}

			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			newSc := &client.NewScript{
				Name:        name,
				Description: description,
				Script:      scriptContent,
				SaveToCoar:  saveToCoar,
				SendEmail:   sendEmail,
				SendSMS:     sendSms,
			}

			res, err := c.CreateScript(cmd.Context(), newSc)
			if err != nil {
				return fmt.Errorf("failed to create script: %w", err)
			}

			out := cmd.OutOrStdout()
			if strings.EqualFold(format, "json") {
				data, _ := json.MarshalIndent(res, "", "  ")
				fmt.Fprintln(out, string(data))
				return nil
			}

			fmt.Fprintf(out, "Script successfully created (ID: %d, Name: %s)\n", res.ID, res.Name)
			return nil
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "Script name (required)")
	cmd.Flags().StringVar(&description, "description", "", "Script description")
	cmd.Flags().StringVarP(&fileFlag, "file", "F", "", "Path to local file containing script code")
	cmd.Flags().StringVar(&scriptFileFlag, "script-file", "", "Alias for --file")
	cmd.Flags().StringVar(&inlineScript, "script", "", "Inline script content string")
	cmd.Flags().BoolVar(&saveToCoar, "save-to-coar", false, "Save result to COAR")
	cmd.Flags().BoolVar(&sendEmail, "send-email", false, "Send email flag")
	cmd.Flags().BoolVar(&sendSms, "send-sms", false, "Send SMS flag")

	return cmd
}

func newUpdateScriptCmd() *cobra.Command {
	var name string
	var description string
	var fileFlag string
	var scriptFileFlag string
	var inlineScript string
	var saveToCoar bool
	var sendEmail bool
	var sendSms bool

	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update an existing script",
		Long: `Updates an existing script configuration in Domail.
Script content can be updated from a local file via --file / --script-file, or inline via --script.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid script ID: %s", args[0])
			}

			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			existing, err := c.GetScript(cmd.Context(), id)
			if err != nil {
				return fmt.Errorf("failed to fetch script %d: %w", id, err)
			}

			targetName := existing.Name
			if cmd.Flags().Changed("name") && name != "" {
				targetName = name
			}

			targetDesc := existing.Description
			if cmd.Flags().Changed("description") {
				targetDesc = description
			}

			targetCode := existing.Script
			targetFile := fileFlag
			if targetFile == "" && scriptFileFlag != "" {
				targetFile = scriptFileFlag
			}
			if targetFile != "" {
				data, err := os.ReadFile(targetFile)
				if err != nil {
					return fmt.Errorf("failed to read script file %q: %w", targetFile, err)
				}
				targetCode = string(data)
			} else if cmd.Flags().Changed("script") {
				targetCode = inlineScript
			}

			targetCoar := existing.SaveToCoar
			if cmd.Flags().Changed("save-to-coar") {
				targetCoar = saveToCoar
			}

			targetSendEmail := existing.SendEmail
			if cmd.Flags().Changed("send-email") {
				targetSendEmail = sendEmail
			}

			targetSendSms := existing.SendSMS
			if cmd.Flags().Changed("send-sms") {
				targetSendSms = sendSms
			}

			newSc := &client.NewScript{
				Name:        targetName,
				Description: targetDesc,
				Script:      targetCode,
				SaveToCoar:  targetCoar,
				SendEmail:   targetSendEmail,
				SendSMS:     targetSendSms,
			}

			res, err := c.UpdateScript(cmd.Context(), id, newSc)
			if err != nil {
				return fmt.Errorf("failed to update script: %w", err)
			}

			out := cmd.OutOrStdout()
			if strings.EqualFold(format, "json") {
				data, _ := json.MarshalIndent(res, "", "  ")
				fmt.Fprintln(out, string(data))
				return nil
			}

			fmt.Fprintf(out, "Script successfully updated (ID: %d, Name: %s)\n", res.ID, res.Name)
			return nil
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "Script name")
	cmd.Flags().StringVar(&description, "description", "", "Script description")
	cmd.Flags().StringVarP(&fileFlag, "file", "F", "", "Path to local file containing script code")
	cmd.Flags().StringVar(&scriptFileFlag, "script-file", "", "Alias for --file")
	cmd.Flags().StringVar(&inlineScript, "script", "", "Inline script content string")
	cmd.Flags().BoolVar(&saveToCoar, "save-to-coar", false, "Save result to COAR")
	cmd.Flags().BoolVar(&sendEmail, "send-email", false, "Send email flag")
	cmd.Flags().BoolVar(&sendSms, "send-sms", false, "Send SMS flag")

	return cmd
}

func newDeleteScriptCmd() *cobra.Command {
	var autoConfirm bool

	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a script by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid script ID: %s", args[0])
			}

			if !autoConfirm {
				fmt.Printf("Are you sure you want to delete script ID %d? [y/N]: ", id)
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

			if err := c.DeleteScript(cmd.Context(), id); err != nil {
				return fmt.Errorf("failed to delete script: %w", err)
			}

			fmt.Printf("Script %d successfully deleted.\n", id)
			return nil
		},
	}

	cmd.Flags().BoolVarP(&autoConfirm, "yes", "y", false, "Automatically confirm deletion")
	return cmd
}
