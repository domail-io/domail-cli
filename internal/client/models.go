package client

import (
	"encoding/json"
	"fmt"
	"time"
)

// LoginRequest holds credentials for /login
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// IsAliveResponse holds /domic/isAlive response
type IsAliveResponse struct {
	Status string `json:"status"`
}

// EmailRequestFilter filters email requests
type EmailRequestFilter struct {
	ID           *int64  `json:"id,omitempty"`
	Address      string  `json:"address,omitempty"`
	Category     string  `json:"category,omitempty"`
	Channel      string  `json:"channel,omitempty"`
	Group        string  `json:"group,omitempty"`
	Instance     string  `json:"instance,omitempty"`
	Name         string  `json:"name,omitempty"`
	Operation    string  `json:"operation,omitempty"`
	Scenario     string  `json:"scenario,omitempty"`
	SendTimeFrom *string `json:"sendTimeFrom,omitempty"`
	SendTimeTo   *string `json:"sendTimeTo,omitempty"`
	SysID        string  `json:"sysId,omitempty"`
	Tags         string  `json:"tags,omitempty"`
	TargetUser   string  `json:"targetUser,omitempty"`
	DeliveryState *int   `json:"deliveryState,omitempty"`
}

// EmailListRequest represents request payload for POST /domic/emailListRequest
type EmailListRequest struct {
	Filter EmailRequestFilter `json:"filter"`
	Limit  int                `json:"limit"`
	Start  int                `json:"start"`
	Order  string             `json:"order,omitempty"`
	Sort   string             `json:"sort,omitempty"`
}

// EmailRequestEntry represents an item in EmailListResponse
type EmailRequestEntry struct {
	ID                    int64  `json:"id"`
	Address               string `json:"address"`
	Category              string `json:"category"`
	DeliveryState         string `json:"deliveryState"`
	Group                 string `json:"group"`
	IsMeta                bool   `json:"isMeta"`
	IsMultipleAddresses   bool   `json:"isMultipleAddresses"`
	MessageTypes          string `json:"messageTypes"`
	MultipleDeliveryState bool   `json:"multipleDeliveryState"`
	MultipleRuns          bool   `json:"multipleRuns"`
	MultipleState         bool   `json:"multipleState"`
	Restricted            bool   `json:"restricted"`
	Scenario              string `json:"scenario"`
	SendTime              string `json:"sendTime"`
	State                 string `json:"state"`
	TargetUser            string `json:"targetUser"`
}

// EmailListResponse represents response from POST /domic/emailListRequest
type EmailListResponse struct {
	Count int64               `json:"count"`
	Data  []EmailRequestEntry `json:"data"`
}

// EmailRequestDetail represents response from GET /domic/emailRequest/{id}/detail
type EmailRequestDetail struct {
	ID            int64                  `json:"id"`
	Scenario      string                 `json:"scenario"`
	State         string                 `json:"state"`
	DeliveryState string                 `json:"deliveryState"`
	SendTime      string                 `json:"sendTime"`
	RcvTime       string                 `json:"rcvTime"`
	Subject       string                 `json:"subject"`
	From          string                 `json:"from"`
	Raw           map[string]interface{} `json:"raw,omitempty"`
}

// Address represents recipient address
type Address struct {
	Address string `json:"address"`
	Type    string `json:"type"`
}

// TrackLinkSummary contains click summary
type TrackLinkSummary struct {
	CallCount int    `json:"callCount"`
	FirstCall string `json:"firstCall"`
	LastCall  string `json:"lastCall"`
}

// TrackLink represents a tracked link in an email
type TrackLink struct {
	EntryID               int64             `json:"entryId"`
	EmailNum              int               `json:"emailNum"`
	RunID                 int               `json:"runId"`
	TrackLinkNumber       int               `json:"trackLinkNumber"`
	TrackLinkName         string            `json:"trackLinkName"`
	TrackLinkURL          string            `json:"trackLinkUrl"`
	TrackLinkDomain       string            `json:"trackLinkDomain"`
	IsTrackPixel          bool              `json:"isTrackPixel"`
	OpenedByUser          bool              `json:"openedByUser"`
	OpenedByUserTimestamp string            `json:"openedByUserTimestamp"`
	Address               string            `json:"address"`
	AddressList           []Address         `json:"addressList"`
	UserSummary           *TrackLinkSummary `json:"userSummary"`
	BotSummary            *TrackLinkSummary `json:"botSummary"`
}

