package plamoapi_test

import (
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/yoshikyoto/plamo-ai/src/internal/chat/plamoapi"
	"github.com/yoshikyoto/plamo-ai/src/internal/chat/service"
)

// transportFunc はテスト用の関数を http.RoundTripper として使うための型です。
type transportFunc func(*http.Request) (*http.Response, error)

// RoundTrip はテストで指定した関数にリクエストを渡します。
func (transport transportFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

// TestListModels は認証付きリクエストと、正常・異常応答の処理を検証します。
func TestListModels(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
		wantModels []service.Model
		wantError  string
	}{
		{
			name:       "models in API order",
			statusCode: http.StatusOK,
			body:       `{"object":"list","data":[{"id":"older","created":1732978800},{"id":"newer","created":1764921600}]}`,
			wantModels: []service.Model{
				{ID: "older", Created: new(int64(1732978800))},
				{ID: "newer", Created: new(int64(1764921600))},
			},
		},
		{
			name:       "distinguishes missing timestamp from zero",
			statusCode: http.StatusOK,
			body:       `{"data":[{"id":"missing"},{"id":"epoch","created":0}]}`,
			wantModels: []service.Model{
				{ID: "missing"},
				{ID: "epoch", Created: new(int64)},
			},
		},
		{
			name:       "empty list",
			statusCode: http.StatusOK,
			body:       `{"data":[]}`,
			wantModels: []service.Model{},
		},
		{
			name:       "unauthorized",
			statusCode: http.StatusUnauthorized,
			body:       `{"error":{"message":"Unauthorized"}}`,
			wantError:  "HTTP 401",
		},
		{
			name:       "missing list",
			statusCode: http.StatusOK,
			body:       `{"object":"list"}`,
			wantError:  "モデル一覧がありません",
		},
		{
			name:       "missing model ID",
			statusCode: http.StatusOK,
			body:       `{"data":[{"created":1732978800}]}`,
			wantError:  "ID が空",
		},
		{
			name:       "invalid timestamp",
			statusCode: http.StatusOK,
			body:       `{"data":[{"id":"model","created":"unknown"}]}`,
			wantError:  "応答を読み込めませんでした",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			httpClient := &http.Client{Transport: transportFunc(func(request *http.Request) (*http.Response, error) {
				if request.Method != http.MethodGet || request.URL.String() != "https://api.platform.preferredai.jp/v1/models" {
					t.Fatalf("unexpected request: %s %s", request.Method, request.URL)
				}
				if authorization := request.Header.Get("Authorization"); authorization != "Bearer test-key" {
					t.Errorf("Authorization = %q, want Bearer test-key", authorization)
				}
				return &http.Response{
					StatusCode: test.statusCode,
					Body:       io.NopCloser(strings.NewReader(test.body)),
				}, nil
			})}
			modelService := service.New(plamoapi.NewClient(httpClient, "test-key"))

			models, err := modelService.ListModels(t.Context())
			if test.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantError) {
					t.Errorf("ListModels error = %v, want it to contain %q", err, test.wantError)
				}
			} else if err != nil {
				t.Fatalf("ListModels returned an unexpected error: %v", err)
			}
			if !reflect.DeepEqual(models, test.wantModels) {
				t.Errorf("ListModels returned %#v, want %#v", models, test.wantModels)
			}
		})
	}
}

// TestListModelsTransportError は通信エラーの原因を呼び出し元で判別できることを検証します。
func TestListModelsTransportError(t *testing.T) {
	transportError := errors.New("connection refused")
	httpClient := &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) {
		return nil, transportError
	})}
	modelService := service.New(plamoapi.NewClient(httpClient, "test-key"))

	models, err := modelService.ListModels(t.Context())
	if !errors.Is(err, transportError) {
		t.Errorf("ListModels error = %v, want it to wrap %v", err, transportError)
	}
	if models != nil {
		t.Errorf("ListModels returned %#v, want nil", models)
	}
}
