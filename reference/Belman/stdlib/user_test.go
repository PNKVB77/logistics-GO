package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateUser(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{"ok", `"name": "Vitalik"`, http.StatusOK},
		{"invalid json", `"name":"`, http.StatusBadRequest},
		{"invalid field ", `{"foo":"Vitalik"}`, http.StatusBadRequest},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(tc.body))
			rec := httptest.NewRecorder()

			createUser(rec, request)
			if rec.Code != tc.wantStatus {
				t.Fatalf("want %d, got %d", tc.wantStatus, rec.Code)
			}
			if tc.wantStatus == http.StatusCreated {
				var got User
				if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
					t.Fatalf("fail to decode json: %v", err)
				}
				if got.Name != "Vitalik" {
					t.Errorf("got %s, want Vitalik", got.Name)
				}
			}
		})
	}
}

func TestGetUser(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{"ok", `"id": "1"`, http.StatusOK},
		{"invalid json", `"id":"`, http.StatusBadRequest},
		{"invalid field ", `{"ID":"1"}`, http.StatusBadRequest},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/users/id", nil)
			rec := httptest.NewRecorder()

			getUser(rec, request)
			if rec.Code != tc.wantStatus {
				t.Fatalf("want %d, got %d", tc.wantStatus, rec.Code)
			}
			if tc.wantStatus == http.StatusOK {
				if err := json.NewDecoder(rec.Body).Decode(&User{}); err != nil {
					t.Fatalf("fail to decode json: %v", err)
				}

			}
		})

	}
}
