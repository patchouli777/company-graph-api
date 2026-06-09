package service

import "tr-api/internal/domain"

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

func (ss *SurveyService) GetProjectSurvey(proj *domain.ProjectWithEmployees) Survey {
	attachments := []SurveyAttachment{}

	// for _, e := range proj.Employees {
	// 	var attachment SurveyAttachment

	// 	attachments = append(attachments, attachment)
	// }

	// {
	// 	Text: "Ты работаешь на проекте project_name",
	// 	Actions: []SurveyAction{
	// 		{
	// 			Name: "Да",
	// 			Integration: Integration{
	// 				URL:     "",
	// 				Context: map[string]any{},
	// 			},
	// 		},
	// 		{
	// 			Name: "Нет",
	// 			Integration: Integration{
	// 				URL:     "",
	// 				Context: map[string]any{},
	// 			},
	// 		},
	// 	},
	// },
	// {
	// 	Text: "В команде",
	// 	Actions: []SurveyAction{
	// 		{
	// 			Name: "Альфа",
	// 			Integration: Integration{
	// 				URL:     "",
	// 				Context: map[string]any{},
	// 			},
	// 		},
	// 		{
	// 			Name: "Бета",
	// 			Integration: Integration{
	// 				URL:     "",
	// 				Context: map[string]any{},
	// 			},
	// 		},
	// 	},
	// },

	return Survey{
		Channel:     "@vladbozh",
		Text:        proj.Name,
		Attachments: attachments,
	}
}
