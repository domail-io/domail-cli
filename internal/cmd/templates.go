package cmd

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"mime"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/domail-io/domail-cli/internal/client"
	"github.com/spf13/cobra"
)

var placeholderRegex = regexp.MustCompile(`\$\{([a-zA-Z0-9_]+(?:\.[a-zA-Z0-9_]+)?)\}`)

func extractTemplatePlaceholders(texts ...string) []string {
	seen := make(map[string]bool)
	var result []string
	for _, text := range texts {
		matches := placeholderRegex.FindAllStringSubmatch(text, -1)
		for _, m := range matches {
			if len(m) > 1 {
				name := m[1]
				// FreeMarker expressions may have subfields like order.number; sanitize for column
				colName := strings.ReplaceAll(name, ".", "_")
				if !seen[colName] {
					seen[colName] = true
					result = append(result, colName)
				}
			}
		}
	}
	return result
}

func generateSampleDataFile(samplePath string, placeholders []string) error {
	if len(placeholders) == 0 {
		placeholders = []string{"recipient_email", "recipient_name"}
	}

	ext := strings.ToLower(filepath.Ext(samplePath))
	if ext == ".json" {
		item := make(map[string]interface{})
		for i, p := range placeholders {
			if strings.Contains(strings.ToLower(p), "email") {
				item[p] = "user@example.com"
			} else if strings.Contains(strings.ToLower(p), "name") {
				item[p] = "Sample User"
			} else if strings.Contains(strings.ToLower(p), "amount") || strings.Contains(strings.ToLower(p), "price") {
				item[p] = "99.00"
			} else {
				item[p] = fmt.Sprintf("sample_%s_%d", p, i+1)
			}
		}
		data, err := json.MarshalIndent([]interface{}{item}, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to format JSON sample: %w", err)
		}
		return os.WriteFile(samplePath, data, 0644)
	}

	// Default to RFC 4180 double-quoted CSV
	var quotedHeaders []string
	var quotedValues []string
	for i, p := range placeholders {
		quotedHeaders = append(quotedHeaders, fmt.Sprintf("%q", p))
		if strings.Contains(strings.ToLower(p), "email") {
			quotedValues = append(quotedValues, `"user@example.com"`)
		} else if strings.Contains(strings.ToLower(p), "name") {
			quotedValues = append(quotedValues, `"Sample User"`)
		} else if strings.Contains(strings.ToLower(p), "amount") || strings.Contains(strings.ToLower(p), "price") {
			quotedValues = append(quotedValues, `"99.00"`)
		} else {
			quotedValues = append(quotedValues, fmt.Sprintf("%q", fmt.Sprintf("sample_%s_%d", p, i+1)))
		}
	}

	csvContent := strings.Join(quotedHeaders, ",") + "\r\n" + strings.Join(quotedValues, ",") + "\r\n"
	return os.WriteFile(samplePath, []byte(csvContent), 0644)
}

func parseAdditionalTableSpec(spec string) (file string, primaryKey string, tableKey string, err error) {
	lastColon := strings.LastIndex(spec, ":")
	if lastColon == -1 {
		return "", "", "", fmt.Errorf("invalid format %q, expected <file:primaryKey:tableKey>", spec)
	}
	tableKey = strings.TrimSpace(spec[lastColon+1:])
	remaining := spec[:lastColon]
	secondLastColon := strings.LastIndex(remaining, ":")
	if secondLastColon == -1 {
		return "", "", "", fmt.Errorf("invalid format %q, expected <file:primaryKey:tableKey>", spec)
	}
	primaryKey = strings.TrimSpace(remaining[secondLastColon+1:])
	file = strings.TrimSpace(remaining[:secondLastColon])
	if file == "" || primaryKey == "" || tableKey == "" {
		return "", "", "", fmt.Errorf("invalid format %q, expected <file:primaryKey:tableKey>", spec)
	}
	return file, primaryKey, tableKey, nil
}

