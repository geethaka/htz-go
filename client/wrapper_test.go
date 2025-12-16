package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSetBootLinux(t *testing.T) {
	var received BootLinuxReq
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST got %s", r.Method)
		}
		if r.URL.Path != "/boot/123/linux" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Fatalf("decode: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	wrapper := NewWrapper(srv.URL, "user", "pass")
	req := BootLinuxReq{Distro: "ubuntu", Arch: "amd64", Lang: "en", Parameters: "", AuthorizedKeys: []string{"key1"}}
	if err := wrapper.SetBootLinux(123, req); err != nil {
		t.Fatalf("SetBootLinux error: %v", err)
	}

	if received.Distro != "ubuntu" || received.Arch != "amd64" || received.AuthorizedKeys[0] != "key1" {
		t.Fatalf("unexpected payload: %+v", received)
	}
}

func TestRescueEndpoints(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		switch calls {
		case 1:
			if r.Method != http.MethodPost {
				t.Fatalf("expected POST got %s", r.Method)
			}
			if r.URL.Path != "/server/5/rescue" {
				t.Fatalf("unexpected path %s", r.URL.Path)
			}
			var payload rescueRequest
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if payload.OS != "linux" || len(payload.AuthorizedKeys) != 2 {
				t.Fatalf("unexpected payload %+v", payload)
			}
		case 2:
			if r.Method != http.MethodDelete {
				t.Fatalf("expected DELETE got %s", r.Method)
			}
			if r.URL.Path != "/server/5/rescue" {
				t.Fatalf("unexpected path %s", r.URL.Path)
			}
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	wrapper := NewWrapper(srv.URL, "user", "pass")
	if err := wrapper.EnableRescue(5, "linux", []string{"k1", "k2"}); err != nil {
		t.Fatalf("EnableRescue error: %v", err)
	}
	if err := wrapper.DisableRescue(5); err != nil {
		t.Fatalf("DisableRescue error: %v", err)
	}
}

func TestReset(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST got %s", r.Method)
		}
		if r.URL.Path != "/server/99/reset" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		var payload resetRequest
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if payload.Type != "hw" {
			t.Fatalf("expected hw got %s", payload.Type)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	wrapper := NewWrapper(srv.URL, "user", "pass")
	if err := wrapper.Reset(99, true); err != nil {
		t.Fatalf("Reset error: %v", err)
	}
}

func TestSetFirewall(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST got %s", r.Method)
		}
		if r.URL.Path != "/firewall/1.2.3.4" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		var payload FirewallReq
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if payload.ServerIP != "1.2.3.4" || len(payload.Rules) != 1 || payload.Rules[0].Name != "allow-ssh" {
			t.Fatalf("unexpected payload %+v", payload)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	wrapper := NewWrapper(srv.URL, "user", "pass")
	req := FirewallReq{ServerIP: "1.2.3.4", WhitelistHOS: true, Rules: []FirewallRule{{Name: "allow-ssh", Proto: "tcp", Port: "22"}}}
	if err := wrapper.SetFirewall("1.2.3.4", req); err != nil {
		t.Fatalf("SetFirewall error: %v", err)
	}
}

func TestGetServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("expected GET got %s", r.Method)
		}
		if r.URL.Path != "/server/11" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"server": map[string]interface{}{
				"server_number": 11,
				"name":          "demo",
			},
		})
	}))
	defer srv.Close()

	wrapper := NewWrapper(srv.URL, "user", "pass")
	srvMeta, err := wrapper.GetServer(context.Background(), 11)
	if err != nil {
		t.Fatalf("GetServer error: %v", err)
	}
	if srvMeta.Number != 11 || srvMeta.Name != "demo" {
		t.Fatalf("unexpected server %+v", srvMeta)
	}
}

func TestRetryLogic(t *testing.T) {
	attempts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 2 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		var payload BootLinuxReq
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &payload)
		if payload.Distro != "debian" {
			t.Fatalf("payload lost across retries: %+v", payload)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	wrapper := NewWrapper(srv.URL, "user", "pass")
	req := BootLinuxReq{Distro: "debian"}
	if err := wrapper.SetBootLinux(1, req); err != nil {
		t.Fatalf("expected retry success got %v", err)
	}
	if attempts < 2 {
		t.Fatalf("expected retries to occur")
	}
}
