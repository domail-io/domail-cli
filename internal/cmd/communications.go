package cmd

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"net/mail"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/domail-io/domail-cli/internal/client"
	"github.com/spf13/cobra"
)

func NewCommunicationsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "comm",
		Aliases: []string{"communications", "email"},
		Short:   "Manage, query, and send email communications",
	}

	cmd.AddCommand(newListCommunicationsCmd())
	cmd.AddCommand(newGetCommunicationCmd())
	cmd.AddCommand(newTrackLinksCmd())
	cmd.AddCommand(newSendEmailCmd())
	cmd.AddCommand(newSendEmailTemplateCmd())
	cmd.AddCommand(newSendEmailTemplateAdvancedCmd())
	cmd.AddCommand(newGetCommunicationStateCmd())
	cmd.AddCommand(newGetInputCommunicationDetailCmd())
	cmd.AddCommand(newCommunicationLogsCmd())
	cmd.AddCommand(newCommunicationOriginalCmd())
	cmd.AddCommand(newCommunicationPreviewCmd())

	return cmd
}

func newListCommunicationsCmd() *cobra.Command {
	var fromStr string
	var toStr string
	var scenario string
	var address string
	var limit int
	var start int
	var deliveryStateStr string
	var tags string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List and filter email communications",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			req := &client.EmailListRequest{
				Limit: limit,
				Start: start,
				Order: "DESC",
				Sort:  "sendTime",
			}

			if scenario != "" {
				req.Filter.Scenario = scenario
			}
			if address != "" {
				req.Filter.Address = address
			}
			if tags != "" {
				req.Filter.Tags = tags
			}

			if deliveryStateStr != "" {
				code, err := parseDeliveryState(deliveryStateStr)
				if err != nil {
					return err
				}
				req.Filter.DeliveryState = &code
			}

			if fromStr != "" {
				t, err := parseDate(fromStr, false)
				if err != nil {
					return fmt.Errorf("invalid --from date: %w", err)
				}
				s := t.Format("2006-01-02T15:04:05")
				req.Filter.SendTimeFrom = &s
			}
			if toStr != "" {
				t, err := parseDate(toStr, true)
				if err != nil {
					return fmt.Errorf("invalid --to date: %w", err)
				}
				s := t.Format("2006-01-02T15:04:05")
				req.Filter.SendTimeTo = &s
			}

			resp, err := c.ListCommunications(cmd.Context(), req)
			if err != nil {
				return fmt.Errorf("failed to list communications: %w", err)
			}

			if format == "json" {
				data, _ := json.MarshalIndent(resp, "", "  ")
				fmt.Println(string(data))
				return nil
			}

			fmt.Printf("Total count: %d (showing %d)\n\n", resp.Count, len(resp.Data))

			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "ID\tSCENARIO\tRECIPIENT\tSEND TIME\tSTATE\tDELIVERY")
			fmt.Fprintln(w, "--\t--------\t---------\t---------\t-----\t--------")

			for _, entry := range resp.Data {
				fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%s\n",
					entry.ID,
					entry.Scenario,
					truncate(entry.Address, 35),
					formatTime(entry.SendTime),
					entry.State,
					entry.DeliveryState,
				)
			}
			return w.Flush()
		},
	}

	cmd.Flags().StringVar(&fromStr, "from", "", "Filter from date (YYYY-MM-DD or RFC3339)")
	cmd.Flags().StringVar(&toStr, "to", "", "Filter to date (YYYY-MM-DD or RFC3339)")
	cmd.Flags().StringVar(&scenario, "scenario", "", "Filter by scenario name")
	cmd.Flags().StringVar(&address, "address", "", "Filter by recipient address")
	cmd.Flags().StringVar(&deliveryStateStr, "delivery-state", "", "Filter by delivery state (e.g. 19, SEEN, CONFIRMED, FAILED)")
	cmd.Flags().StringVar(&tags, "tags", "", "Filter by tags")
	cmd.Flags().IntVar(&limit, "limit", 50, "Maximum number of records to return")
	cmd.Flags().IntVar(&start, "start", 0, "Pagination start index")

	return cmd
}

func newGetCommunicationCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Get details for an email communication by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid communication ID: %s", args[0])
			}

			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			detail, err := c.GetCommunicationDetail(cmd.Context(), id)
			if err != nil {
				return fmt.Errorf("failed to get communication detail: %w", err)
			}

			if format == "json" {
				data, _ := json.MarshalIndent(detail, "", "  ")
				fmt.Println(string(data))
				return nil
			}

			fmt.Printf("ID:             %d\n", detail.ID)
			fmt.Printf("Scenario:       %s\n", detail.Scenario)
			fmt.Printf("State:          %s\n", detail.State)
			fmt.Printf("Delivery State: %s\n", detail.DeliveryState)
			fmt.Printf("Send Time:      %s\n", detail.SendTime)
			fmt.Printf("Receive Time:   %s\n", detail.RcvTime)
			fmt.Printf("From:           %s\n", detail.From)
			fmt.Printf("Subject:        %s\n", detail.Subject)
			return nil
		},
	}
}

func newTrackLinksCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "tracklinks <id>",
		Short: "List tracked links for an email communication by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid communication ID: %s", args[0])
			}

			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			links, err := c.GetCommunicationTrackLinks(cmd.Context(), id)
			if err != nil {
				return fmt.Errorf("failed to get track links: %w", err)
			}

			if format == "json" {
				data, _ := json.MarshalIndent(links, "", "  ")
				fmt.Println(string(data))
				return nil
			}

			fmt.Printf("Track links for communication %d (count: %d):\n\n", id, len(links))

			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "ENTRY_ID\tTL_NUM\tNAME\tUSER_OPEN\tOPEN_TIMESTAMP\tCLICKS\tTARGET_URL")
			fmt.Fprintln(w, "--------\t------\t----\t---------\t--------------\t------\t----------")

			for _, l := range links {
				userClicks := 0
				if l.UserSummary != nil {
					userClicks = l.UserSummary.CallCount
				}
				openStr := "false"
				if l.OpenedByUser {
					openStr = "TRUE"
				}
				fmt.Fprintf(w, "%d\t%d\t%s\t%s\t%s\t%d\t%s\n",
					l.EntryID,
					l.TrackLinkNumber,
					l.TrackLinkName,
					openStr,
					l.OpenedByUserTimestamp,
					userClicks,
					truncate(l.TrackLinkURL, 45),
				)
			}
			return w.Flush()
		},
	}
}

func parseDate(val string, endOfDay bool) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, val); err == nil {
		return t, nil
	}
	if t, err := time.Parse("2006-01-02", val); err == nil {
		if endOfDay {
			return time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 999999999, time.Local), nil
		}
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local), nil
	}
	return time.Time{}, fmt.Errorf("unsupported date format: %s", val)
}

func parseDeliveryState(s string) (int, error) {
	return client.ParseDeliveryState(s)
}

func formatTime(s string) string {
	if len(s) > 19 {
		return s[:19]
	}
	return s
}

func truncate(s string, maxLen int) string {
	if len(s) > maxLen {
		return s[:maxLen-3] + "..."
	}
	return s
}

