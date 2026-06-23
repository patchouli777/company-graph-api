package mm

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"tr-api/internal/external/mattermost"
	h "tr-api/internal/transport/http"
)

type SurveyService interface {
	Build(mmEmployeeId string) mattermost.Dialog
}

func NewDialogHandler(mmClient *mattermost.Client, surveyService SurveyService) *DialogHandler {
	return &DialogHandler{
		mmClient:      mmClient,
		surveyService: surveyService,
	}
}

type DialogHandler struct {
	surveyService SurveyService
	mmClient      *mattermost.Client
}

func (dh *DialogHandler) Post(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var p DialogPostRequest
	err := json.NewDecoder(r.Body).Decode(&p)
	if err != nil {
		h.WriteError(ctx, w, err, http.StatusBadRequest, err.Error())
		return
	}
	defer r.Body.Close()

	dialog := dh.surveyService.Build(p.UserID)

	resp, err := dh.mmClient.OpenDialog(p.TriggerID, dialog)
	if err != nil {
		h.WriteError(ctx, w, err, http.StatusInternalServerError, err.Error())
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		h.WriteError(ctx, w, err, http.StatusInternalServerError, err.Error())
		return
	}
	fmt.Println(string(body))

	h.WriteResponse(ctx, w, http.StatusOK, nil)
}

func (dh *DialogHandler) SubmitPost(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req mattermost.DialogSubmitRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		h.WriteError(ctx, w, err, http.StatusBadRequest, err.Error())
		return
	}
	defer r.Body.Close()

	fmt.Printf("Received dialog submission from user: %s\n", req.UserID)
	fmt.Printf("Submission data: %+v\n", req.Submission)

	// Extract the submitted values
	mobileStartedAt := req.Submission["mobile_started_at"]
	mobileEndedAt := req.Submission["mobile_ended_at"]
	apiStartedAt := req.Submission["api_started_at"]
	apiEndedAt := req.Submission["api_ended_at"]
	cloudStartedAt := req.Submission["cloud_started_at"]
	cloudEndedAt := req.Submission["cloud_ended_at"]
	confirm := req.Submission["confirm"]

	fmt.Printf("Values received:\n")
	fmt.Printf("  mobile_started_at: %v\n", mobileStartedAt)
	fmt.Printf("  mobile_ended_at: %v\n", mobileEndedAt)
	fmt.Printf("  api_started_at: %v\n", apiStartedAt)
	fmt.Printf("  api_ended_at: %v\n", apiEndedAt)
	fmt.Printf("  cloud_started_at: %v\n", cloudStartedAt)
	fmt.Printf("  cloud_ended_at: %v\n", cloudEndedAt)
	fmt.Printf("  confirm: %v\n", confirm)

	// TODO: Validate and save to database here
	// Example: update your t_project table with these values

	// Respond with success
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"submitted"}`))
}

func (dh *DialogHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	h.WriteError(ctx, w, h.ErrNotImplemented, http.StatusBadRequest, h.ErrNotImplemented.Error())
}
