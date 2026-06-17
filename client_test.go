package wildduck

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUsersCreateSendsTokenAndJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s", r.Method)
		}
		if r.URL.Path != "/users" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if got := r.Header.Get("X-Access-Token"); got != "secret" {
			t.Fatalf("token = %q", got)
		}

		var body M
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["username"] != "alice" || body["password"] != "pw" {
			t.Fatalf("body = %#v", body)
		}

		_ = json.NewEncoder(w).Encode(M{"success": true, "id": "u1"})
	}))
	defer server.Close()

	client := New("secret", server.URL)
	resp, err := client.Users.Create(context.Background(), M{"username": "alice", "password": "pw"})
	if err != nil {
		t.Fatal(err)
	}
	if resp["id"] != "u1" {
		t.Fatalf("response = %#v", resp)
	}
}

func TestListBuildsQuery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/users/u1/mailboxes" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if r.URL.Query().Get("counters") != "true" || r.URL.Query().Get("limit") != "10" {
			t.Fatalf("query = %s", r.URL.RawQuery)
		}
		_ = json.NewEncoder(w).Encode(M{"success": true})
	}))
	defer server.Close()

	client := New("secret", server.URL+"/")
	if _, err := client.Mailboxes.List(context.Background(), "u1", M{"counters": true, "limit": 10}); err != nil {
		t.Fatal(err)
	}
}

func TestAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"bad"}`, http.StatusUnauthorized)
	}))
	defer server.Close()

	client := New("secret", server.URL)
	_, err := client.Users.List(context.Background(), nil)
	if err == nil {
		t.Fatal("expected error")
	}
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("error type = %T", err)
	}
	if apiErr.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d", apiErr.StatusCode)
	}
	if apiErr.Code != "bad" {
		t.Fatalf("code = %q", apiErr.Code)
	}
}

func TestAttachmentStreamDoesNotBufferSuccessBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/users/u1/mailboxes/m1/messages/42/attachments/a1" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if r.URL.Query().Get("sendAsString") != "true" {
			t.Fatalf("query = %s", r.URL.RawQuery)
		}
		_, _ = w.Write([]byte("attachment-body"))
	}))
	defer server.Close()

	client := New("secret", server.URL)
	body, err := client.Messages.AttachmentStream(context.Background(), "u1", "m1", 42, "a1", true)
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()

	data, err := io.ReadAll(body)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "attachment-body" {
		t.Fatalf("body = %q", data)
	}
}
