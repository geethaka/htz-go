package client

import (
	"context"
	"fmt"
	"net/http"

	hrobot "github.com/syself/hrobot-go"
)

// Wrapper combines the official hrobot client with custom endpoints implemented in this SDK.
type Wrapper struct {
	Robot  *RobotClient
	HRobot *hrobot.Client
}

// NewWrapper builds a new Wrapper instance configured with basic authentication.
func NewWrapper(baseURL, username, password string) *Wrapper {
	robotClient := NewRobotClient(baseURL, username, password)
	hrobotClient := hrobot.NewClient(baseURL, username, password)

	return &Wrapper{
		Robot:  robotClient,
		HRobot: hrobotClient,
	}
}

// GetServer returns server metadata using the upstream hrobot client.
func (w *Wrapper) GetServer(ctx context.Context, serverNumber int) (*hrobot.Server, error) {
	return w.HRobot.Server.Get(ctx, serverNumber)
}

// SetBootLinux configures a Linux installation environment for the server.
func (w *Wrapper) SetBootLinux(serverNumber int, req BootLinuxReq) error {
	path := fmt.Sprintf("/boot/%d/linux", serverNumber)
	return w.Robot.do(context.Background(), http.MethodPost, path, req, nil)
}

// EnableRescue activates the rescue system for the server.
func (w *Wrapper) EnableRescue(serverNumber int, os string, sshKeys []string) error {
	path := fmt.Sprintf("/server/%d/rescue", serverNumber)
	payload := rescueRequest{OS: os, AuthorizedKeys: sshKeys}
	return w.Robot.do(context.Background(), http.MethodPost, path, payload, nil)
}

// DisableRescue deactivates the rescue system for the server.
func (w *Wrapper) DisableRescue(serverNumber int) error {
	path := fmt.Sprintf("/server/%d/rescue", serverNumber)
	return w.Robot.do(context.Background(), http.MethodDelete, path, nil, nil)
}

// Reset triggers either a hard (hw) or soft reset for the server.
func (w *Wrapper) Reset(serverNumber int, hard bool) error {
	path := fmt.Sprintf("/server/%d/reset", serverNumber)
	mode := "soft"
	if hard {
		mode = "hw"
	}
	payload := resetRequest{Type: mode}
	return w.Robot.do(context.Background(), http.MethodPost, path, payload, nil)
}

// SetFirewall configures firewall rules for the given server IP.
func (w *Wrapper) SetFirewall(ip string, req FirewallReq) error {
	path := fmt.Sprintf("/firewall/%s", ip)
	return w.Robot.do(context.Background(), http.MethodPost, path, req, nil)
}