// DashboardTrackLinkUserOpensChartRequest for POST /domic/dashboardTrackLinkUserOpens/chart
type DashboardTrackLinkUserOpensChartRequest struct {
	ColumnType     string   `json:"columnType"` // TODAY, THIS_DAY, WEEK, MONTH
	Scenarios      []string `json:"scenarios"`
	TrackLinkNames []string `json:"trackLinkNames"`
}

// TrackLinkUserOpensChartData item in chart response
type TrackLinkUserOpensChartData struct {
	Data          []float64 `json:"data"`
	Scenario      string    `json:"scenario"`
	TrackLinkName string    `json:"trackLinkName"`
}

// DashboardTrackLinkUserOpensChartResponse response for chart query
type DashboardTrackLinkUserOpensChartResponse struct {
	ColumnType string                        `json:"columnType"`
	DataKeys   []string                      `json:"dataKeys"`
	Data       []TrackLinkUserOpensChartData `json:"data"`
}

// DashboardUpdateDataRequest for POST /domic/dashboard/updateData
type DashboardUpdateDataRequest struct {
	From string `json:"from"` // YYYY-MM-DD
	To   string `json:"to"`   // YYYY-MM-DD
}

// APIError represents Spring Boot standard error response
type APIError struct {
	Timestamp string `json:"timestamp"`
	Status    int    `json:"status"`
	ErrorMsg  string `json:"error"`
	Message   string `json:"message"`
	Path      string `json:"path"`
}

func (e *APIError) Error() string {
	msg := e.Message
	if msg == "" || msg == "No message available" {
		msg = e.ErrorMsg
	}
	if e.Path != "" {
		return fmt.Sprintf("HTTP %d (%s) at %s", e.Status, msg, e.Path)
	}
	if msg != "" {
		return fmt.Sprintf("HTTP %d (%s)", e.Status, msg)
	}
	return fmt.Sprintf("API error: status %d", e.Status)
}

// --- Ingestion REST API (/ws/domail-input-rest/) Models ---

// EmailAddressType represents an email recipient address with optional name
type EmailAddressType struct {
	EmailAddress string  `json:"emailAddress"`
	AddressName  *string `json:"addressName,omitempty"`
}

// FileHandlerType represents a file attachment with base64 encoded dataHandler
type FileHandlerType struct {
	Filename    string  `json:"filename"`
	DataHandler string  `json:"dataHandler"`
	ContentID   *string `json:"contentID,omitempty"`
	MimeType    *string `json:"mimeType,omitempty"`
	Encoding    *string `json:"encoding,omitempty"`
}

// StatisticsType holds operational and classification tags
type StatisticsType struct {
	Group     *string  `json:"group,omitempty"`
	Operation *string  `json:"operation,omitempty"`
	Category  *string  `json:"category,omitempty"`
	Tags      []string `json:"tags,omitempty"`
}

// AdvancedRequestType holds scheduling, priority, and duplicity flags
type AdvancedRequestType struct {
	Priority  *bool   `json:"priority,omitempty"`
	Duplicity *bool   `json:"duplicity,omitempty"`
	SendTime  *string `json:"sendTime,omitempty"`
}

// AdditionalContentType holds custom key-value metadata
type AdditionalContentType struct {
	Key   string      `json:"key,omitempty"`
	Value interface{} `json:"value,omitempty"`
}

