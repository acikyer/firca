package protocol

// Message types sent by the extension.
const (
	TypePing          = "ping"
	TypeCreateRequest = "create_request"
	TypeListPins      = "list_pins"
	TypeRemovePin     = "remove_pin"
	TypeClearDone     = "clear_done"
	TypeListRules     = "list_rules"
	TypeSaveRule      = "save_rule"
	TypeDeleteRule    = "delete_rule"
	TypeStopRequest   = "stop_request"
	TypeFocusAgent    = "focus_agent"
	TypeListAgents    = "list_agents"
)

// Message types sent by the host.
const (
	TypePong           = "pong"
	TypeError          = "error"
	TypeRequestCreated = "request_created"
	TypePins           = "pins"
	TypePinRemoved     = "pin_removed"
	TypeDoneCleared    = "done_cleared"
	TypeRules          = "rules"
	TypeRuleSaved      = "rule_saved"
	TypeRuleDeleted    = "rule_deleted"
	TypeRequestStopped = "request_stopped"
	TypeAgentFocused   = "agent_focused"
	TypeAgents         = "agents"
)

// Error codes.
const (
	CodeInvalid  = "invalid"
	CodeTooLarge = "too_large"
	CodeServer   = "server"
	CodeNotFound = "not_found"

	CodeConnection      = "connection"
	CodeNoAgent         = "no_agent"
	CodeAgentNotFound   = "agent_not_found"
	CodeRemoteAgent     = "remote_agent"
	CodeAgentBlocked    = "agent_blocked"
	CodeAgentNotStarted = "agent_not_started"
)

// Status is the delivery state of a request.
type Status string

// Request states.
const (
	StatusPending     Status = "pending"
	StatusStarted     Status = "started"
	StatusDone        Status = "done"
	StatusUndelivered Status = "undelivered"
)

// Activity is the live sub-state of a started request, computed from Herdr and never stored.
type Activity string

// Live sub-states of a started request.
const (
	ActivityQueued  Activity = "queued"
	ActivityBlocked Activity = "blocked"
	ActivityWorking Activity = "working"
)

// Position locates the marked element on the page.
type Position struct {
	X                *float64 `json:"x"`
	Y                *float64 `json:"y"`
	Width            *float64 `json:"width"`
	Height           *float64 `json:"height"`
	VisibleX         *float64 `json:"visible_x"`
	VisibleY         *float64 `json:"visible_y"`
	RatioX           *float64 `json:"ratio_x"`
	RatioY           *float64 `json:"ratio_y"`
	PageWidth        *float64 `json:"page_width"`
	PageHeight       *float64 `json:"page_height"`
	ViewportWidth    *float64 `json:"viewport_width"`
	ViewportHeight   *float64 `json:"viewport_height"`
	DevicePixelRatio *float64 `json:"device_pixel_ratio"`
}

// Selector identifies a marked element.
type Selector struct {
	CSS       *string   `json:"css,omitempty"`
	XPath     string    `json:"xpath"`
	Text      *string   `json:"text,omitempty"`
	Tag       string    `json:"tag"`
	Name      string    `json:"name"`
	Path      []string  `json:"path"`
	Component *string   `json:"component,omitempty"`
	Source    *string   `json:"source,omitempty"`
	Position  *Position `json:"position"`
}

// Viewport describes the page viewport at marking time.
type Viewport struct {
	Width            *float64 `json:"width"`
	Height           *float64 `json:"height"`
	DevicePixelRatio *float64 `json:"device_pixel_ratio"`
	ScrollX          *float64 `json:"scroll_x"`
	ScrollY          *float64 `json:"scroll_y"`
}

// ExtraItem roles distinguish target elements from reference points.
const (
	RoleTarget    = "target"
	RoleReference = "reference"
)

// ExtraItem is an additional marked element with its own note and optional role.
type ExtraItem struct {
	Note     string   `json:"note,omitempty"`
	Role     string   `json:"role,omitempty"`
	URL      string   `json:"url,omitempty"`
	Selector Selector `json:"selector"`
}

// RequestMeta is the metadata of a request.
type RequestMeta struct {
	URL         string      `json:"url"`
	Title       string      `json:"title"`
	Note        string      `json:"note"`
	TargetAgent *string     `json:"target_agent,omitempty"`
	ExtraItems  []ExtraItem `json:"extra_items,omitempty"`
	Errors      []string    `json:"errors,omitempty"`
	Selector    Selector    `json:"selector"`
	Viewport    Viewport    `json:"viewport"`
}