func newSendEmailCmd() *cobra.Command {
	var toFlag string
	var subject string
	var scenario string
	var htmlFile string
	var altFile string
	var inlineHTML string
	var inlineText string
	var tagsFlag string
	var sysID string
	var altSysID string
	var extID string
	var altExtID string
	var attachmentPaths []string
	var altAttachmentPaths []string
	var testmode bool
	var priority bool
	var duplicity bool

	cmd := &cobra.Command{
		Use:   "send",
		Short: "Send an email via the Domail input REST ingestion service",
		Long: `Sends an email request using Domail's /ws/domail-input-rest/ API.
Supports loading HTML message body dynamically from a local file, or inline content.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := GetInputClient(cmd.Context())
			if err != nil {
				return err
			}

			// 1. Resolve HTML file or inline content
			var htmlBody *string
			targetFile := htmlFile
			if targetFile == "" && altFile != "" {
				targetFile = altFile
			}

			if targetFile != "" {
				data, err := os.ReadFile(targetFile)
				if err != nil {
					return fmt.Errorf("failed to read HTML file %q: %w", targetFile, err)
				}
				s := string(data)
				htmlBody = &s
			} else if inlineHTML != "" {
				htmlBody = &inlineHTML
			}

			// 2. Resolve plain text body
			var plainText *string
			if inlineText != "" {
				plainText = &inlineText
			}

			// 3. Resolve recipients
			var recipients []client.EmailAddressType
			parsedAddrs, parseErr := mail.ParseAddressList(toFlag)
			if parseErr == nil && len(parsedAddrs) > 0 {
				for _, addr := range parsedAddrs {
					var addrName *string
					if addr.Name != "" {
						name := addr.Name
						addrName = &name
					}
					recipients = append(recipients, client.EmailAddressType{
						EmailAddress: addr.Address,
						AddressName:  addrName,
					})
				}
			} else {
				for _, addr := range strings.Split(toFlag, ",") {
					trimmed := strings.TrimSpace(addr)
					if trimmed != "" {
						recipients = append(recipients, client.EmailAddressType{
							EmailAddress: trimmed,
						})
					}
				}
			}
			if len(recipients) == 0 {
				return fmt.Errorf("recipient email address (--to) is required")
			}

			// 4. Resolve attachments
			var rawAttachmentPaths []string
			rawAttachmentPaths = append(rawAttachmentPaths, attachmentPaths...)
			rawAttachmentPaths = append(rawAttachmentPaths, altAttachmentPaths...)

			var attachments []client.FileHandlerType
			for _, attPath := range rawAttachmentPaths {
				attPath = strings.TrimSpace(attPath)
				if attPath == "" {
					continue
				}
				data, err := os.ReadFile(attPath)
				if err != nil {
					return fmt.Errorf("failed to read attachment file %q: %w", attPath, err)
				}
				detectedMime := mime.TypeByExtension(filepath.Ext(attPath))
				if detectedMime == "" {
					detectedMime = http.DetectContentType(data)
				}
				encoded := base64.StdEncoding.EncodeToString(data)
				if len(encoded) > 30720000 {
					return fmt.Errorf("attachment file %q exceeds maximum allowed payload size of 30MB base64", attPath)
				}
				filename := filepath.Base(attPath)
				attachments = append(attachments, client.FileHandlerType{
					Filename:    filename,
					DataHandler: encoded,
					MimeType:    &detectedMime,
				})
			}

			// 5. Resolve tags / statistics
			var stats *client.StatisticsType
			if tagsFlag != "" {
				var tags []string
				for _, t := range strings.Split(tagsFlag, ",") {
					if trimmed := strings.TrimSpace(t); trimmed != "" {
						tags = append(tags, trimmed)
					}
				}
				if len(tags) > 5 {
					return fmt.Errorf("maximum of 5 tags allowed (received %d)", len(tags))
				}
				if len(tags) > 0 {
					stats = &client.StatisticsType{
						Tags: tags,
					}
				}
			}

			// 6. Execute send: advanced if sysId/extId/priority/duplicity present, else simple
			targetSysID := sysID
			if targetSysID == "" && altSysID != "" {
				targetSysID = altSysID
			}
			targetExtID := extID
			if targetExtID == "" && altExtID != "" {
				targetExtID = altExtID
			}

			isAdvanced := targetSysID != "" || targetExtID != "" || priority || duplicity
			if isAdvanced && (targetSysID == "" || targetExtID == "") {
				return fmt.Errorf("both --sys-id and --ext-id are required when using advanced options (--sys-id, --ext-id, --priority, --duplicity)")
			}

			var res *client.CommunicationID
			if isAdvanced {
				advReq := &client.EmailSendAdvancedRequest{
					EmailSendRequest: client.EmailSendRequest{
						To:            recipients,
						Subject:       &subject,
						HTMLBody:      htmlBody,
						PlainTextBody: plainText,
						Scenario:      scenario,
						Testmode:      testmode,
						Attachments:   attachments,
						Statistics:    stats,
					},
					SysID: targetSysID,
					ExtID: targetExtID,
				}
				if priority || duplicity {
					advReq.AdvancedRequestData = &client.AdvancedRequestType{
						Priority:  &priority,
						Duplicity: &duplicity,
					}
				}
				res, err = c.SendEmailAdvanced(cmd.Context(), advReq)
			} else {
				sendReq := &client.EmailSendRequest{
					To:            recipients,
					Subject:       &subject,
					HTMLBody:      htmlBody,
					PlainTextBody: plainText,
					Scenario:      scenario,
					Testmode:      testmode,
					Attachments:   attachments,
					Statistics:    stats,
				}
				res, err = c.SendEmailSimple(cmd.Context(), sendReq)
			}

			if err != nil {
				return fmt.Errorf("failed to send email: %w", err)
			}

			// 7. Output result in JSON or human-readable table
			out := cmd.OutOrStdout()
			if strings.EqualFold(format, "json") {
				data, err := json.MarshalIndent(res, "", "  ")
				if err != nil {
					return fmt.Errorf("failed to marshal JSON output: %w", err)
				}
				fmt.Fprintln(out, string(data))
				return nil
			}

			w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "ID\tSCENARIO\tRECIPIENT\tSUBJECT")
			fmt.Fprintln(w, "--\t--------\t---------\t-------")
			fmt.Fprintf(w, "%d\t%s\t%s\t%s\n",
				res.ID,
				scenario,
				truncate(toFlag, 35),
				truncate(subject, 40),
			)
			return w.Flush()
		},
	}

	cmd.Flags().StringVar(&toFlag, "to", "", "Recipient email address (required)")
	cmd.Flags().StringVar(&subject, "subject", "", "Message subject (required)")
	cmd.Flags().StringVar(&scenario, "scenario", "", "Scenario name (required, e.g. Default_REST)")
	cmd.Flags().StringVar(&htmlFile, "html-file", "", "Path to local HTML file for message body")
	cmd.Flags().StringVar(&altFile, "file", "", "Alias for --html-file")
	cmd.Flags().StringVar(&inlineHTML, "html", "", "Inline HTML message body")
	cmd.Flags().StringVar(&inlineText, "text", "", "Inline plain text message body")
	cmd.Flags().StringVar(&tagsFlag, "tags", "", "Comma-separated tags")
	cmd.Flags().StringVar(&sysID, "sys-id", "", "System ID (advanced request)")
	cmd.Flags().StringVar(&altSysID, "sysId", "", "Alias for --sys-id")
	cmd.Flags().StringVar(&extID, "ext-id", "", "External ID (advanced request)")
	cmd.Flags().StringVar(&altExtID, "extId", "", "Alias for --ext-id")
	cmd.Flags().StringSliceVar(&attachmentPaths, "attachment", nil, "Path to attachment file (can be repeated)")
	cmd.Flags().StringSliceVar(&altAttachmentPaths, "attachments", nil, "Alias for --attachment")
	cmd.Flags().BoolVar(&testmode, "testmode", false, "Enable test mode")
	cmd.Flags().BoolVar(&priority, "priority", false, "High priority send")
	cmd.Flags().BoolVar(&duplicity, "duplicity", false, "Allow duplicate message processing")

	_ = cmd.MarkFlagRequired("to")
	_ = cmd.MarkFlagRequired("subject")
	_ = cmd.MarkFlagRequired("scenario")

	return cmd
}

func newSendEmailTemplateCmd() *cobra.Command {
	var scenario string
	var paramsFlag []string
	var paramFlag []string
	var tagsFlag string
	var attachmentPaths []string
	var altAttachmentPaths []string
	var testmode bool
	var dataFile string
	var sysID string
	var altSysID string
	var extID string
	var altExtID string
	var priority bool
	var duplicity bool

	cmd := &cobra.Command{
		Use:   "send-template",
		Short: "Send an email using a versioned FreeMarker template via the ingestion service",
		Long: `Sends a template-based email request using Domail's /ws/domail-input-rest/ API.
The scenario specifies which template binding to execute, and parameters are passed to the FreeMarker context.
If --data-file is specified (JSON or CSV), batch dataset execution is dispatched.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := GetInputClient(cmd.Context())
			if err != nil {
				return err
			}

			// 1. Resolve template parameters
			var rawParams []string
			rawParams = append(rawParams, paramsFlag...)
			rawParams = append(rawParams, paramFlag...)

			var params []client.ParametersTemplate
			for _, item := range rawParams {
				parts := strings.Split(item, ",")
				for _, part := range parts {
					part = strings.TrimSpace(part)
					if part == "" {
						continue
					}
					kv := strings.SplitN(part, "=", 2)
					if len(kv) != 2 {
						return fmt.Errorf("invalid parameter format %q, expected key=value", part)
					}
					params = append(params, client.ParametersTemplate{
						Key:   strings.TrimSpace(kv[0]),
						Value: strings.TrimSpace(kv[1]),
					})
				}
			}

			// 2. Resolve attachments
			var rawAttachmentPaths []string
			rawAttachmentPaths = append(rawAttachmentPaths, attachmentPaths...)
			rawAttachmentPaths = append(rawAttachmentPaths, altAttachmentPaths...)

			var attachments []client.FileHandlerType
			for _, attPath := range rawAttachmentPaths {
				attPath = strings.TrimSpace(attPath)
				if attPath == "" {
					continue
				}
				data, err := os.ReadFile(attPath)
				if err != nil {
					return fmt.Errorf("failed to read attachment file %q: %w", attPath, err)
				}
				filename := filepath.Base(attPath)
				detectedMime := mime.TypeByExtension(filepath.Ext(attPath))
				if detectedMime == "" {
					detectedMime = "application/octet-stream"
				}
				encoded := base64.StdEncoding.EncodeToString(data)
				attachments = append(attachments, client.FileHandlerType{
					Filename:    filename,
					DataHandler: encoded,
					MimeType:    &detectedMime,
				})
			}

			// 3. Resolve tags / statistics
			var stats *client.StatisticsType
			if tagsFlag != "" {
				var tags []string
				for _, t := range strings.Split(tagsFlag, ",") {
					if trimmed := strings.TrimSpace(t); trimmed != "" {
						tags = append(tags, trimmed)
					}
				}
				if len(tags) > 5 {
					return fmt.Errorf("maximum of 5 tags allowed (received %d)", len(tags))
				}
				if len(tags) > 0 {
					stats = &client.StatisticsType{
						Tags: tags,
					}
				}
			}

			var res *client.CommunicationTemplateID
			if dataFile != "" {
				targetSysID := sysID
				if targetSysID == "" && altSysID != "" {
					targetSysID = altSysID
				}
				targetExtID := extID
				if targetExtID == "" && altExtID != "" {
					targetExtID = altExtID
				}
				if targetSysID == "" || targetExtID == "" {
					return fmt.Errorf("both --sys-id and --ext-id are required when using --data-file")
				}
				jsonList, csvList, err := buildTemplateDataFromFile(dataFile)
				if err != nil {
					return err
				}
				advReq := &client.EmailSendWithTemplateAdvancedRequest{
					Scenario:         scenario,
					SysID:            targetSysID,
					ExtID:            targetExtID,
					Testmode:         testmode,
					Attachments:      attachments,
					Statistics:       stats,
					TemplateDataJSON: jsonList,
					TemplateDataCSV:  csvList,
				}
				if priority || duplicity {
					advReq.AdvancedRequestData = &client.AdvancedRequestType{
						Priority:  &priority,
						Duplicity: &duplicity,
					}
				}
				res, err = c.SendEmailWithTemplateAdvanced(cmd.Context(), advReq)
				if err != nil {
					return fmt.Errorf("failed to send advanced template email: %w", err)
				}
			} else {
				req := &client.EmailSendWithTemplateRequest{
					Scenario:    scenario,
					Params:      params,
					Testmode:    testmode,
					Attachments: attachments,
					Statistics:  stats,
				}

				res, err = c.SendEmailWithTemplate(cmd.Context(), req)
				if err != nil {
					return fmt.Errorf("failed to send template email: %w", err)
				}
			}

			out := cmd.OutOrStdout()
			if strings.EqualFold(format, "json") {
				data, err := json.MarshalIndent(res, "", "  ")
				if err != nil {
					return fmt.Errorf("failed to marshal JSON output: %w", err)
				}
				fmt.Fprintln(out, string(data))
				return nil
			}

			w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "MAIN_COMM_ID\tSUB_COMM_IDS\tSCENARIO\tTESTMODE")
			fmt.Fprintln(w, "------------\t------------\t--------\t--------")
			var mainID int64
			if res.MainCommunicationID != nil {
				mainID = *res.MainCommunicationID
			}
			var subIDs []string
			for _, id := range res.SubCommunicationID {
				subIDs = append(subIDs, strconv.FormatInt(id, 10))
			}
			subIDsStr := "-"
			if len(subIDs) > 0 {
				subIDsStr = strings.Join(subIDs, ",")
			}
			fmt.Fprintf(w, "%d\t%s\t%s\t%t\n", mainID, subIDsStr, scenario, testmode)
			return w.Flush()
		},
	}

	cmd.Flags().StringVar(&scenario, "scenario", "", "Scenario name (required, e.g. Default_REST)")
	cmd.Flags().StringSliceVar(&paramsFlag, "params", nil, "Template parameters as key=value pairs (comma-separated or repeated)")
	cmd.Flags().StringSliceVarP(&paramFlag, "param", "p", nil, "Alias for --params")
	cmd.Flags().StringVar(&tagsFlag, "tags", "", "Comma-separated tags")
	cmd.Flags().StringSliceVar(&attachmentPaths, "attachment", nil, "Path to attachment file (can be repeated)")
	cmd.Flags().StringSliceVar(&altAttachmentPaths, "attachments", nil, "Alias for --attachment")
	cmd.Flags().BoolVar(&testmode, "testmode", false, "Enable test mode (generates message without external SMTP delivery)")
	cmd.Flags().StringVar(&dataFile, "data-file", "", "Path to local JSON or CSV dataset file for batch dispatch")
	cmd.Flags().StringVar(&sysID, "sys-id", "", "System ID (required with --data-file)")
	cmd.Flags().StringVar(&altSysID, "sysId", "", "Alias for --sys-id")
	cmd.Flags().StringVar(&extID, "ext-id", "", "External ID (required with --data-file)")
	cmd.Flags().StringVar(&altExtID, "extId", "", "Alias for --ext-id")
	cmd.Flags().BoolVar(&priority, "priority", false, "High priority send")
	cmd.Flags().BoolVar(&duplicity, "duplicity", false, "Allow duplicate message processing")

	_ = cmd.MarkFlagRequired("scenario")

	return cmd
}

func newGetCommunicationStateCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "state <id>",
		Aliases: []string{"input-state"},
		Short:   "Get state of an email communication by ID from ingestion service",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid communication ID: %s", args[0])
			}

			c, err := GetInputClient(cmd.Context())
			if err != nil {
				return err
			}

			state, err := c.GetInputCommunicationState(cmd.Context(), id)
			if err != nil {
				return fmt.Errorf("failed to get communication state: %w", err)
			}

			out := cmd.OutOrStdout()
			if strings.EqualFold(format, "json") {
				data, err := json.MarshalIndent(state, "", "  ")
				if err != nil {
					return fmt.Errorf("failed to marshal JSON output: %w", err)
				}
				fmt.Fprintln(out, string(data))
				return nil
			}

			procState := state.LastProcessingState
			if procState == "" {
				procState = state.ProcessingState
			}
			delivState := state.LastDeliveryState
			if delivState == "" {
				delivState = state.DeliveryState
			}

			fmt.Fprintf(out, "ID:             %d\n", state.ID)
			fmt.Fprintf(out, "Processing:     %s\n", procState)
			fmt.Fprintf(out, "Delivery:       %s\n", delivState)
			if len(state.Runs) > 0 {
				fmt.Fprintf(out, "Runs count:     %d\n", len(state.Runs))
			}
			return nil
		},
	}
}

func newGetInputCommunicationDetailCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "input-detail <id>",
		Aliases: []string{"detail"},
		Short:   "Get full detail of an email communication by ID from ingestion service",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid communication ID: %s", args[0])
			}

			c, err := GetInputClient(cmd.Context())
			if err != nil {
				return err
			}

			detail, err := c.GetInputCommunicationDetail(cmd.Context(), id)
			if err != nil {
				return fmt.Errorf("failed to get communication detail: %w", err)
			}

			out := cmd.OutOrStdout()
			if strings.EqualFold(format, "json") {
				data, err := json.MarshalIndent(detail, "", "  ")
				if err != nil {
					return fmt.Errorf("failed to marshal JSON output: %w", err)
				}
				fmt.Fprintln(out, string(data))
				return nil
			}

			procState := detail.LastProcessingState
			if procState == "" {
				procState = detail.ProcessingState
			}
			delivState := detail.LastDeliveryState
			if delivState == "" {
				delivState = detail.DeliveryState
			}

			fmt.Fprintf(out, "ID:             %d\n", detail.ID)
			fmt.Fprintf(out, "Processing:     %s\n", procState)
			fmt.Fprintf(out, "Delivery:       %s\n", delivState)
			if detail.Scenario != nil {
				fmt.Fprintf(out, "Scenario:       %s\n", *detail.Scenario)
			}
			if detail.SysID != nil {
				fmt.Fprintf(out, "SysID:          %s\n", *detail.SysID)
			}
			if detail.ExtID != nil {
				fmt.Fprintf(out, "ExtID:          %s\n", *detail.ExtID)
			}
			if len(detail.Runs) > 0 {
				fmt.Fprintf(out, "Runs count:     %d\n", len(detail.Runs))
			}
			return nil
		},
	}
}

func newCommunicationLogsCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "logs <id>",
		Aliases: []string{"log"},
		Short:   "Get execution processing logs for an email communication",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid communication ID: %s", args[0])
			}

			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			logs, err := c.GetCommunicationLogs(cmd.Context(), id)
			if err != nil {
				return fmt.Errorf("failed to get communication logs for ID %d: %w", id, err)
			}

			out := cmd.OutOrStdout()
			if strings.EqualFold(format, "json") {
				data, _ := json.MarshalIndent(logs, "", "  ")
				fmt.Fprintln(out, string(data))
				return nil
			}

			if len(logs) == 0 {
				fmt.Fprintf(out, "No logs recorded for communication %d.\n", id)
				return nil
			}

			w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "TIME\tLEVEL\tORIGIN\tMESSAGE")
			fmt.Fprintln(w, "----\t-----\t------\t-------")
			for _, l := range logs {
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", l.InsTime, l.Level, l.Origin, l.Msg)
			}
			return w.Flush()
		},
	}
}

func newCommunicationOriginalCmd() *cobra.Command {
	var outFile string

	cmd := &cobra.Command{
		Use:   "original <id>",
		Short: "Get original source payload of an email communication",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid communication ID: %s", args[0])
			}

			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			orig, err := c.GetCommunicationOriginal(cmd.Context(), id)
			if err != nil {
				return fmt.Errorf("failed to get original source for communication ID %d: %w", id, err)
			}

			if outFile != "" {
				if err := os.WriteFile(outFile, []byte(orig), 0644); err != nil {
					return fmt.Errorf("failed to write original source to %s: %w", outFile, err)
				}
				fmt.Fprintf(cmd.OutOrStdout(), "Original source written to %s\n", outFile)
				return nil
			}

			fmt.Fprintln(cmd.OutOrStdout(), orig)
			return nil
		},
	}

	cmd.Flags().StringVarP(&outFile, "out", "o", "", "Output file path to save original content")
	return cmd
}

func buildTemplateDataFromFile(targetDataFile string) ([]map[string]interface{}, []client.FileHandlerType, error) {
	data, err := os.ReadFile(targetDataFile)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read dataset file %q: %w", targetDataFile, err)
	}

	ext := strings.ToLower(filepath.Ext(targetDataFile))
	if ext == ".csv" {
		encoded := base64.StdEncoding.EncodeToString(data)
		mimeType := "text/csv"
		return nil, []client.FileHandlerType{
			{
				Filename:    filepath.Base(targetDataFile),
				DataHandler: encoded,
				MimeType:    &mimeType,
			},
		}, nil
	} else if ext == ".json" {
		var jsonList []map[string]interface{}
		if err := json.Unmarshal(data, &jsonList); err != nil {
			return nil, nil, fmt.Errorf("failed to parse JSON dataset in %q: %w", targetDataFile, err)
		}
		return jsonList, nil, nil
	}

	// Fallback autodetection by content
	trimmed := strings.TrimSpace(string(data))
	if strings.HasPrefix(trimmed, "[") {
		var jsonList []map[string]interface{}
		if err := json.Unmarshal(data, &jsonList); err != nil {
			return nil, nil, fmt.Errorf("failed to parse JSON dataset in %q: %w", targetDataFile, err)
		}
		return jsonList, nil, nil
	}

	encoded := base64.StdEncoding.EncodeToString(data)
	mimeType := "text/csv"
	return nil, []client.FileHandlerType{
		{
			Filename:    filepath.Base(targetDataFile),
			DataHandler: encoded,
			MimeType:    &mimeType,
		},
	}, nil
}