// EmailSendRequest represents the payload for POST /ws/domail-input-rest/email/send
type EmailSendRequest struct {
	To            []EmailAddressType `json:"to"`
	Subject       *string            `json:"subject,omitempty"`
	HTMLBody      *string            `json:"htmlBody,omitempty"`
	PlainTextBody *string            `json:"plainTextBody,omitempty"`
	Scenario      string             `json:"scenario"`
	Testmode      bool               `json:"testmode,omitempty"`
	Attachments   []FileHandlerType  `json:"attachments,omitempty"`
	Statistics    *StatisticsType    `json:"statistics,omitempty"`
}

// EmailSendAdvancedRequest represents the payload for POST /ws/domail-input-rest/email/sendAdvanced
type EmailSendAdvancedRequest struct {
	EmailSendRequest
	SysID               string                  `json:"sysId"`
	ExtID               string                  `json:"extId"`
	AdvancedRequestData *AdvancedRequestType    `json:"advancedRequestData,omitempty"`
	AdditionalContent   []AdditionalContentType `json:"additionalContent,omitempty"`
}

// CommunicationID represents the response from /email/send and /email/sendAdvanced
type CommunicationID struct {
	ID int64 `json:"id"`
}

// ParametersTemplate represents a key-value template parameter for sendWithTemplate
type ParametersTemplate struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// EmailSendWithTemplateRequest represents payload for POST /ws/domail-input-rest/email/sendWithTemplate
type EmailSendWithTemplateRequest struct {
	Scenario    string               `json:"scenario"`
	Params      []ParametersTemplate `json:"params"`
	Testmode    bool                 `json:"testmode,omitempty"`
	Attachments []FileHandlerType    `json:"attachments,omitempty"`
	Statistics  *StatisticsType      `json:"statistics,omitempty"`
}

// EmailSendWithTemplateAdvancedRequest represents payload for POST /ws/domail-input-rest/email/sendWithTemplateAdvanced
type EmailSendWithTemplateAdvancedRequest struct {
	Scenario            string                   `json:"scenario"`
	SysID               string                   `json:"sysId"`
	ExtID               string                   `json:"extId"`
	Testmode            bool                     `json:"testmode,omitempty"`
	AdvancedRequestData *AdvancedRequestType     `json:"advancedRequestData,omitempty"`
	Attachments         []FileHandlerType        `json:"attachments,omitempty"`
	Statistics          *StatisticsType          `json:"statistics,omitempty"`
	TemplateDataJSON    []map[string]interface{} `json:"templateDataJSON,omitempty"`
	TemplateDataCSV     []FileHandlerType        `json:"templateDataCSV,omitempty"`
}

// CommunicationTemplateID represents the response from /email/sendWithTemplate and /email/sendWithTemplateAdvanced
type CommunicationTemplateID struct {
	MainCommunicationID *int64  `json:"mainCommunicationId,omitempty"`
	SubCommunicationID  []int64 `json:"subCommunicationId,omitempty"`
}

// StateEmailType represents per-recipient state in a communication run
type StateEmailType struct {
	AddressNumber   int     `json:"addressNumber,omitempty"`
	AddressName     *string `json:"addressName,omitempty"`
	EmailAddress    string  `json:"emailAddress,omitempty"`
	ProcessingState string  `json:"processingState,omitempty"`
	DeliveryState   string  `json:"deliveryState,omitempty"`
}

// StateRunType represents run state in communication state response
type StateRunType struct {
	RunID           int              `json:"runId,omitempty"`
	ProcessingState string           `json:"processingState,omitempty"`
	DeliveryState   string           `json:"deliveryState,omitempty"`
	SentEmails      []StateEmailType `json:"sentEmails,omitempty"`
}

// CommunicationStateType represents the response from GET /communication/{id}/state
type CommunicationStateType struct {
	ID                  int64          `json:"id"`
	RunID               int            `json:"runId,omitempty"`
	LastProcessingState string         `json:"lastProcessingState,omitempty"`
	ProcessingState     string         `json:"processingState,omitempty"`
	LastDeliveryState   string         `json:"lastDeliveryState,omitempty"`
	DeliveryState       string         `json:"deliveryState,omitempty"`
	Runs                []StateRunType `json:"runs,omitempty"`
}