func uploadAndAnalyzeSampleFile(c *client.Client, ctx context.Context, tmplID int64, sampleFile string, primary bool) (string, []client.TemplateColumn, string, error) {
	data, err := os.ReadFile(sampleFile)
	if err != nil {
		return "", nil, "", fmt.Errorf("failed to read sample data file %q: %w", sampleFile, err)
	}

	detectedMime := mime.TypeByExtension(filepath.Ext(sampleFile))
	fileType := "CSV"
	if strings.EqualFold(filepath.Ext(sampleFile), ".json") {
		fileType = "JSON"
		if detectedMime == "" {
			detectedMime = "application/json"
		}
	} else {
		if detectedMime == "" {
			detectedMime = "text/csv"
		}
	}

	uploadReq := &client.TemplateFileRequest{
		Name:    filepath.Base(sampleFile),
		Primary: primary,
		File: client.ByteArrayResource{
			Data: base64.StdEncoding.EncodeToString(data),
			Mime: detectedMime,
		},
	}

	fileResp, err := c.UploadTemplateFile(ctx, tmplID, uploadReq)
	if err != nil {
		return "", nil, "", fmt.Errorf("failed to upload sample data file %q: %w", sampleFile, err)
	}

	analyzeReq := &client.TemplateFileAnalyzeRequest{
		Header:    true,
		Type:      fileType,
		Separator: "Comma",
		Delimiter: "DoubleQuote",
	}

	analyzeResp, err := c.AnalyzeTemplateFile(ctx, tmplID, fileResp.URI, analyzeReq)
	if err != nil {
		return "", nil, "", fmt.Errorf("failed to analyze sample data file %q: %w", sampleFile, err)
	}

	return fileResp.URI, analyzeResp.Columns, fileType, nil
}

func NewTemplateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "template",
		Aliases: []string{"templates"},
		Short:   "Manage, inspect, validate, and create Domail email templates",
	}

	cmd.AddCommand(newListTemplatesCmd())
	cmd.AddCommand(newGetTemplateCmd())
	cmd.AddCommand(newValidateTemplateCmd())
	cmd.AddCommand(newCreateTemplateCmd())
	cmd.AddCommand(newUpdateTemplateCmd())
	cmd.AddCommand(newDeleteTemplateCmd())

	return cmd
}

func newListTemplatesCmd() *cobra.Command {
	var limit int
	var start int
	var sortField string
	var order string
	var filterName string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List templates with filtering and pagination",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			req := &client.TemplateListRequest{
				Start: start,
				Limit: limit,
				Sort:  sortField,
				Order: order,
				Filter: &client.TemplateRequestFilter{
					Name: filterName,
				},
			}

			resp, err := c.ListTemplates(cmd.Context(), req)
			if err != nil {
				return fmt.Errorf("failed to list templates: %w", err)
			}

			out := cmd.OutOrStdout()
			if strings.EqualFold(format, "json") {
				data, _ := json.MarshalIndent(resp, "", "  ")
				fmt.Fprintln(out, string(data))
				return nil
			}

			fmt.Fprintf(out, "Total count: %d (showing %d)\n\n", resp.Count, len(resp.Data))

			w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "ID\tNAME\tDESCRIPTION\tCREATED\tCHANGED")
			fmt.Fprintln(w, "--\t----\t-----------\t-------\t-------")

			for _, entry := range resp.Data {
				fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\n",
					entry.ID,
					entry.Name,
					truncate(entry.Description, 35),
					entry.Created,
					entry.Changed,
				)
			}
			return w.Flush()
		},
	}

	cmd.Flags().IntVar(&limit, "limit", 50, "Maximum number of records to return")
	cmd.Flags().IntVar(&start, "start", 0, "Pagination start index")
	cmd.Flags().StringVar(&sortField, "sort", "name", "Sort field")
	cmd.Flags().StringVar(&order, "order", "ASC", "Sort order (ASC or DESC)")
	cmd.Flags().StringVar(&filterName, "name", "", "Filter by template name")

	return cmd
}

