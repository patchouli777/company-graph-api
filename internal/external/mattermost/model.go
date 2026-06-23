package mattermost

type Context struct {
	Action string `json:"action"`
	UserID string `json:"user_id"`
	TeamID string `json:"team_id"`
}

// Integration defines the callback URL and payload for the interactive element.
type Integration struct {
	URL     string  `json:"url"`
	Context Context `json:"context"`
}

// Action represents an interactive element like a button or menu.
type Action struct {
	ID          string      `json:"id"`
	Type        string      `json:"type"`
	Name        string      `json:"name"`
	Style       string      `json:"style"`
	Tooltip     string      `json:"tooltip"`
	Integration Integration `json:"integration"`
}

// Attachment represents rich text formatting or message integrations.
type Attachment struct {
	Text    string   `json:"text"`
	Actions []Action `json:"actions"`
}

// MattermostMessage represents the top-level structure of your JSON payload.
type MattermostMessage struct {
	ChannelID   string       `json:"channel_id"`
	Channel     string       `json:"channel"`
	Message     string       `json:"message"`
	Attachments []Attachment `json:"attachments"`
}

type SelectOption struct {
	Text  string `json:"text"`
	Value string `json:"value"`
}

// DialogElement represents a single form element in the dialog
type DialogElement struct {
	DisplayName string         `json:"display_name"`
	Name        string         `json:"name"`
	Type        string         `json:"type"`
	Default     string         `json:"default,omitempty"`
	HelpText    string         `json:"help_text,omitempty"`
	Multiselect bool           `json:"multiselect,omitempty"`
	Optional    bool           `json:"optional"`
	Placeholder string         `json:"placeholder,omitempty"`
	Options     []SelectOption `json:"options"`
}

// Dialog represents the interactive dialog structure
type Dialog struct {
	CallbackID       string          `json:"callback_id"`
	Title            string          `json:"title"`
	IntroductionText string          `json:"introduction_text"`
	Elements         []DialogElement `json:"elements"`
	SubmitLabel      string          `json:"submit_label"`
	NotifyOnCancel   bool            `json:"notify_on_cancel"`
	State            string          `json:"state"`
}

// DialogOpenRequest is the request body for opening a dialog
type DialogOpenRequest struct {
	TriggerID string `json:"trigger_id"`
	URL       string `json:"url"`
	Dialog    Dialog `json:"dialog"`
}

// DialogSubmitRequest is what Mattermost sends when user submits the dialog
type DialogSubmitRequest struct {
	Type       string                 `json:"type"`
	CallbackID string                 `json:"callback_id"`
	State      string                 `json:"state"`
	UserID     string                 `json:"user_id"`
	ChannelID  string                 `json:"channel_id"`
	TeamID     string                 `json:"team_id"`
	Submission map[string]interface{} `json:"submission"`
	Cancelled  bool                   `json:"cancelled"`
}