// SendCommunicationType represents a sent email in communication detail runs
type SendCommunicationType struct {
	AddressNumber   int     `json:"addressNumber"`
	AddressName     *string `json:"addressName,omitempty"`
	EmailAddress    string  `json:"emailAddress"`
	ProcessingState string  `json:"processingState"`
	DeliveryState   string  `json:"deliveryState"`
	MessageID       *string `json:"messageId,omitempty"`
	SendTime        *string `json:"sendTime,omitempty"`
}

// CommunicationProcDataType represents run processing data in communication detail
type CommunicationProcDataType struct {
	RunID           int                     `json:"runId,omitempty"`
	ProcTime        *string                 `json:"procTime,omitempty"`
	ScenarioName    *string                 `json:"scenarioName,omitempty"`
	ProcessingState string                  `json:"processingState,omitempty"`
	DeliveryState   string                  `json:"deliveryState,omitempty"`
	SentEmails      []SendCommunicationType `json:"sentEmails,omitempty"`
}

// InputCommunicationDetail represents the response from GET /communication/{id}/detail
type InputCommunicationDetail struct {
	ID                  int64                       `json:"id"`
	RcvTime             *string                     `json:"rcvTime,omitempty"`
	SysID               *string                     `json:"sysId,omitempty"`
	ExtID               *string                     `json:"extId,omitempty"`
	LastProcessingState string                      `json:"lastProcessingState"`
	ProcessingState     string                      `json:"processingState,omitempty"`
	LastDeliveryState   string                      `json:"lastDeliveryState"`
	DeliveryState       string                      `json:"deliveryState,omitempty"`
	Scenario            *string                     `json:"scenario,omitempty"`
	Testmode            *bool                       `json:"testmode,omitempty"`
	Statistics          *StatisticsType             `json:"statistics,omitempty"`
	AdvancedRequestData *AdvancedRequestType        `json:"advancedRequestData,omitempty"`
	Runs                []CommunicationProcDataType `json:"runs,omitempty"`
}

// RestErrorResponse represents an error response from the input REST service
type RestErrorResponse struct {
	ResponseCode string `json:"responseCode,omitempty"`
	Message      string `json:"message,omitempty"`
}

func (e *RestErrorResponse) Error() string {
	if e.Message != "" {
		if e.ResponseCode != "" {
			return fmt.Sprintf("%s: %s", e.ResponseCode, e.Message)
		}
		return e.Message
	}
	if e.ResponseCode != "" {
		return e.ResponseCode
	}
	return "unknown REST error"
}

// Timestamp represents a Domail timestamp object with JSON serialization support
type Timestamp struct {
	Time int64  `json:"time,omitempty"`
	Raw  string `json:"-"`
}

func (t *Timestamp) UnmarshalJSON(b []byte) error {
	var obj struct {
		Time int64 `json:"time"`
	}
	if err := json.Unmarshal(b, &obj); err == nil && obj.Time != 0 {
		t.Time = obj.Time
		t.Raw = time.UnixMilli(obj.Time).Format("2006-01-02 15:04:05")
		return nil
	}
	var num int64
	if err := json.Unmarshal(b, &num); err == nil {
		t.Time = num
		t.Raw = time.UnixMilli(num).Format("2006-01-02 15:04:05")
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		t.Raw = s
		return nil
	}
	t.Raw = string(b)
	return nil
}

func (t *Timestamp) MarshalJSON() ([]byte, error) {
	if t == nil {
		return []byte("null"), nil
	}
	if t.Time != 0 {
		return json.Marshal(map[string]interface{}{"time": t.Time})
	}
	return json.Marshal(t.Raw)
}

func (t *Timestamp) String() string {
	if t == nil {
		return ""
	}
	if t.Raw != "" {
		return t.Raw
	}
	if t.Time != 0 {
		return time.UnixMilli(t.Time).Format("2006-01-02 15:04:05")
	}
	return ""
}