func newGetTemplateCmd() *cobra.Command {
	var outFile string

	cmd := &cobra.Command{
		Use:   "get <id>",
		Short: "Get template details and HTML markup by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid template ID: %s", args[0])
			}

			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			tmpl, err := c.GetTemplate(cmd.Context(), id)
			if err != nil {
				return fmt.Errorf("failed to get template %d: %w", id, err)
			}

			if outFile != "" {
				if err := os.WriteFile(outFile, []byte(tmpl.BodyHTML), 0644); err != nil {
					return fmt.Errorf("failed to write template body to %q: %w", outFile, err)
				}
				fmt.Fprintf(cmd.OutOrStdout(), "Template HTML successfully saved to %s\n", outFile)
				return nil
			}

			out := cmd.OutOrStdout()
			if strings.EqualFold(format, "json") {
				data, _ := json.MarshalIndent(tmpl, "", "  ")
				fmt.Fprintln(out, string(data))
				return nil
			}

			var tmplID int64
			if tmpl.ID != nil {
				tmplID = *tmpl.ID
			}
			var version int32
			if tmpl.Version != nil {
				version = *tmpl.Version
			}

			fmt.Fprintf(out, "ID:          %d\n", tmplID)
			fmt.Fprintf(out, "Version:     %d\n", version)
			fmt.Fprintf(out, "Name:        %s\n", tmpl.Name)
			fmt.Fprintf(out, "Description: %s\n", tmpl.Description)
			if tmpl.EmailParams != nil {
				if tmpl.EmailParams.Subject != "" {
					fmt.Fprintf(out, "Subject:     %s\n", tmpl.EmailParams.Subject)
				}
				if tmpl.EmailParams.AddressName != "" {
					fmt.Fprintf(out, "AddressName: %s\n", tmpl.EmailParams.AddressName)
				}
				if tmpl.EmailParams.SendTo != "" {
					fmt.Fprintf(out, "SendTo:      %s\n", tmpl.EmailParams.SendTo)
				}
			}
			if tmpl.Source != nil {
				fmt.Fprintf(out, "Source File: %s (Type: %s, Columns: %d)\n", tmpl.Source.FileName, tmpl.Source.Type, len(tmpl.Source.Columns))
			}
			if len(tmpl.AdditionalTables) > 0 {
				fmt.Fprintf(out, "Add. Tables: %d auxiliary table(s) connected\n", len(tmpl.AdditionalTables))
			}
			if tmpl.Created != "" {
				fmt.Fprintf(out, "Created:     %s by %s\n", tmpl.Created, tmpl.CreatedBy)
			}
			if tmpl.Changed != "" {
				fmt.Fprintf(out, "Changed:     %s by %s\n", tmpl.Changed, tmpl.ChangedBy)
			}
			fmt.Fprintln(out, "\n--- TEMPLATE BODY HTML ---")
			fmt.Fprintln(out, tmpl.BodyHTML)
			return nil
		},
	}

	cmd.Flags().StringVarP(&outFile, "out", "o", "", "Write template HTML markup to local file")
	return cmd
}

func newValidateTemplateCmd() *cobra.Command {
	var fileFlag string
	var htmlFileFlag string
	var inlineHTML string
	var subject string

	cmd := &cobra.Command{
		Use:   "validate <id>",
		Short: "Validate FreeMarker template syntax and bindings",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid template ID: %s", args[0])
			}

			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			targetFile := fileFlag
			if targetFile == "" && htmlFileFlag != "" {
				targetFile = htmlFileFlag
			}

			// Fetch existing template definition as baseline
			existing, err := c.GetTemplate(cmd.Context(), id)
			if err != nil {
				return fmt.Errorf("failed to fetch template %d for validation: %w", id, err)
			}

			updateReq := &client.TemplateDetailUpdate{
				Name:             existing.Name,
				Description:      existing.Description,
				BodyHTML:         existing.BodyHTML,
				EmailParams:      existing.EmailParams,
				Source:           existing.Source,
				AdditionalTables: existing.AdditionalTables,
				Attachments:      existing.Attachments,
			}

			if targetFile != "" {
				data, err := os.ReadFile(targetFile)
				if err != nil {
					return fmt.Errorf("failed to read HTML file %q: %w", targetFile, err)
				}
				updateReq.BodyHTML = string(data)
			} else if inlineHTML != "" {
				updateReq.BodyHTML = inlineHTML
			}

			if subject != "" {
				if updateReq.EmailParams == nil {
					updateReq.EmailParams = &client.EmailParams{}
				}
				updateReq.EmailParams.Subject = subject
			}

			res, err := c.ValidateTemplate(cmd.Context(), id, updateReq)
			if err != nil {
				return fmt.Errorf("template validation failed: %w", err)
			}

			out := cmd.OutOrStdout()
			if strings.EqualFold(format, "json") {
				data, _ := json.MarshalIndent(res, "", "  ")
				fmt.Fprintln(out, string(data))
				return nil
			}

			if res.Valid {
				fmt.Fprintf(out, "Template %d is valid.\n", id)
				return nil
			}

			fmt.Fprintf(out, "Template %d validation failed: %s\n", id, res.Message)
			return fmt.Errorf("template validation failed: %s", res.Message)
		},
	}

	cmd.Flags().StringVarP(&fileFlag, "file", "F", "", "Path to local HTML file to validate against template")
	cmd.Flags().StringVar(&htmlFileFlag, "html-file", "", "Alias for --file")
	cmd.Flags().StringVar(&inlineHTML, "html", "", "Inline HTML string to validate")
	cmd.Flags().StringVar(&subject, "subject", "", "Subject line to validate")

	return cmd
}

