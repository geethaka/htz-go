package hrobot

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Client is a minimal subset of the upstream hrobot client tailored for fetching server metadata.
type Client struct {
	baseURL    string
	username   string
	password   string
	httpClient *http.Client

	Server *ServerService
}

// NewClient constructs a client configured for basic authentication.
func NewClient(baseURL, username, password string) *Client {
	c := &Client{
		baseURL:  strings.TrimRight(baseURL, "/"),
		username: username,
		password: password,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
	c.Server = &ServerService{client: c}
	return c
}

func (c *Client) newRequest(ctx context.Context, method, path string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, nil)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(c.username, c.password)
	return req, nil
}

func (c *Client) do(req *http.Request, dest interface{}) error {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("hrobot: unexpected status %d", resp.StatusCode)
	}

	if dest == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(dest)
}

// ServerService provides access to server resources.
type ServerService struct {
	client *Client
}

// Server represents basic server metadata.
type Server struct {
	Number int    `json:"server_number"`
	Name   string `json:"name,omitempty"`
}

// Get returns details for a server.
func (s *ServerService) Get(ctx context.Context, serverNumber int) (*Server, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("/server/%d", serverNumber))
	if err != nil {
		return nil, err
	}

	var response struct {
		Server Server `json:"server"`
	}
	if err := s.client.do(req, &response); err != nil {
		return nil, err
	}
	return &response.Server, nil
}