// ScenarioRequestFilter represents filter for scenarioListRequest
type ScenarioRequestFilter struct {
	Category  string `json:"category,omitempty"`
	Group     string `json:"group,omitempty"`
	Operation string `json:"operation,omitempty"`
	Scenario  string `json:"scenario,omitempty"`
	Type      string `json:"type,omitempty"`
}

// ScenarioListRequest represents POST /domic/scenarioListRequest payload
type ScenarioListRequest struct {
	Filter ScenarioRequestFilter `json:"filter"`
	Limit  int                   `json:"limit"`
	Start  int                   `json:"start"`
	Order  string                `json:"order,omitempty"`
	Sort   string                `json:"sort,omitempty"`
}

// ScenarioEntry represents an item in ScenarioListResponse
type ScenarioEntry struct {
	ID           int64  `json:"id"`
	Scenario     string `json:"scenario"`
	Description  string `json:"description"`
	Enabled      bool   `json:"enabled"`
	IsDefault    bool   `json:"isDefault"`
	ScriptName   string `json:"scriptName"`
	TemplateName string `json:"templateName"`
	Type         string `json:"type"`
}

// ScenarioListResponse represents response from POST /domic/scenarioListRequest
type ScenarioListResponse struct {
	Count int64           `json:"count"`
	Data  []ScenarioEntry `json:"data"`
}

// Scenario represents full scenario details from GET /domic/scenario/{id}
type Scenario struct {
	ID             int64  `json:"id"`
	Scenario       string `json:"scenario"`
	Description    string `json:"description,omitempty"`
	Category       string `json:"category,omitempty"`
	Group          string `json:"group,omitempty"`
	Type           string `json:"type,omitempty"`
	ScriptID       *int64 `json:"scriptId,omitempty"`
	ScriptName     string `json:"scriptName,omitempty"`
	ScenarioScript string `json:"scenarioScript,omitempty"`
	TemplateID     *int64 `json:"templateId,omitempty"`
	TemplateName   string `json:"templateName,omitempty"`
	Priority       bool   `json:"priority"`
	Enabled        bool   `json:"enabled"`
	IsDefault      bool   `json:"isDefault"`
	Created        string `json:"created,omitempty"`
	CreatedBy      string `json:"createdBy,omitempty"`
	Changed        string `json:"changed,omitempty"`
	ChangedBy      string `json:"changedBy,omitempty"`
}

// NewScenario represents payload for PUT /domic/scenario
type NewScenario struct {
	Scenario    string `json:"scenario"`
	Description string `json:"description,omitempty"`
	Category    string `json:"category,omitempty"`
	Group       string `json:"group,omitempty"`
	Priority    bool   `json:"priority"`
	ScriptID    int64  `json:"scriptId"`
	TemplateID  *int64 `json:"templateId,omitempty"`
	Type        string `json:"type"` // STANDARD, TEMPLATE, SMTP, REPORT
}

// EditScenario represents payload for POST /domic/scenario/{id}
type EditScenario struct {
	Category       string `json:"category,omitempty"`
	Description    string `json:"description,omitempty"`
	Enabled        bool   `json:"enabled"`
	Group          string `json:"group,omitempty"`
	Priority       bool   `json:"priority"`
	Scenario       string `json:"scenario"`
	ScenarioScript string `json:"scenarioScript"`
	ScriptID       int64  `json:"scriptId"`
	TemplateID     *int64 `json:"templateId,omitempty"`
}

// ScriptRequestFilter represents filter for scriptListRequest
type ScriptRequestFilter struct {
	Name string `json:"name,omitempty"`
}

// ScriptListRequest represents POST /domic/scriptListRequest payload
type ScriptListRequest struct {
	Filter ScriptRequestFilter `json:"filter"`
	Limit  int                 `json:"limit"`
	Start  int                 `json:"start"`
	Order  string              `json:"order,omitempty"`
	Sort   string              `json:"sort,omitempty"`
}

// ScriptEntry represents an item in ScriptListResponse
type ScriptEntry struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	SaveToCoar  bool   `json:"saveToCoar"`
	SendEmail   bool   `json:"sendEmail"`
	SendSMS     bool   `json:"sendSms"`
}

