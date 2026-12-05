package main

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (transport transportFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

func TestRunListsModels(t *testing.T) {
	tests := []struct {
		name       string
		status     int
		body       string
		wantOutput string
		wantError  string
	}{
		{
			name:       "model IDs in API order",
			status:     http.StatusOK,
			body:       `{"object":"list","data":[{"id":"plamo-3.1-prime","object":"model"},{"id":"plamo-3.0-fin-beta"}]}`,
			wantOutput: "plamo-3.1-prime\nplamo-3.0-fin-beta\n",
		},
		{
			name:   "empty list",
			status: http.StatusOK,
			body:   `{"object":"list","data":[]}`,
		},
		{
			name:      "unauthorized",
			status:    http.StatusUnauthorized,
			body:      `{"error":{"message":"Unauthorized"}}`,
			wantError: "HTTP 401",
		},
		{
			name:      "missing model ID",
			status:    http.StatusOK,
			body:      `{"data":[{"id":"plamo-3.1-prime"},{}]}`,
			wantError: "ID が空",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			httpClient := &http.Client{Transport: transportFunc(func(request *http.Request) (*http.Response, error) {
				if request.Method != http.MethodGet || request.URL.String() != "https://api.platform.preferredai.jp/v1/models" {
					t.Fatalf("unexpected request: %s %s", request.Method, request.URL)
				}
				if authorization := request.Header.Get("Authorization"); authorization != "Bearer test-key" {
					t.Fatalf("unexpected authorization header: %q", authorization)
				}
				return &http.Response{
					StatusCode: test.status,
					Body:       io.NopCloser(strings.NewReader(test.body)),
				}, nil
			})}

			var output strings.Builder
			err := run(t.Context(), &output, "test-key", httpClient)
			if test.wantError == "" {
				if err != nil {
					t.Fatalf("run returned an unexpected error: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), test.wantError) {
				t.Fatalf("run error = %v, want it to contain %q", err, test.wantError)
			}
			if output.String() != test.wantOutput {
				t.Errorf("output = %q, want %q", output.String(), test.wantOutput)
			}
		})
	}
}

func TestRunRequiresAPIKey(t *testing.T) {
	httpClient := &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) {
		t.Fatal("sent an HTTP request without a key")
		return nil, nil
	})}
	var output strings.Builder
	err := run(t.Context(), &output, " ", httpClient)
	if err == nil || !strings.Contains(err.Error(), "PLAMO_API_KEY") {
		t.Fatalf("run error = %v, want it to contain PLAMO_API_KEY", err)
	}
	if output.Len() != 0 {
		t.Errorf("output = %q, want empty output", output.String())
	}
}
