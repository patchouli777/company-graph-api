package mm

import "tr-api/internal/external/mattermost"

func createEditDialog() mattermost.Dialog {
	elements := []mattermost.DialogElement{
		{
			DisplayName: "less than 24",
			Name:        "mobilestartedat",
			Type:        "textarea",
			Default:     "2025-03-01T09:00:00+02:00",
			Optional:    false,
		},
		{
			DisplayName: "less than 24",
			Name:        "mobileendedat",
			Type:        "textarea",
			Default:     "",
			Optional:    true,
		},
		{
			DisplayName: "less than 24",
			Name:        "confirm",
			Type:        "bool",
			Optional:    false,
		},
	}

	return mattermost.Dialog{
		CallbackID:       "editongoingprojects",
		Title:            "Edit Your Projects",
		IntroductionText: "Update project dates and status. Changes will be saved to the database.",
		Elements:         elements,
		SubmitLabel:      "Save Changes",
		NotifyOnCancel:   false,
		State:            "usereditsession123",
	}
}