// ScriptListResponse represents response from POST /domic/scriptListRequest
type ScriptListResponse struct {
	Count int64         `json:"count"`
	Data  []ScriptEntry `json:"data"`
}

// Script represents full script details from GET /domic/script/{id}
type Script struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Script      string `json:"script,omitempty"`
	SaveToCoar  bool   `json:"saveToCoar"`
	SendEmail   bool   `json:"sendEmail"`
	SendSMS     bool   `json:"sendSms"`
	Created     string `json:"created,omitempty"`
	CreatedBy   string `json:"createdBy,omitempty"`
	Changed     string `json:"changed,omitempty"`
	ChangedBy   string `json:"changedBy,omitempty"`
}

// NewScript represents payload for PUT /domic/script and POST /domic/script/{id}
type NewScript struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Script      string `json:"script"`
	SaveToCoar  bool   `json:"saveToCoar"`
	SendEmail   bool   `json:"sendEmail"`
	SendSMS     bool   `json:"sendSms"`
}

// ConstantDefinition represents available system constant definition from GET /rs/domic/scenario/constants
type ConstantDefinition struct {
	Name         string `json:"name"`
	DisplayName  string `json:"displayName"`
	DefaultValue string `json:"defaultValue"`
}

// ScenarioConstant represents a scenario constant entry from GET/POST /rs/domic/scenario/{id}/constants
type ScenarioConstant struct {
	Name        string  `json:"name"`
	Value       string  `json:"value"`
	DisplayName *string `json:"displayName,omitempty"`
}

// ExecutionLog represents a log entry from GET /rs/domic/emailRequest/{id}/logs
type ExecutionLog struct {
	LogID   int64  `json:"logId"`
	RunID   int    `json:"runId"`
	Num     int    `json:"num"`
	Origin  string `json:"origin"`
	Level   string `json:"level"`
	Msg     string `json:"msg"`
	InsTime string `json:"insTime"`
}

// --- Templates ---

// NewTemplateDetail represents payload for PUT /domic/template
type NewTemplateDetail struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// TemplateDetailUpdate represents payload for POST /domic/template/{templateKey} and POST /domic/template/{templateKey}/validate
type TemplateDetailUpdate struct {
	Name             string                    `json:"name"`
	BodyHTML         string                    `json:"bodyHtml"`
	Description      string                    `json:"description,omitempty"`
	EmailParams      *EmailParams              `json:"email_params,omitempty"`
	Source           *SourceFile               `json:"source,omitempty"`
	AdditionalTables []TemplateAdditionalTable `json:"additional_tables"`
	Attachments      []TemplateAttachment      `json:"attachments"`
}

// TemplateDetailInformation represents detailed template information from GET/PUT/POST /domic/template
type TemplateDetailInformation struct {
	ID               *int64                    `json:"id,omitempty"`
	Version          *int32                    `json:"version,omitempty"`
	Name             string                    `json:"name"`
	Description      string                    `json:"description,omitempty"`
	EmailParams      *EmailParams              `json:"email_params,omitempty"`
	BodyHTML         string                    `json:"bodyHtml,omitempty"`
	Source           *SourceFile               `json:"source,omitempty"`
	AdditionalTables []TemplateAdditionalTable `json:"additional_tables,omitempty"`
	Attachments      []TemplateAttachment      `json:"attachments,omitempty"`
	Pictures         []TemplatePicture         `json:"pictures,omitempty"`
	Created          string                    `json:"created,omitempty"`
	CreatedBy        string                    `json:"createdBy,omitempty"`
	Changed          string                    `json:"changed,omitempty"`
	ChangedBy        string                    `json:"changedBy,omitempty"`
}

// ValidationResponse represents result of template validation from POST /domic/template/{templateKey}/validate
type ValidationResponse struct {
	Valid   bool   `json:"valid"`
	Message string `json:"message,omitempty"`
}

