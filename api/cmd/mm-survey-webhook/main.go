package main

import (
	"fmt"
	"io"
	"log"
	"tr-api/internal/app"
	"tr-api/internal/external/mattermost"
)

func main() {
	// ctx := context.Background()

	cfg, err := app.GetConfig()
	if err != nil {
		log.Fatalf("failed to get config: %v", err)
	}

	// pool, err := postgres.Open(ctx, cfg.Postgres)
	// if err != nil {
	// 	log.Fatalf("failed to create pgxpool: %v", err)
	// }

	// q := queries.New(pool)
	// projectService := service.NewProjectService(q)
	// proj, err := projectService.GetWithEmployees(ctx, 1)
	// if err != nil {
	// 	log.Fatalf("failed to get project")
	// }

	// fmt.Println(proj)
	logger := app.NewLogger(cfg.Logger)
	mmClient, err := mattermost.NewClient(cfg.Mattermost, logger)
	if err != nil {
		log.Fatalf("failed to create mattermost client: %v\n", err)
	}

	mm := mattermost.MattermostMessage{
		ChannelID: "@vladbozh",
		Channel:   "@vladbozh",
		Message:   "123",
		Attachments: []mattermost.Attachment{
			{
				Text: "hii",
				Actions: []mattermost.Action{
					{
						ID:      "id1",
						Type:    "button",
						Name:    "edit projects",
						Style:   "primary",
						Tooltip: "click to edit",
						Integration: mattermost.Integration{
							URL: "https://lushness-scrunch-unmatched.ngrok-free.dev/api/mm/dialog",
							Context: mattermost.Context{
								Action: "Action1",
								UserID: "UserID1",
								TeamID: "TeamID1",
							},
						},
					},
				},
			},
		},
	}
	resp, err := mmClient.SendSurvey(cfg.Mattermost.Webhook, mm)
	if err != nil {
		log.Fatalf("failed to send survey: %v\n", err)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("failed to read SendSurvey response's body: %v\n", err)
	}
	defer resp.Body.Close()

	fmt.Printf("Status Code: %d\n", resp.StatusCode)
	fmt.Printf("Response Body: %s\n", string(body))
}