func newSendEmailTemplateAdvancedCmd() *cobra.Command {
	var scenario string
	var sysID string
	var altSysID string
	var extID string
	var altExtID string
	var dataFile string
	var dataJSON string
	var dataCSV string
	var tagsFlag string
	var attachmentPaths []string
	var altAttachmentPaths []string
	var testmode bool
	var priority bool
	var duplicity bool

	cmd := &cobra.Command{
		Use:     "send-template-advanced",
		Aliases: []string{"send-advanced-template"},
		Short:   "Send batch template emails using a JSON or CSV dataset via the ingestion service",
		Long: `Sends a template-based batch email request using Domail's /ws/domail-input-rest/email/sendWithTemplateAdvanced API.
FreeMarker iterates through the dataset rows/objects, instantiating separate messages for each recipient.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := GetInputClient(cmd.Context())
			if err != nil {
				return err
			}

			targetSysID := sysID
			if targetSysID == "" && altSysID != "" {
				targetSysID = altSysID
			}
			targetExtID := extID
			if targetExtID == "" && altExtID != "" {
				targetExtID = altExtID
			}

			if targetSysID == "" {
				return fmt.Errorf("system ID (--sys-id) is required")
			}
			if targetExtID == "" {
				return fmt.Errorf("external ID (--ext-id) is required")
			}

			var templateJSON []map[string]interface{}
			var templateCSV []client.FileHandlerType

			// Resolve dataset
			targetDataFile := dataFile
			if targetDataFile == "" && dataCSV != "" {
				targetDataFile = dataCSV
			}

			if dataJSON != "" {
				var rawBytes []byte
				if _, err := os.Stat(dataJSON); err == nil {
					rawBytes, err = os.ReadFile(dataJSON)
					if err != nil {
						return fmt.Errorf("failed to read JSON data file %q: %w", dataJSON, err)
					}
				} else {
					rawBytes = []byte(dataJSON)
				}
				if err := json.Unmarshal(rawBytes, &templateJSON); err != nil {
					return fmt.Errorf("failed to parse JSON dataset: %w", err)
				}
			} else if targetDataFile != "" {
				jsonList, csvList, err := buildTemplateDataFromFile(targetDataFile)
				if err != nil {
					return err
				}
				templateJSON = jsonList
				templateCSV = csvList
			} else {
				return fmt.Errorf("dataset must be specified via --data-file, --data-json, or --data-csv")
			}

			// Resolve attachments
			var rawAttachmentPaths []string
			rawAttachmentPaths = append(rawAttachmentPaths, attachmentPaths...)
			rawAttachmentPaths = append(rawAttachmentPaths, altAttachmentPaths...)

			var attachments []client.FileHandlerType
			for _, attPath := range rawAttachmentPaths {
				attPath = strings.TrimSpace(attPath)
				if attPath == "" {
					continue
				}
				attData, err := os.ReadFile(attPath)
				if err != nil {
					return fmt.Errorf("failed to read attachment file %q: %w", attPath, err)
				}
				filename := filepath.Base(attPath)
				detectedMime := mime.TypeByExtension(filepath.Ext(attPath))
				if detectedMime == "" {
					detectedMime = "application/octet-stream"
				}
				encoded := base64.StdEncoding.EncodeToString(attData)
				attachments = append(attachments, client.FileHandlerType{
					Filename:    filename,
					DataHandler: encoded,
					MimeType:    &detectedMime,
				})
			}

			// Resolve tags / statistics
			var stats *client.StatisticsType
			if tagsFlag != "" {
				var tags []string
				for _, t := range strings.Split(tagsFlag, ",") {
					if trimmed := strings.TrimSpace(t); trimmed != "" {
						tags = append(tags, trimmed)
					}
				}
				if len(tags) > 5 {
					return fmt.Errorf("maximum of 5 tags allowed (received %d)", len(tags))
				}
				if len(tags) > 0 {
					stats = &client.StatisticsType{
						Tags: tags,
					}
				}
			}

			req := &client.EmailSendWithTemplateAdvancedRequest{
				Scenario:         scenario,
				SysID:            targetSysID,
				ExtID:            targetExtID,
				Testmode:         testmode,
				Attachments:      attachments,
				Statistics:       stats,
				TemplateDataJSON: templateJSON,
				TemplateDataCSV:  templateCSV,
			}

			if priority || duplicity {
				req.AdvancedRequestData = &client.AdvancedRequestType{
					Priority:  &priority,
					Duplicity: &duplicity,
				}
			}

			res, err := c.SendEmailWithTemplateAdvanced(cmd.Context(), req)
			if err != nil {
				return fmt.Errorf("failed to send advanced template email: %w", err)
			}

			out := cmd.OutOrStdout()
			if strings.EqualFold(format, "json") {
				data, err := json.MarshalIndent(res, "", "  ")
				if err != nil {
					return fmt.Errorf("failed to marshal JSON output: %w", err)
				}
				fmt.Fprintln(out, string(data))
				return nil
			}

			w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "MAIN_COMM_ID\tSUB_COMM_IDS\tSCENARIO\tTESTMODE\tSYS_ID\tEXT_ID")
			fmt.Fprintln(w, "------------\t------------\t--------\t--------\t------\t------")
			var mainID int64
			if res.MainCommunicationID != nil {
				mainID = *res.MainCommunicationID
			}
			var subIDs []string
			for _, id := range res.SubCommunicationID {
				subIDs = append(subIDs, strconv.FormatInt(id, 10))
			}
			subIDsStr := "-"
			if len(subIDs) > 0 {
				subIDsStr = strings.Join(subIDs, ",")
			}
			fmt.Fprintf(w, "%d\t%s\t%s\t%t\t%s\t%s\n", mainID, subIDsStr, scenario, testmode, targetSysID, targetExtID)
			return w.Flush()
		},
	}

	cmd.Flags().StringVar(&scenario, "scenario", "", "Scenario name (required, e.g. Default_REST)")
	cmd.Flags().StringVar(&sysID, "sys-id", "", "System ID (required)")
	cmd.Flags().StringVar(&altSysID, "sysId", "", "Alias for --sys-id")
	cmd.Flags().StringVar(&extID, "ext-id", "", "External ID (required)")
	cmd.Flags().StringVar(&altExtID, "extId", "", "Alias for --ext-id")
	cmd.Flags().StringVar(&dataFile, "data-file", "", "Path to JSON or CSV dataset file")
	cmd.Flags().StringVar(&dataJSON, "data-json", "", "Inline JSON string or path to JSON file containing array of objects")
	cmd.Flags().StringVar(&dataCSV, "data-csv", "", "Path to CSV dataset file")
	cmd.Flags().StringVar(&tagsFlag, "tags", "", "Comma-separated tags (max 5)")
	cmd.Flags().StringSliceVar(&attachmentPaths, "attachment", nil, "Path to attachment file (can be repeated)")
	cmd.Flags().StringSliceVar(&altAttachmentPaths, "attachments", nil, "Alias for --attachment")
	cmd.Flags().BoolVar(&testmode, "testmode", false, "Enable test mode (generates message without external SMTP delivery)")
	cmd.Flags().BoolVar(&priority, "priority", false, "High priority send")
	cmd.Flags().BoolVar(&duplicity, "duplicity", false, "Allow duplicate message processing")

	_ = cmd.MarkFlagRequired("scenario")

	return cmd
}

func newCommunicationPreviewCmd() *cobra.Command {
	var outFile string
	var plain bool

	cmd := &cobra.Command{
		Use:   "preview <id> [runId]",
		Short: "Preview rendered HTML output of an email communication",
		Long:  `Fetches rendered FreeMarker email content without inbox delivery. Accepts communication ID and optional run ID (default: 1).`,
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid communication ID: %s", args[0])
			}

			runID := 1
			if len(args) > 1 {
				parsedRunID, err := strconv.Atoi(args[1])
				if err != nil {
					return fmt.Errorf("invalid run ID: %s", args[1])
				}
				runID = parsedRunID
			}

			c, err := GetClient(cmd.Context())
			if err != nil {
				return err
			}

			preview, err := c.GetCommunicationPreview(cmd.Context(), id, runID)
			if err != nil {
				return fmt.Errorf("failed to get preview for communication ID %d (run %d): %w", id, runID, err)
			}

			if outFile != "" {
				content := preview.HTMLText
				if plain && preview.PlainText != "" {
					content = preview.PlainText
				}
				if err := os.WriteFile(outFile, []byte(content), 0644); err != nil {
					return fmt.Errorf("failed to write preview output to %s: %w", outFile, err)
				}
				fmt.Fprintf(cmd.OutOrStdout(), "Preview content written to %s\n", outFile)
				return nil
			}

			out := cmd.OutOrStdout()
			if strings.EqualFold(format, "json") {
				data, err := json.MarshalIndent(preview, "", "  ")
				if err != nil {
					return fmt.Errorf("failed to marshal preview JSON: %w", err)
				}
				fmt.Fprintln(out, string(data))
				return nil
			}

			if plain && preview.PlainText != "" {
				fmt.Fprintln(out, preview.PlainText)
				return nil
			}

			if preview.HTMLText != "" {
				fmt.Fprintln(out, preview.HTMLText)
				return nil
			}

			if preview.PlainText != "" {
				fmt.Fprintln(out, preview.PlainText)
				return nil
			}

			fmt.Fprintf(out, "No rendered HTML or plain text preview content returned for communication ID %d (run %d)\n", id, runID)
			return nil
		},
	}

	cmd.Flags().StringVarP(&outFile, "out", "o", "", "Output file path to save preview content")
	cmd.Flags().BoolVar(&plain, "plain", false, "Output plain text preview instead of HTML")
	return cmd
}