// EmailParams represents inline email parameters in template
type EmailParams struct {
	SendTo      string `json:"send_to,omitempty"`
	Subject     string `json:"subject,omitempty"`
	AddressName string `json:"addressName,omitempty"`
}

// SourceFile represents data source file bound to template
type SourceFile struct {
	URI             string           `json:"uri"`
	FileName        string           `json:"file_name"`
	Header          bool             `json:"header"`
	Type            string           `json:"type,omitempty"` // JSON, CSV, keyValue
	Separator       string           `json:"separator,omitempty"`
	CustomSeparator string           `json:"customSeparator,omitempty"`
	Delimiter       string           `json:"delimiter,omitempty"`
	CustomDelimiter string           `json:"customDelimiter,omitempty"`
	Columns         []TemplateColumn `json:"columns,omitempty"`
}

// TemplateAdditionalTable represents an auxiliary connected table for template
type TemplateAdditionalTable struct {
	URI               string           `json:"uri"`
	FileName          string           `json:"file_name"`
	Header            bool             `json:"header"`
	JoinColumnPrimary string           `json:"joinColumnPrimary,omitempty"`
	JoinColumnTable   string           `json:"joinColumnTable,omitempty"`
	Separator         string           `json:"separator,omitempty"`
	CustomSeparator   string           `json:"customSeparator,omitempty"`
	Delimiter         string           `json:"delimiter,omitempty"`
	CustomDelimiter   string           `json:"customDelimiter,omitempty"`
	Columns           []TemplateColumn `json:"columns,omitempty"`
}

// TemplateColumn represents a single column in template data source
type TemplateColumn struct {
	ColumnOrder        int32  `json:"column_order"`
	OriginalColumnName string `json:"original_column_name"`
	CustomColumnName   string `json:"custom_column_name,omitempty"`
	ColumnValue        string `json:"column_value,omitempty"`
	IsAttachment       bool   `json:"is_attachment,omitempty"`
}

// TemplateAttachment represents an attachment reference in template
type TemplateAttachment struct {
	URI string `json:"uri"`
}

// TemplatePicture represents an embedded picture in template
type TemplatePicture struct {
	PictureName string `json:"picture_name,omitempty"`
	Path        string `json:"path,omitempty"`
}

// TemplateListRequest represents request payload for POST /domic/templateListRequest
type TemplateListRequest struct {
	Start  int                    `json:"start"`
	Limit  int                    `json:"limit"`
	Sort   string                 `json:"sort,omitempty"`
	Order  string                 `json:"order,omitempty"` // ASC, DESC
	Filter *TemplateRequestFilter `json:"filter,omitempty"`
}

// TemplateRequestFilter represents filter options for TemplateListRequest
type TemplateRequestFilter struct {
	Name string `json:"name,omitempty"`
}

// TemplateListResponse represents response for POST/GET /domic/templateListRequest
type TemplateListResponse struct {
	Count int64           `json:"count"`
	Data  []TemplateEntry `json:"data"`
}

// TemplateEntry represents an entry in template list
type TemplateEntry struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Created     string `json:"created"`
	CreatedBy   string `json:"createdBy"`
	Changed     string `json:"changed,omitempty"`
	ChangedBy   string `json:"changedBy,omitempty"`
}

// DuplicateRequest represents payload for duplicating entities (templates, scripts)
type DuplicateRequest struct {
	Name string `json:"name"`
}

// DuplicateResponse represents response after duplicating an entity
type DuplicateResponse struct {
	NewID int64 `json:"newId"`
}

// --- Preview Models ---

// PreviewInfo represents rendered preview of an email request from GET /rs/domic/emailRequest/{id}/preview/{runId}
type PreviewInfo struct {
	Subject        string           `json:"subject,omitempty"`
	HTMLText       string           `json:"htmlText,omitempty"`
	PlainText      string           `json:"plainText,omitempty"`
	SMSText        string           `json:"smsText,omitempty"`
	AttachmentList []AttachmentInfo `json:"attachmentList,omitempty"`
}

