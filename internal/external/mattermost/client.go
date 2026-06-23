package mattermost

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
	log        *slog.Logger
}

type MattermostConfig struct {
	Webhook string `env:"MATTERMOST_WEBHOOK"`
	Token   string `env:"MATTERMOST_TOKEN"`
	Url     string `env:"MATTERMOST_URL" env-default:"https://mattermost.it-all-stars.com"`
}

func NewClient(cfg MattermostConfig, log *slog.Logger) (*Client, error) {
	if cfg.Url == "" {
		return nil, ErrEmptyURL
	}

	if cfg.Token == "" {
		return nil, ErrEmptyToken
	}

	baseURL := strings.TrimSuffix(cfg.Url, "/")

	return &Client{
		baseURL: baseURL,
		token:   cfg.Token,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 20,
				IdleConnTimeout:     90 * time.Second,
			},
		},
		log: log,
	}, nil
}

func (c *Client) SendSurvey(webhookUrl string, msg MattermostMessage) (*http.Response, error) {
	payloadBytes, err := json.Marshal(msg)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", c.baseURL+webhookUrl, bytes.NewBuffer(payloadBytes))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (c *Client) OpenDialog(triggerId string, dialog Dialog) (*http.Response, error) {
	reqBody := DialogOpenRequest{
		TriggerID: triggerId,
		URL:       "https://lushness-scrunch-unmatched.ngrok-free.dev/api/mm/dialog/submit",
		Dialog:    dialog,
	}

	payloadBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	fmt.Println(string(payloadBytes))

	apiURL := c.baseURL + "/api/v4/actions/dialogs/open"
	req, err := http.NewRequest("POST", apiURL, bytes.NewReader(payloadBytes))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (c *Client) doRequest(ctx context.Context, method, endpoint string, body any, responseData any) error {
	url := fmt.Sprintf("%s%s", c.baseURL, endpoint)

	var bodyReader io.Reader
	if body != nil {
		jsonBytes, err := json.Marshal(body)
		if err != nil {
			c.log.ErrorContext(ctx, "failed to marshal request body",
				slog.String("endpoint", endpoint),
				slog.Any("error", err),
			)
			return fmt.Errorf("marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(jsonBytes)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return fmt.Errorf("create HTTP request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.log.ErrorContext(ctx, "HTTP request execution failed",
			slog.String("method", method),
			slog.String("url", url),
			slog.Any("error", err),
		)
		return fmt.Errorf("execute HTTP request: %w", err)
	}
	defer resp.Body.Close()

	// Handle unsuccessful status codes
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBytes, _ := io.ReadAll(resp.Body) // Read raw error message from Mattermost
		c.log.ErrorContext(ctx, "api returned non-success status code",
			slog.Int("status_code", resp.StatusCode),
			slog.String("method", method),
			slog.String("endpoint", endpoint),
			slog.String("response_raw", string(respBytes)),
		)
		return fmt.Errorf("api status code %d: %s", resp.StatusCode, string(respBytes))
	}

	// Decode target payload if a response reference object was requested
	if responseData != nil {
		if err := json.NewDecoder(resp.Body).Decode(responseData); err != nil {
			c.log.ErrorContext(ctx, "failed to decode json response payload",
				slog.String("endpoint", endpoint),
				slog.Any("error", err),
			)
			return fmt.Errorf("decode response json: %w", err)
		}
	}

	return nil
}
