package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/mail"
	"os"
	"strings"
	"time"

	"github.com/domail-io/domail-cli/internal/client"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Server wraps the MCP server and Domail client
type Server struct {
	mcpServer *mcp.Server
	client    *client.Client
}

// NewServer creates a new Domail MCP server
func NewServer(version string, c *client.Client) *Server {
	mcpServer := mcp.NewServer(&mcp.Implementation{
		Name:    "domail",
		Version: version,
	}, nil)

	s := &Server{
		mcpServer: mcpServer,
		client:    c,
	}

	s.registerTools()
	return s
}

// Run starts the stdio transport
func (s *Server) Run(ctx context.Context) error {
	return s.mcpServer.Run(ctx, &mcp.StdioTransport{})
}

func (s *Server) registerTools() {
	// 1. domail_status
	type StatusArgs struct{}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "domail_status",
		Description: "Check Domail API status and connectivity",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args StatusArgs) (*mcp.CallToolResult, any, error) {
		res, err := s.client.IsAlive(ctx)
		if err != nil {
			return textResult(fmt.Sprintf("Error checking status: %v", err)), nil, nil
		}
		return textResult(fmt.Sprintf("Domail API at %s is %s", s.client.BaseURL, res.Status)), nil, nil
	})

	// 2. domail_login
	type LoginArgs struct {
		Username string `json:"username" jsonschema:"Domail username"`
		Password string `json:"password" jsonschema:"Domail password"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "domail_login",
		Description: "Authenticate with Domail and store JWT bearer token in session",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args LoginArgs) (*mcp.CallToolResult, any, error) {
		tok, err := s.client.Login(ctx, args.Username, args.Password)
		if err != nil {
			return textResult(fmt.Sprintf("Login failed: %v", err)), nil, nil
		}
		s.client.SetToken(tok)
		return textResult("Login successful. Session token established."), nil, nil
	})

	// 3. domail_list_communications
	type ListCommsArgs struct {
		From          string `json:"from,omitempty" jsonschema:"Start date filter (YYYY-MM-DD)"`
		To            string `json:"to,omitempty" jsonschema:"End date filter (YYYY-MM-DD)"`
		Scenario      string `json:"scenario,omitempty" jsonschema:"Scenario name filter"`
		Recipient     string `json:"recipient,omitempty" jsonschema:"Recipient email address filter"`
		DeliveryState string `json:"delivery_state,omitempty" jsonschema:"Filter by delivery state (e.g. 19, SEEN, CONFIRMED, FAILED)"`
		Tags          string `json:"tags,omitempty" jsonschema:"Filter by tags"`
		Limit         int    `json:"limit,omitempty" jsonschema:"Maximum number of records to return (default 50)"`
		Start         int    `json:"start,omitempty" jsonschema:"Pagination offset start (default 0)"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "domail_list_communications",
		Description: "List and filter email communications by date, scenario, or recipient",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args ListCommsArgs) (*mcp.CallToolResult, any, error) {
		limit := args.Limit
		if limit <= 0 {
			limit = 50
		}

		filterReq := &client.EmailListRequest{
			Limit: limit,
			Start: args.Start,
			Order: "DESC",
			Sort:  "sendTime",
		}

		if args.Scenario != "" {
			filterReq.Filter.Scenario = args.Scenario
		}
		if args.Recipient != "" {
			filterReq.Filter.Address = args.Recipient
		}
		if args.Tags != "" {
			filterReq.Filter.Tags = args.Tags
		}
		if args.DeliveryState != "" {
			if code, err := client.ParseDeliveryState(args.DeliveryState); err == nil {
				filterReq.Filter.DeliveryState = &code
			}
		}
		if args.From != "" {
			if t, err := time.Parse("2006-01-02", args.From); err == nil {
				s := t.Format("2006-01-02T15:04:05")
				filterReq.Filter.SendTimeFrom = &s
			}
		}
		if args.To != "" {
			if t, err := time.Parse("2006-01-02", args.To); err == nil {
				tEnd := time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 0, time.Local)
				s := tEnd.Format("2006-01-02T15:04:05")
				filterReq.Filter.SendTimeTo = &s
			}
		}

		resp, err := s.client.ListCommunications(ctx, filterReq)
		if err != nil {
			return textResult(fmt.Sprintf("Failed to list communications: %v", err)), nil, nil
		}

		data, _ := json.MarshalIndent(resp, "", "  ")
		return textResult(string(data)), nil, nil
	})

	// 4. domail_get_communication
	type GetCommArgs struct {
		ID int64 `json:"id" jsonschema:"Email communication ID"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "domail_get_communication",
		Description: "Get details for an email communication by ID",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args GetCommArgs) (*mcp.CallToolResult, any, error) {
		detail, err := s.client.GetCommunicationDetail(ctx, args.ID)
		if err != nil {
			return textResult(fmt.Sprintf("Failed to get communication: %v", err)), nil, nil
		}

		data, _ := json.MarshalIndent(detail, "", "  ")
		return textResult(string(data)), nil, nil
	})

	// 5. domail_get_tracklinks
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "domail_get_tracklinks",
		Description: "List tracked links and user open statuses for an email communication ID",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args GetCommArgs) (*mcp.CallToolResult, any, error) {
		links, err := s.client.GetCommunicationTrackLinks(ctx, args.ID)
		if err != nil {
			return textResult(fmt.Sprintf("Failed to get track links: %v", err)), nil, nil
		}

		data, _ := json.MarshalIndent(links, "", "  ")
		return textResult(string(data)), nil, nil
	})

	// 6. domail_dashboard_chart
	type DashboardChartArgs struct {
		Period     string `json:"period,omitempty" jsonschema:"Period type: TODAY, THIS_DAY, WEEK, MONTH (default: THIS_DAY)"`
		Scenarios  string `json:"scenarios,omitempty" jsonschema:"Comma-separated scenario names (optional)"`
		TrackLinks string `json:"track_links,omitempty" jsonschema:"Comma-separated track link names (optional)"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "domail_dashboard_chart",
		Description: "Query human-opened track links chart time-series data",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args DashboardChartArgs) (*mcp.CallToolResult, any, error) {
		period := strings.ToUpper(args.Period)
		if period == "" {
			period = "THIS_DAY"
		}

		chartReq := &client.DashboardTrackLinkUserOpensChartRequest{
			ColumnType:     period,
			Scenarios:      []string{},
			TrackLinkNames: []string{},
		}

		if args.Scenarios != "" {
			for _, s := range strings.Split(args.Scenarios, ",") {
				if trimmed := strings.TrimSpace(s); trimmed != "" {
					chartReq.Scenarios = append(chartReq.Scenarios, trimmed)
				}
			}
		}

		if args.TrackLinks != "" {
			for _, l := range strings.Split(args.TrackLinks, ",") {
				if trimmed := strings.TrimSpace(l); trimmed != "" {
					chartReq.TrackLinkNames = append(chartReq.TrackLinkNames, trimmed)
				}
			}
		}

		resp, err := s.client.GetTrackLinkUserOpensChart(ctx, chartReq)
		if err != nil {
			return textResult(fmt.Sprintf("Failed to get dashboard chart: %v", err)), nil, nil
		}

		data, _ := json.MarshalIndent(resp, "", "  ")
		return textResult(string(data)), nil, nil
	})

	// 7. domail_dashboard_update
	type DashboardUpdateArgs struct {
		From string `json:"from" jsonschema:"Start date YYYY-MM-DD (required)"`
		To   string `json:"to" jsonschema:"End date YYYY-MM-DD (required)"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "domail_dashboard_update",
		Description: "Trigger recalculation of dashboard aggregation tables for a date range",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args DashboardUpdateArgs) (*mcp.CallToolResult, any, error) {
		err := s.client.UpdateDashboardData(ctx, args.From, args.To)
		if err != nil {
			return textResult(fmt.Sprintf("Dashboard update failed: %v", err)), nil, nil
		}
		return textResult(fmt.Sprintf("Dashboard aggregation updated successfully for %s to %s", args.From, args.To)), nil, nil
	})

	// 8. domail_send_email
	type SendEmailArgs struct {
		Recipient string `json:"recipient" jsonschema:"Recipient email address (required)"`
		Subject   string `json:"subject" jsonschema:"Email subject (required)"`
		Scenario  string `json:"scenario" jsonschema:"Scenario name (required, e.g. Default_REST)"`
		HTMLFile  string `json:"html_file,omitempty" jsonschema:"Path to local HTML file for message body"`
		HTMLBody  string `json:"html_body,omitempty" jsonschema:"Inline HTML email body content"`
		TextBody  string `json:"text_body,omitempty" jsonschema:"Inline plain text email body content (optional)"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "domail_send_email",
		Description: "Send an email via Domail REST ingestion service with support for referencing local HTML source files or inline content",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args SendEmailArgs) (*mcp.CallToolResult, any, error) {
		if args.Recipient == "" {
			return textResult("Error: recipient is required"), nil, nil
		}
		if args.Subject == "" {
			return textResult("Error: subject is required"), nil, nil
		}
		if args.Scenario == "" {
			return textResult("Error: scenario is required"), nil, nil
		}

		var htmlContent *string
		if args.HTMLFile != "" {
			data, err := os.ReadFile(args.HTMLFile)
			if err != nil {
				return textResult(fmt.Sprintf("Error: failed to read HTML file %q: %v", args.HTMLFile, err)), nil, nil
			}
			s := string(data)
			htmlContent = &s
		} else if args.HTMLBody != "" {
			htmlContent = &args.HTMLBody
		}

		var textContent *string
		if args.TextBody != "" {
			textContent = &args.TextBody
		}

		var recipients []client.EmailAddressType
		if addrs, err := mail.ParseAddressList(args.Recipient); err == nil && len(addrs) > 0 {
			for _, addr := range addrs {
				var namePtr *string
				if addr.Name != "" {
					n := addr.Name
					namePtr = &n
				}
				recipients = append(recipients, client.EmailAddressType{
					EmailAddress: addr.Address,
					AddressName:  namePtr,
				})
			}
		} else {
			for _, part := range strings.Split(args.Recipient, ",") {
				trimmed := strings.TrimSpace(part)
				if trimmed != "" {
					recipients = append(recipients, client.EmailAddressType{
						EmailAddress: trimmed,
					})
				}
			}
		}
		if len(recipients) == 0 {
			return textResult("Error: valid recipient is required"), nil, nil
		}

		sendReq := &client.EmailSendRequest{
			To:            recipients,
			Subject:       &args.Subject,
			HTMLBody:      htmlContent,
			PlainTextBody: textContent,
			Scenario:      args.Scenario,
		}

		resp, err := s.client.SendEmailSimple(ctx, sendReq)
		if err != nil {
			return textResult(fmt.Sprintf("Failed to send email: %v", err)), nil, nil
		}

		data, _ := json.MarshalIndent(resp, "", "  ")
		return textResult(fmt.Sprintf("Email sent successfully.\n%s", string(data))), nil, nil
	})

	// 9. domail_get_communication_state
	type GetCommStateArgs struct {
		ID int64 `json:"id" jsonschema:"Email communication ID"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "domail_get_communication_state",
		Description: "Get communication processing and delivery state from ingestion service by ID",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args GetCommStateArgs) (*mcp.CallToolResult, any, error) {
		state, err := s.client.GetInputCommunicationState(ctx, args.ID)
		if err != nil {
			return textResult(fmt.Sprintf("Failed to get communication state: %v", err)), nil, nil
		}

		data, _ := json.MarshalIndent(state, "", "  ")
		return textResult(string(data)), nil, nil
	})

	// 10. domail_get_input_communication_detail
	type GetCommDetailArgs struct {
		ID int64 `json:"id" jsonschema:"Email communication ID"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "domail_get_input_communication_detail",
		Description: "Get communication detail and processing data from ingestion service by ID",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args GetCommDetailArgs) (*mcp.CallToolResult, any, error) {
		detail, err := s.client.GetInputCommunicationDetail(ctx, args.ID)
		if err != nil {
			return textResult(fmt.Sprintf("Failed to get communication detail: %v", err)), nil, nil
		}

		data, _ := json.MarshalIndent(detail, "", "  ")
		return textResult(string(data)), nil, nil
	})

	// 11. domail_list_scenarios
	type ListScenariosArgs struct {
		Limit    int    `json:"limit,omitempty" jsonschema:"Maximum number of records to return (default 50)"`
		Start    int    `json:"start,omitempty" jsonschema:"Pagination offset start (default 0)"`
		Scenario string `json:"scenario,omitempty" jsonschema:"Scenario name filter"`
		Category string `json:"category,omitempty" jsonschema:"Category filter"`
		Type     string `json:"type,omitempty" jsonschema:"Scenario type filter (STANDARD, TEMPLATE, SMTP, REPORT)"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "domail_list_scenarios",
		Description: "List and filter scenarios from Domail configuration",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args ListScenariosArgs) (*mcp.CallToolResult, any, error) {
		limit := args.Limit
		if limit <= 0 {
			limit = 50
		}

		resp, err := s.client.ListScenarios(ctx, &client.ScenarioListRequest{
			Start: args.Start,
			Limit: limit,
			Sort:  "scenario",
			Order: "ASC",
			Filter: client.ScenarioRequestFilter{
				Scenario: args.Scenario,
				Category: args.Category,
				Type:     args.Type,
			},
		})
		if err != nil {
			return textResult(fmt.Sprintf("Failed to list scenarios: %v", err)), nil, nil
		}
		data, _ := json.MarshalIndent(resp, "", "  ")
		return textResult(string(data)), nil, nil
	})

	// 12. domail_get_scenario
	type GetScenarioArgs struct {
		ID int64 `json:"id" jsonschema:"Scenario ID"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "domail_get_scenario",
		Description: "Get scenario details by ID from Domail configuration",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args GetScenarioArgs) (*mcp.CallToolResult, any, error) {
		sc, err := s.client.GetScenario(ctx, args.ID)
		if err != nil {
			return textResult(fmt.Sprintf("Failed to get scenario: %v", err)), nil, nil
		}
		data, _ := json.MarshalIndent(sc, "", "  ")
		return textResult(string(data)), nil, nil
	})

	// 13. domail_create_scenario
	type CreateScenarioArgs struct {
		Scenario    string `json:"scenario" jsonschema:"Scenario name"`
		Description string `json:"description,omitempty" jsonschema:"Scenario description"`
		Category    string `json:"category,omitempty" jsonschema:"Category name"`
		Group       string `json:"group,omitempty" jsonschema:"Group name"`
		Type        string `json:"type,omitempty" jsonschema:"Scenario type (default STANDARD)"`
		ScriptID    int64  `json:"scriptId" jsonschema:"Associated script ID"`
		TemplateID  *int64 `json:"templateId,omitempty" jsonschema:"Associated template ID"`
		Priority    bool   `json:"priority,omitempty" jsonschema:"Priority flag"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "domail_create_scenario",
		Description: "Create a new scenario in Domail configuration",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args CreateScenarioArgs) (*mcp.CallToolResult, any, error) {
		scenarioType := args.Type
		if scenarioType == "" {
			scenarioType = "STANDARD"
		}
		sc := &client.NewScenario{
			Scenario:    args.Scenario,
			Description: args.Description,
			Category:    args.Category,
			Group:       args.Group,
			Type:        scenarioType,
			ScriptID:    args.ScriptID,
			TemplateID:  args.TemplateID,
			Priority:    args.Priority,
		}
		res, err := s.client.CreateScenario(ctx, sc)
		if err != nil {
			return textResult(fmt.Sprintf("Failed to create scenario: %v", err)), nil, nil
		}
		data, _ := json.MarshalIndent(res, "", "  ")
		return textResult(string(data)), nil, nil
	})

	// 14. domail_update_scenario
	type UpdateScenarioArgs struct {
		ID             int64   `json:"id" jsonschema:"Scenario ID to update"`
		Scenario       *string `json:"scenario,omitempty" jsonschema:"Scenario name"`
		Description    *string `json:"description,omitempty" jsonschema:"Scenario description"`
		Category       *string `json:"category,omitempty" jsonschema:"Category name"`
		Group          *string `json:"group,omitempty" jsonschema:"Group name"`
		ScriptID       *int64  `json:"scriptId,omitempty" jsonschema:"Associated script ID"`
		TemplateID     *int64  `json:"templateId,omitempty" jsonschema:"Associated template ID"`
		Priority       *bool   `json:"priority,omitempty" jsonschema:"Priority flag"`
		Enabled        *bool   `json:"enabled,omitempty" jsonschema:"Enabled flag"`
		ScenarioScript *string `json:"scenarioScript,omitempty" jsonschema:"Scenario SpEL expression script"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "domail_update_scenario",
		Description: "Update an existing scenario in Domail configuration",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args UpdateScenarioArgs) (*mcp.CallToolResult, any, error) {
		existing, err := s.client.GetScenario(ctx, args.ID)
		if err != nil {
			return textResult(fmt.Sprintf("Failed to fetch existing scenario: %v", err)), nil, nil
		}

		newSc := &client.EditScenario{
			Scenario:       existing.Scenario,
			Description:    existing.Description,
			Category:       existing.Category,
			Group:          existing.Group,
			Priority:       existing.Priority,
			Enabled:        existing.Enabled,
			ScenarioScript: existing.ScenarioScript,
			TemplateID:     existing.TemplateID,
		}
		if existing.ScriptID != nil {
			newSc.ScriptID = *existing.ScriptID
		}

		if args.Scenario != nil {
			newSc.Scenario = *args.Scenario
		}
		if args.Description != nil {
			newSc.Description = *args.Description
		}
		if args.Category != nil {
			newSc.Category = *args.Category
		}
		if args.Group != nil {
			newSc.Group = *args.Group
		}
		if args.ScriptID != nil {
			newSc.ScriptID = *args.ScriptID
		}
		if args.TemplateID != nil {
			newSc.TemplateID = args.TemplateID
		}
		if args.Priority != nil {
			newSc.Priority = *args.Priority
		}
		if args.Enabled != nil {
			newSc.Enabled = *args.Enabled
		}
		if args.ScenarioScript != nil {
			newSc.ScenarioScript = *args.ScenarioScript
		}

		res, err := s.client.UpdateScenario(ctx, args.ID, newSc)
		if err != nil {
			return textResult(fmt.Sprintf("Failed to update scenario: %v", err)), nil, nil
		}
		data, _ := json.MarshalIndent(res, "", "  ")
		return textResult(string(data)), nil, nil
	})

	// 15. domail_list_scripts
	type ListScriptsArgs struct {
		Limit int    `json:"limit,omitempty" jsonschema:"Maximum number of records to return (default 50)"`
		Start int    `json:"start,omitempty" jsonschema:"Pagination offset start (default 0)"`
		Name  string `json:"name,omitempty" jsonschema:"Script name filter"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "domail_list_scripts",
		Description: "List scripts from Domail configuration",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args ListScriptsArgs) (*mcp.CallToolResult, any, error) {
		limit := args.Limit
		if limit <= 0 {
			limit = 50
		}

		resp, err := s.client.ListScripts(ctx, &client.ScriptListRequest{
			Start:  args.Start,
			Limit:  limit,
			Sort:   "name",
			Order:  "ASC",
			Filter: client.ScriptRequestFilter{Name: args.Name},
		})
		if err != nil {
			return textResult(fmt.Sprintf("Failed to list scripts: %v", err)), nil, nil
		}
		data, _ := json.MarshalIndent(resp, "", "  ")
		return textResult(string(data)), nil, nil
	})

	// 16. domail_get_script
	type GetScriptArgs struct {
		ID int64 `json:"id" jsonschema:"Script ID"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "domail_get_script",
		Description: "Get script details and source code by ID from Domail configuration",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args GetScriptArgs) (*mcp.CallToolResult, any, error) {
		sc, err := s.client.GetScript(ctx, args.ID)
		if err != nil {
			return textResult(fmt.Sprintf("Failed to get script: %v", err)), nil, nil
		}
		data, _ := json.MarshalIndent(sc, "", "  ")
		return textResult(string(data)), nil, nil
	})

	// 17. domail_create_script
	type CreateScriptArgs struct {
		Name        string `json:"name" jsonschema:"Script name"`
		Description string `json:"description,omitempty" jsonschema:"Script description"`
		Script      string `json:"script,omitempty" jsonschema:"Inline script source code"`
		ScriptFile  string `json:"scriptFile,omitempty" jsonschema:"Path to local file containing script code"`
		SaveToCoar  bool   `json:"saveToCoar,omitempty" jsonschema:"Save result to COAR flag"`
		SendEmail   bool   `json:"sendEmail,omitempty" jsonschema:"Send email flag"`
		SendSMS     bool   `json:"sendSms,omitempty" jsonschema:"Send SMS flag"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "domail_create_script",
		Description: "Create a new script in Domail configuration, supporting script file path or inline code",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args CreateScriptArgs) (*mcp.CallToolResult, any, error) {
		scriptContent := args.Script
		if args.ScriptFile != "" {
			data, err := os.ReadFile(args.ScriptFile)
			if err != nil {
				return textResult(fmt.Sprintf("Failed to read script file %q: %v", args.ScriptFile, err)), nil, nil
			}
			scriptContent = string(data)
		}

		sc := &client.NewScript{
			Name:        args.Name,
			Description: args.Description,
			Script:      scriptContent,
			SaveToCoar:  args.SaveToCoar,
			SendEmail:   args.SendEmail,
			SendSMS:     args.SendSMS,
		}
		res, err := s.client.CreateScript(ctx, sc)
		if err != nil {
			return textResult(fmt.Sprintf("Failed to create script: %v", err)), nil, nil
		}
		data, _ := json.MarshalIndent(res, "", "  ")
		return textResult(string(data)), nil, nil
	})

	// 18. domail_update_script
	type UpdateScriptArgs struct {
		ID          int64   `json:"id" jsonschema:"Script ID to update"`
		Name        *string `json:"name,omitempty" jsonschema:"Script name"`
		Description *string `json:"description,omitempty" jsonschema:"Script description"`
		Script      *string `json:"script,omitempty" jsonschema:"Inline script source code"`
		ScriptFile  *string `json:"scriptFile,omitempty" jsonschema:"Path to local file containing replacement script code"`
		SaveToCoar  *bool   `json:"saveToCoar,omitempty" jsonschema:"Save result to COAR flag"`
		SendEmail   *bool   `json:"sendEmail,omitempty" jsonschema:"Send email flag"`
		SendSMS     *bool   `json:"sendSms,omitempty" jsonschema:"Send SMS flag"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "domail_update_script",
		Description: "Update an existing script in Domail configuration, supporting script file path or inline code",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args UpdateScriptArgs) (*mcp.CallToolResult, any, error) {
		existing, err := s.client.GetScript(ctx, args.ID)
		if err != nil {
			return textResult(fmt.Sprintf("Failed to fetch existing script: %v", err)), nil, nil
		}

		targetCode := existing.Script
		if args.ScriptFile != nil && *args.ScriptFile != "" {
			data, err := os.ReadFile(*args.ScriptFile)
			if err != nil {
				return textResult(fmt.Sprintf("Failed to read script file %q: %v", *args.ScriptFile, err)), nil, nil
			}
			targetCode = string(data)
		} else if args.Script != nil {
			targetCode = *args.Script
		}

		newSc := &client.NewScript{
			Name:        existing.Name,
			Description: existing.Description,
			Script:      targetCode,
			SaveToCoar:  existing.SaveToCoar,
			SendEmail:   existing.SendEmail,
			SendSMS:     existing.SendSMS,
		}

		if args.Name != nil {
			newSc.Name = *args.Name
		}
		if args.Description != nil {
			newSc.Description = *args.Description
		}
		if args.SaveToCoar != nil {
			newSc.SaveToCoar = *args.SaveToCoar
		}
		if args.SendEmail != nil {
			newSc.SendEmail = *args.SendEmail
		}
		if args.SendSMS != nil {
			newSc.SendSMS = *args.SendSMS
		}

		res, err := s.client.UpdateScript(ctx, args.ID, newSc)
		if err != nil {
			return textResult(fmt.Sprintf("Failed to update script: %v", err)), nil, nil
		}
		data, _ := json.MarshalIndent(res, "", "  ")
		return textResult(string(data)), nil, nil
	})

	// 19. domail_get_scenario_constants
	type GetScenarioConstantsArgs struct {
		ScenarioID int64 `json:"scenarioId" jsonschema:"Scenario ID to fetch constants for"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "domail_get_scenario_constants",
		Description: "Get configured scenario constants (from.address, returnPath.address, etc.) for a scenario",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args GetScenarioConstantsArgs) (*mcp.CallToolResult, any, error) {
		constants, err := s.client.GetScenarioConstants(ctx, args.ScenarioID)
		if err != nil {
			return textResult(fmt.Sprintf("Failed to get scenario constants: %v", err)), nil, nil
		}
		data, _ := json.MarshalIndent(constants, "", "  ")
		return textResult(string(data)), nil, nil
	})

	// 20. domail_set_scenario_constants
	type SetScenarioConstantsArgs struct {
		ScenarioID int64                     `json:"scenarioId" jsonschema:"Scenario ID to configure constants for"`
		Constants  []client.ScenarioConstant `json:"constants" jsonschema:"Array of scenario constants to configure (e.g. from.address, returnPath.address)"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "domail_set_scenario_constants",
		Description: "Set or update scenario constants for a scenario",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args SetScenarioConstantsArgs) (*mcp.CallToolResult, any, error) {
		res, err := s.client.SetScenarioConstants(ctx, args.ScenarioID, args.Constants)
		if err != nil {
			return textResult(fmt.Sprintf("Failed to set scenario constants: %v", err)), nil, nil
		}
		data, _ := json.MarshalIndent(res, "", "  ")
		return textResult(string(data)), nil, nil
	})

	// 21. domail_get_communication_logs
	type GetCommunicationLogsArgs struct {
		ID int64 `json:"id" jsonschema:"Communication ID (emailRequest ID) to fetch execution logs for"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "domail_get_communication_logs",
		Description: "Get execution processing logs and error messages for an email communication",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args GetCommunicationLogsArgs) (*mcp.CallToolResult, any, error) {
		logs, err := s.client.GetCommunicationLogs(ctx, args.ID)
		if err != nil {
			return textResult(fmt.Sprintf("Failed to get communication logs: %v", err)), nil, nil
		}
		data, _ := json.MarshalIndent(logs, "", "  ")
		return textResult(string(data)), nil, nil
	})

	// 22. domail_list_blacklist
	type ListBlacklistArgs struct {
		ScenarioID *int32 `json:"scenario_id,omitempty" jsonschema:"Filter by scenario ID"`
		Since      string `json:"since,omitempty" jsonschema:"Filter records inserted after date/time (YYYY-MM-DD or RFC3339)"`
		To         string `json:"to,omitempty" jsonschema:"Filter records inserted before date/time (YYYY-MM-DD or RFC3339)"`
		Type       string `json:"type,omitempty" jsonschema:"Filter by unsubscription type (GLOBAL, SCENARIO, ALL)"`
		Blocked    *bool  `json:"blocked,omitempty" jsonschema:"Filter by blocked state (true/false)"`
		Email      string `json:"email,omitempty" jsonschema:"Filter by email address"`
		Limit      int    `json:"limit,omitempty" jsonschema:"Maximum records to return (default 50)"`
		Start      int    `json:"start,omitempty" jsonschema:"Pagination offset start (default 0)"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "domail_list_blacklist",
		Description: "List suppressed/unsubscribed email addresses with incremental timestamp filters",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args ListBlacklistArgs) (*mcp.CallToolResult, any, error) {
		limit := args.Limit
		if limit <= 0 {
			limit = 50
		}
		blType := args.Type
		if blType == "" {
			blType = "ALL"
		}

		filterReq := &client.BlacklistListRequest{
			Limit: limit,
			Start: args.Start,
			Sort:  "inserted",
			Order: "DESC",
			Filter: client.BlacklistRequestFilter{
				Type:       blType,
				ScenarioID: args.ScenarioID,
				Blocked:    args.Blocked,
			},
		}

		if args.Email != "" {
			filterReq.Filter.Email = strings.ToLower(strings.TrimSpace(args.Email))
		}

		if args.Since != "" {
			if t, err := time.Parse("2006-01-02", args.Since); err == nil {
				s := t.Format("2006-01-02T15:04:05")
				filterReq.Filter.InsertedFrom = &s
			} else if t, err := time.Parse(time.RFC3339, args.Since); err == nil {
				s := t.Format("2006-01-02T15:04:05")
				filterReq.Filter.InsertedFrom = &s
			}
		}

		if args.To != "" {
			if t, err := time.Parse("2006-01-02", args.To); err == nil {
				tEnd := time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 0, time.Local)
				s := tEnd.Format("2006-01-02T15:04:05")
				filterReq.Filter.InsertedTo = &s
			} else if t, err := time.Parse(time.RFC3339, args.To); err == nil {
				s := t.Format("2006-01-02T15:04:05")
				filterReq.Filter.InsertedTo = &s
			}
		}

		res, err := s.client.ListBlacklist(ctx, filterReq)
		if err != nil {
			return textResult(fmt.Sprintf("Failed to list blacklist entries: %v", err)), nil, nil
		}
		data, _ := json.MarshalIndent(res, "", "  ")
		return textResult(string(data)), nil, nil
	})

	// 23. domail_check_blacklist
	type CheckBlacklistArgs struct {
		Email      string `json:"email" jsonschema:"Email address to check"`
		ScenarioID *int32 `json:"scenario_id,omitempty" jsonschema:"Optional scenario ID to check against"`
	}
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "domail_check_blacklist",
		Description: "Check whether a specific email address is suppressed/blacklisted",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args CheckBlacklistArgs) (*mcp.CallToolResult, any, error) {
		isBlocked, entry, err := s.client.CheckBlacklist(ctx, args.Email, args.ScenarioID)
		if err != nil {
			return textResult(fmt.Sprintf("Failed to check blacklist status: %v", err)), nil, nil
		}

		res := map[string]interface{}{
			"email":   args.Email,
			"blocked": isBlocked,
		}
		if entry != nil {
			res["entry"] = entry
		}
		data, _ := json.MarshalIndent(res, "", "  ")
		return textResult(string(data)), nil, nil
	})
}

func textResult(msg string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: msg},
		},
	}
}