// AttachmentInfo represents an attachment entry in preview
type AttachmentInfo struct {
	Filename string `json:"filename,omitempty"`
	MimeType string `json:"mimetype,omitempty"`
	Name     string `json:"name,omitempty"`
	Size     int64  `json:"size,omitempty"`
}

// IdRunid represents payload for POST /rs/domic/getPreviewHtmlText
type IdRunid struct {
	ID    int64 `json:"id"`
	Runid int64 `json:"runid"`
}

// ByteArrayResource represents base64 payload and MIME type
type ByteArrayResource struct {
	Data string `json:"data"`
	Mime string `json:"mime"`
}

// TemplateFileRequest represents payload for POST /rs/domic/templateFile/{templateKey}
type TemplateFileRequest struct {
	File    ByteArrayResource `json:"file"`
	Name    string            `json:"name"`
	Primary bool              `json:"primary"`
}

// TemplateFileResponse represents response from POST /rs/domic/templateFile/{templateKey}
type TemplateFileResponse struct {
	URI string `json:"uri"`
}

// TemplateFileAnalyzeRequest represents payload for POST /rs/domic/templateFile/{templateKey}/{uri}/analyze
type TemplateFileAnalyzeRequest struct {
	Columns         []TemplateColumn `json:"columns,omitempty"`
	CustomDelimiter string           `json:"customDelimiter,omitempty"`
	CustomSeparator string           `json:"customSeparator,omitempty"`
	Delimiter       string           `json:"delimiter,omitempty"` // DoubleQuote, SingleQuote, None, Custom
	Header          bool             `json:"header"`
	Separator       string           `json:"separator,omitempty"` // Comma, Semicolon, Tab, Space, Custom
	Type            string           `json:"type,omitempty"`      // CSV, JSON, keyValue
}

// TemplateFileAnalyzeResponse represents response from POST /rs/domic/templateFile/{templateKey}/{uri}/analyze
type TemplateFileAnalyzeResponse struct {
	Columns []TemplateColumn `json:"columns"`
}

// --- Blacklist Models ---

// BlacklistRequestFilter filters blacklist entries for POST /rs/domic/blacklistListRequest
type BlacklistRequestFilter struct {
	ScenarioID   *int32  `json:"scenarioId,omitempty"`
	Email        string  `json:"email,omitempty"`
	Blocked      *bool   `json:"blocked,omitempty"`
	Type         string  `json:"type,omitempty"` // GLOBAL, SCENARIO, ALL
	InsertedFrom *string `json:"insertedFrom,omitempty"`
	InsertedTo   *string `json:"insertedTo,omitempty"`
}

// BlacklistListRequest represents request payload for POST /rs/domic/blacklistListRequest
type BlacklistListRequest struct {
	Filter BlacklistRequestFilter `json:"filter"`
	Limit  int                    `json:"limit"`
	Start  int                    `json:"start"`
	Order  string                 `json:"order,omitempty"`
	Sort   string                 `json:"sort,omitempty"`
}

// BlacklistEntry represents an item in BlacklistListResponse
type BlacklistEntry struct {
	ID             int64   `json:"id"`
	Email          string  `json:"email"`
	Blocked        bool    `json:"blocked"`
	ScenarioID     *int32  `json:"scenarioId,omitempty"`
	ScenarioName   string  `json:"scenarioName,omitempty"`
	Reason         string  `json:"reason,omitempty"`
	Inserted       string  `json:"inserted"`
	Changed        string  `json:"changed,omitempty"`
	ChangedBy      string  `json:"changedBy,omitempty"`
	CriticalErrors int32   `json:"criticalErrors,omitempty"`
	TotalErrors    int32   `json:"totalErrors,omitempty"`
	TriggerTlID    *int64  `json:"triggerTlId,omitempty"`
}

// BlacklistListResponse represents response from POST /rs/domic/blacklistListRequest
type BlacklistListResponse struct {
	Count int64            `json:"count"`
	Data  []BlacklistEntry `json:"data"`
}