func newCreateTemplateCmd() *cobra.Command {
	var name string
	var description string
	var templateFlag string
	var fileFlag string
	var htmlFileFlag string
	var inlineHTML string
	var sampleFlag string
	var genSampleData bool
	var additionalSamples []string
	var subject string
	var addressName string
	var sendTo string

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new template with markup and sample source data",
		Long: `Creates a new versioned template in Domail.
Templates require both HTML markup (--template) and a sample data contract (--sample) to be executable.
Use --gen-sample-data to automatically inspect template placeholders and generate an RFC-4180 sample CSV or JSON file.
Use --additional-sample <file:primaryKey:tableKey> to bind auxiliary relational datasets (e.g. invoice items).`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if name == "" {
				return fmt.Errorf("template name (--name) is required")
			}

			// Resolve template markup file
			targetTemplate := templateFlag
			if targetTemplate == "" && fileFlag != "" {
				targetTemplate = fileFlag
			}
			if targetTemplate == "" && htmlFileFlag != "" {
				targetTemplate = htmlFileFlag
			}

			var bodyHTML string
			if targetTemplate != "" {
				data, err := os.ReadFile(targetTemplate)
				if err != nil {
					return fmt.Errorf("failed to read template file %q: %w", targetTemplate, err)
				}
				bodyHTML = string(data)
			} else if inlineHTML != "" {
				bodyHTML = inlineHTML
			} else {
				return fmt.Errorf("template markup is required via --template <file> or --html")
			}

			out := cmd.OutOrStdout()

			// Handle sample source data generation or reading
			targetSample := sampleFlag
			if genSampleData {
				if targetSample == "" {
					targetSample = fmt.Sprintf("./%s_sample.csv", name)
				}
				placeholders := extractTemplatePlaceholders(bodyHTML, subject, addressName, sendTo)
				if err := generateSampleDataFile(targetSample, placeholders); err != nil {
					return fmt.Errorf("failed to generate sample data file %q: %w", targetSample, err)
				}
				fmt.Fprintf(out, "Generated sample data file at %s (%d placeholder(s))\n", targetSample, len(placeholders))
			}

			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			// Step 1: Allocate template metadata
			newTmpl := &client.NewTemplateDetail{
				Name:        name,
				Description: description,
			}

			created, err := c.CreateTemplate(cmd.Context(), newTmpl)
			if err != nil {
				return fmt.Errorf("failed to allocate template: %w", err)
			}

			var tmplID int64
			if created.ID != nil {
				tmplID = *created.ID
			}

			// Step 2: Upload and analyze primary sample data if provided
			var primarySource *client.SourceFile
			if targetSample != "" {
				uri, columns, sType, err := uploadAndAnalyzeSampleFile(c, cmd.Context(), tmplID, targetSample, true)
				if err != nil {
					return fmt.Errorf("template allocated with ID %d, but failed to bind sample data: %w", tmplID, err)
				}
				primarySource = &client.SourceFile{
					URI:       uri,
					FileName:  filepath.Base(targetSample),
					Header:    true,
					Type:      sType,
					Separator: "Comma",
					Delimiter: "\"",
					Columns:   columns,
				}
			}

			// Step 3: Upload and analyze auxiliary additional tables
			var additionalTables []client.TemplateAdditionalTable
			for _, addSpec := range additionalSamples {
				addFile, joinPrimary, joinTable, err := parseAdditionalTableSpec(addSpec)
				if err != nil {
					return fmt.Errorf("invalid --additional-sample %w", err)
				}

				uri, columns, _, err := uploadAndAnalyzeSampleFile(c, cmd.Context(), tmplID, addFile, false)
				if err != nil {
					return fmt.Errorf("failed to bind additional sample table %q: %w", addFile, err)
				}
				additionalTables = append(additionalTables, client.TemplateAdditionalTable{
					URI:               uri,
					FileName:          filepath.Base(addFile),
					Header:            true,
					JoinColumnPrimary: joinPrimary,
					JoinColumnTable:   joinTable,
					Separator:         "Comma",
					Delimiter:         "\"",
					Columns:           columns,
				})
			}

			// Step 4: Update template with bodyHTML, email params, and data contracts
			updateReq := &client.TemplateDetailUpdate{
				Name:             name,
				Description:      description,
				BodyHTML:         bodyHTML,
				Source:           primarySource,
				AdditionalTables: additionalTables,
				Attachments:      []client.TemplateAttachment{},
			}

			if subject != "" || addressName != "" || sendTo != "" {
				updateReq.EmailParams = &client.EmailParams{
					Subject:     subject,
					AddressName: addressName,
					SendTo:      sendTo,
				}
			}

			updated, err := c.UpdateTemplate(cmd.Context(), tmplID, updateReq)
			if err != nil {
				return fmt.Errorf("template allocated with ID %d, but failed to finalize markup and source contract: %w", tmplID, err)
			}
			created = updated

			if strings.EqualFold(format, "json") {
				data, _ := json.MarshalIndent(created, "", "  ")
				fmt.Fprintln(out, string(data))
				return nil
			}

			fmt.Fprintf(out, "Template successfully created (ID: %d, Name: %s)\n", tmplID, created.Name)
			if primarySource != nil {
				fmt.Fprintf(out, "Bound primary sample data: %s (%d columns)\n", primarySource.FileName, len(primarySource.Columns))
			}
			if len(additionalTables) > 0 {
				fmt.Fprintf(out, "Bound %d auxiliary relational table(s)\n", len(additionalTables))
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "Template name (required)")
	cmd.Flags().StringVar(&description, "description", "", "Template description")
	cmd.Flags().StringVarP(&templateFlag, "template", "T", "", "Path to local HTML file containing template markup")
	cmd.Flags().StringVarP(&fileFlag, "file", "F", "", "Alias for --template (deprecated)")
	cmd.Flags().StringVar(&htmlFileFlag, "html-file", "", "Alias for --template (deprecated)")
	cmd.Flags().StringVar(&inlineHTML, "html", "", "Inline HTML template markup")
	cmd.Flags().StringVarP(&sampleFlag, "sample", "s", "", "Path to sample data CSV/JSON file to bind as data source")
	cmd.Flags().BoolVar(&genSampleData, "gen-sample-data", false, "Generate sample data file from template placeholders instead of reading it")
	cmd.Flags().StringSliceVar(&additionalSamples, "additional-sample", nil, "Auxiliary sample data table in format <file:primaryKey:tableKey> (repeatable)")
	cmd.Flags().StringVar(&subject, "subject", "", "Default subject line")
	cmd.Flags().StringVar(&addressName, "address-name", "", "Default sender display name")
	cmd.Flags().StringVar(&sendTo, "send-to", "", "Default recipient address")

	_ = cmd.MarkFlagRequired("name")

	return cmd
}

