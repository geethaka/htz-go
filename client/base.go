package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// RobotClient handles low-level HTTP communication with the Hetzner Robot API.
type RobotClient struct {
	baseURL    string
	username   string
	password   string
	httpClient *http.Client
	maxRetries int
	backoff    time.Duration
}

// NewRobotClient constructs a RobotClient with sane defaults.
func NewRobotClient(baseURL, username, password string) *RobotClient {
	return &RobotClient{
		baseURL:  strings.TrimRight(baseURL, "/"),
		username: username,
		password: password,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		maxRetries: 3,
		backoff:    500 * time.Millisecond,
	}
}

// do performs an HTTP request with JSON encoding/decoding and retry logic for
// 429 and 5xx responses.
func (c *RobotClient) do(ctx context.Context, method, path string, payload interface{}, dest interface{}) error {
	if c == nil {
		return errors.New("nil client")
	}

	var body io.Reader
	if payload != nil {
		buf := new(bytes.Buffer)
		if err := json.NewEncoder(buf).Encode(payload); err != nil {
			return fmt.Errorf("encode payload: %w", err)
		}
		body = buf
	}

	url := c.baseURL + path
	var lastErr error

	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		req, err := http.NewRequestWithContext(ctx, method, url, body)
		if err != nil {
			return fmt.Errorf("build request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.SetBasicAuth(c.username, c.password)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("http do: %w", err)
		} else {
			lastErr = c.handleResponse(resp, dest)
			resp.Body.Close()
			if lastErr == nil {
				return nil
			}

			var apiErr *APIError
			if errors.As(lastErr, &apiErr) {
				if apiErr.StatusCode != http.StatusTooManyRequests && (apiErr.StatusCode < 500 || apiErr.StatusCode >= 600) {
					return lastErr
				}
			}
		}

		if attempt < c.maxRetries {
			time.Sleep(c.backoff * time.Duration(attempt+1))
			// reset reader for retries if payload present
			if payload != nil {
				buf := new(bytes.Buffer)
				_ = json.NewEncoder(buf).Encode(payload)
				body = buf
			}
		}
	}

	return lastErr
}

func (c *RobotClient) handleResponse(resp *http.Response, dest interface{}) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if dest == nil {
			return nil
		}
		return json.NewDecoder(resp.Body).Decode(dest)
	}

	raw, _ := io.ReadAll(resp.Body)
	return &APIError{
		StatusCode: resp.StatusCode,
		Message:    http.StatusText(resp.StatusCode),
		Body:       string(raw),
	}
}