// File is a base64-carried attachment of a request.
type File struct {
	Name string `json:"name"`
	Mime string `json:"mime"`
	Data []byte `json:"data"`
}

// CreateRequestPayload is the body of create_request.
type CreateRequestPayload struct {
	Meta        RequestMeta `json:"meta"`
	Screenshot  *File       `json:"screenshot"`
	Crop        *File       `json:"crop"`
	Attachments []File      `json:"attachments"`
}

// RequestCreatedPayload answers create_request.
type RequestCreatedPayload struct {
	ID       string  `json:"id"`
	Status   Status  `json:"status"`
	Agent    *string `json:"agent"`
	AgentApp *string `json:"agent_app"`
	Prompt   string  `json:"prompt,omitempty"`
}

// PageQuery selects the pins of one canonical page (clear_done).
type PageQuery struct {
	URL string `json:"url"`
}

// ListPinsQuery is the body of list_pins; Cursor continues a previous page.
type ListPinsQuery struct {
	URL    string `json:"url"`
	Cursor string `json:"cursor,omitempty"`
}

// Pin is the list entry of a marked element.
type Pin struct {
	ID         string      `json:"id"`
	Status     Status      `json:"status"`
	Activity   Activity    `json:"activity,omitempty"`
	Agent      *string     `json:"agent"`
	AgentApp   *string     `json:"agent_app"`
	Answer     *string     `json:"answer"`
	Selector   Selector    `json:"selector"`
	ExtraItems []ExtraItem `json:"extra_items,omitempty"`
	Note       string      `json:"note"`
	CreatedAt  int64       `json:"created_at"`
}

// Counts tallies the pins of a page by state; undelivered counts as pending.
type Counts struct {
	Pending int `json:"pending"`
	Started int `json:"started"`
	Done    int `json:"done"`
}

// PinsPayload answers list_pins; NextCursor is empty on the last page and Counts cover every page.
type PinsPayload struct {
	Pins       []Pin  `json:"pins"`
	Counts     Counts `json:"counts"`
	NextCursor string `json:"next_cursor"`
}

// IDPayload names one record (remove_pin, delete_rule).
type IDPayload struct {
	ID string `json:"id"`
}

// PinRemovedPayload answers remove_pin.
type PinRemovedPayload struct {
	ID      string `json:"id"`
	Removed bool   `json:"removed"`
}

// DoneClearedPayload answers clear_done.
type DoneClearedPayload struct {
	Cleared int `json:"cleared"`
}

// SiteRule maps a site pattern to an agent target.
type SiteRule struct {
	ID        string  `json:"id"`
	Pattern   string  `json:"pattern"`
	Agent     *string `json:"agent"`
	Space     *string `json:"space"`
	Folder    *string `json:"folder"`
	CreatedAt int64   `json:"created_at"`
}

// RuleInput is the body of save_rule.
type RuleInput struct {
	Pattern string `json:"pattern"`
	Agent   string `json:"agent,omitempty"`
	Space   string `json:"space,omitempty"`
	Folder  string `json:"folder,omitempty"`
}

// RulesPayload answers list_rules.
type RulesPayload struct {
	Rules []SiteRule `json:"rules"`
}

// RuleSavedPayload answers save_rule.
type RuleSavedPayload struct {
	Rule SiteRule `json:"rule"`
}

// RuleDeletedPayload answers delete_rule.
type RuleDeletedPayload struct {
	ID      string `json:"id"`
	Deleted bool   `json:"deleted"`
}

// Agent is a running coding agent terminal (legacy HerdrAjan).
type Agent struct {
	Address   string  `json:"address"`
	App       *string `json:"app"`
	Status    string  `json:"status"`
	Name      *string `json:"name"`
	Space     string  `json:"space"`
	SpaceName string  `json:"space_name"`
	Folder    string  `json:"folder"`
	Machine   *string `json:"machine"`
	Focused   bool    `json:"focused"`
	Local     bool    `json:"local"`
}

// AgentsPayload answers list_agents.
type AgentsPayload struct {
	Agents  []Agent `json:"agents"`
	Focused *string `json:"focused"`
}

// FocusPayload is the body of focus_agent.
type FocusPayload struct {
	Agent string `json:"agent"`
}

// AgentFocusedPayload answers focus_agent.
type AgentFocusedPayload struct {
	Focused bool `json:"focused"`
}

// RequestStoppedPayload answers stop_request.
type RequestStoppedPayload struct {
	ID      string `json:"id"`
	Stopped bool   `json:"stopped"`
	Status  Status `json:"status"`
}