func newUpdateTemplateCmd() *cobra.Command {
	var name string
	var description string
	var templateFlag string
	var fileFlag string
	var htmlFileFlag string
	var inlineHTML string
	var sampleFlag string
	var additionalSamples []string
	var subject string
	var addressName string
	var sendTo string

	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update an existing template's markup, subject, or data contracts",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid template ID: %s", args[0])
			}

			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			// Fetch existing template as baseline
			existing, err := c.GetTemplate(cmd.Context(), id)
			if err != nil {
				return fmt.Errorf("failed to fetch template %d for update: %w", id, err)
			}

			updateReq := &client.TemplateDetailUpdate{
				Name:             existing.Name,
				Description:      existing.Description,
				BodyHTML:         existing.BodyHTML,
				EmailParams:      existing.EmailParams,
				Source:           existing.Source,
				AdditionalTables: existing.AdditionalTables,
				Attachments:      existing.Attachments,
			}

			if cmd.Flags().Changed("name") {
				updateReq.Name = name
			}
			if cmd.Flags().Changed("description") {
				updateReq.Description = description
			}

			targetTemplate := templateFlag
			if targetTemplate == "" && fileFlag != "" {
				targetTemplate = fileFlag
			}
			if targetTemplate == "" && htmlFileFlag != "" {
				targetTemplate = htmlFileFlag
			}

			if targetTemplate != "" {
				data, err := os.ReadFile(targetTemplate)
				if err != nil {
					return fmt.Errorf("failed to read HTML file %q: %w", targetTemplate, err)
				}
				updateReq.BodyHTML = string(data)
			} else if cmd.Flags().Changed("html") {
				updateReq.BodyHTML = inlineHTML
			}

			if sampleFlag != "" {
				uri, columns, sType, err := uploadAndAnalyzeSampleFile(c, cmd.Context(), id, sampleFlag, true)
				if err != nil {
					return fmt.Errorf("failed to update primary sample data: %w", err)
				}
				updateReq.Source = &client.SourceFile{
					URI:       uri,
					FileName:  filepath.Base(sampleFlag),
					Header:    true,
					Type:      sType,
					Separator: "Comma",
					Delimiter: "\"",
					Columns:   columns,
				}
			}

			if len(additionalSamples) > 0 {
				var additionalTables []client.TemplateAdditionalTable
				for _, addSpec := range additionalSamples {
					addFile, joinPrimary, joinTable, err := parseAdditionalTableSpec(addSpec)
					if err != nil {
						return fmt.Errorf("invalid --additional-sample %w", err)
					}

					uri, columns, _, err := uploadAndAnalyzeSampleFile(c, cmd.Context(), id, addFile, false)
					if err != nil {
						return fmt.Errorf("failed to bind additional sample table %q: %w", addFile, err)
					}
					additionalTables = append(additionalTables, client.TemplateAdditionalTable{
						URI:               uri,
						FileName:          filepath.Base(addFile),
						Header:            true,
						JoinColumnPrimary: joinPrimary,
						JoinColumnTable:   joinTable,
						Separator:         "Comma",
						Delimiter:         "\"",
						Columns:           columns,
					})
				}
				updateReq.AdditionalTables = additionalTables
			}

			if cmd.Flags().Changed("subject") || cmd.Flags().Changed("address-name") || cmd.Flags().Changed("send-to") {
				if updateReq.EmailParams == nil {
					updateReq.EmailParams = &client.EmailParams{}
				}
				if cmd.Flags().Changed("subject") {
					updateReq.EmailParams.Subject = subject
				}
				if cmd.Flags().Changed("address-name") {
					updateReq.EmailParams.AddressName = addressName
				}
				if cmd.Flags().Changed("send-to") {
					updateReq.EmailParams.SendTo = sendTo
				}
			}

			updated, err := c.UpdateTemplate(cmd.Context(), id, updateReq)
			if err != nil {
				return fmt.Errorf("failed to update template %d: %w", id, err)
			}

			out := cmd.OutOrStdout()
			if strings.EqualFold(format, "json") {
				data, _ := json.MarshalIndent(updated, "", "  ")
				fmt.Fprintln(out, string(data))
				return nil
			}

			fmt.Fprintf(out, "Template %d successfully updated (Name: %s)\n", id, updated.Name)
			return nil
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "Template name")
	cmd.Flags().StringVar(&description, "description", "", "Template description")
	cmd.Flags().StringVarP(&templateFlag, "template", "T", "", "Path to local HTML file containing template markup")
	cmd.Flags().StringVarP(&fileFlag, "file", "F", "", "Alias for --template (deprecated)")
	cmd.Flags().StringVar(&htmlFileFlag, "html-file", "", "Alias for --template (deprecated)")
	cmd.Flags().StringVar(&inlineHTML, "html", "", "Inline HTML template markup")
	cmd.Flags().StringVarP(&sampleFlag, "sample", "s", "", "Path to sample data CSV/JSON file to bind as data source")
	cmd.Flags().StringSliceVar(&additionalSamples, "additional-sample", nil, "Auxiliary sample data table in format <file:primaryKey:tableKey> (repeatable)")
	cmd.Flags().StringVar(&subject, "subject", "", "Default subject line")
	cmd.Flags().StringVar(&addressName, "address-name", "", "Default sender display name")
	cmd.Flags().StringVar(&sendTo, "send-to", "", "Default recipient address")

	return cmd
}

func newDeleteTemplateCmd() *cobra.Command {
	var autoConfirm bool

	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a template by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid template ID: %s", args[0])
			}

			if !autoConfirm {
				fmt.Printf("Are you sure you want to delete template ID %d? [y/N]: ", id)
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

			if err := c.DeleteTemplate(cmd.Context(), id); err != nil {
				return fmt.Errorf("failed to delete template %d: %w", id, err)
			}

			fmt.Printf("Template %d successfully deleted.\n", id)
			return nil
		},
	}

	cmd.Flags().BoolVarP(&autoConfirm, "yes", "y", false, "Automatically confirm deletion")
	return cmd
}
