package mm

type Context struct {
	Action string `json:"action"`
	TeamID string `json:"team_id"`
	UserID string `json:"user_id"`
}

type DialogPostRequest struct {
	UserID      string  `json:"user_id"`
	UserName    string  `json:"user_name"`
	ChannelID   string  `json:"channel_id"`
	ChannelName string  `json:"channel_name"`
	TeamID      string  `json:"team_id"`
	TeamDomain  string  `json:"team_domain"`
	PostID      string  `json:"post_id"`
	TriggerID   string  `json:"trigger_id"`
	Type        string  `json:"type"`
	DataSource  string  `json:"data_source"`
	Context     Context `json:"context"`
}
