package service

import (
	"strconv"
	"tr-api/internal/external/mattermost"
)

type Survey struct {
	Channel     string             `json:"channel"`
	Text        string             `json:"text"`
	Attachments []SurveyAttachment `json:"attachments"`
}

type SurveyAttachment struct {
	Text    string         `json:"text"`
	Actions []SurveyAction `json:"actions"`
}

type SurveyAction struct {
	Name        string      `json:"name"`
	Integration Integration `json:"integration"`
}

type Integration struct {
	URL     string                 `json:"url"`
	Context map[string]interface{} `json:"context"`
}

type SurveyService struct{}

func NewSurveyService() *SurveyService {
	return &SurveyService{}
}

func (ss *SurveyService) Build(mmEmployeeId string) mattermost.Dialog {
	leads := []struct {
		Id   int
		Name string
	}{
		{Id: 1, Name: "lead1"},
		{Id: 2, Name: "lead2"},
		{Id: 3, Name: "lead3"},
	}
	leadsOptions := make([]mattermost.SelectOption, len(leads))
	for i, l := range leads {
		leadsOptions[i] = mattermost.SelectOption{
			Text:  l.Name,
			Value: strconv.Itoa(l.Id),
		}
	}

	teams := []struct {
		Id   int
		Name string
	}{
		{Id: 1, Name: "team1"},
		{Id: 2, Name: "team2"},
		{Id: 3, Name: "team3"},
	}
	teamsOptions := make([]mattermost.SelectOption, len(teams))
	for i, l := range teams {
		teamsOptions[i] = mattermost.SelectOption{
			Text:  l.Name,
			Value: strconv.Itoa(l.Id),
		}
	}

	projects := []struct {
		Id   int
		Name string
	}{
		{Id: 1, Name: "project1"},
		{Id: 2, Name: "project2"},
		{Id: 3, Name: "project3"},
	}
	projectsOptions := make([]mattermost.SelectOption, len(projects))
	for i, l := range projects {
		projectsOptions[i] = mattermost.SelectOption{
			Text:  l.Name,
			Value: strconv.Itoa(l.Id),
		}
	}

	accounts := []struct {
		Id   int
		Name string
	}{
		{Id: 1, Name: "account1"},
		{Id: 2, Name: "account2"},
		{Id: 3, Name: "account3"},
	}
	accountsOptions := make([]mattermost.SelectOption, len(accounts))
	for i, l := range accounts {
		accountsOptions[i] = mattermost.SelectOption{
			Text:  l.Name,
			Value: strconv.Itoa(l.Id),
		}
	}

	subordinates := []struct {
		Id   int
		Name string
	}{
		{Id: 1, Name: "subordinate1"},
		{Id: 2, Name: "subordinate2"},
		{Id: 3, Name: "subordinate3"},
	}
	subordinatesOptions := make([]mattermost.SelectOption, len(subordinates))
	for i, l := range subordinates {
		subordinatesOptions[i] = mattermost.SelectOption{
			Text:  l.Name,
			Value: strconv.Itoa(l.Id),
		}
	}

	elements := []mattermost.DialogElement{
		{
			DisplayName: "Руководитель",
			Name:        "lead",
			Type:        "select",
			Optional:    false,
			Options:     leadsOptions,
		},
		{
			DisplayName: "Команда",
			Name:        "team",
			Type:        "select",
			Optional:    false,
			Options:     teamsOptions,
		},
		{
			DisplayName: "Проект",
			Name:        "project",
			Type:        "select",
			Optional:    false,
			Options:     projectsOptions,
		},
		{
			DisplayName: "Аккаунт менеджер",
			Name:        "account_manager",
			Type:        "select",
			Optional:    false,
			Options:     accountsOptions,
		},
		{
			DisplayName: "Подчиненные",
			Name:        "subordinates",
			Type:        "select",
			Multiselect: true,
			Optional:    false,
			Options:     subordinatesOptions,
			Default:     "1,2",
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
