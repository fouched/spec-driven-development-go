package dispatcher

import (
	"context"
	"log/slog"
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

type spyHandler struct {
	called bool
	code   int
}

func (s *spyHandler) Handle(_ context.Context, _ RouteContext) (events.APIGatewayV2HTTPResponse, error) {
	s.called = true
	return events.APIGatewayV2HTTPResponse{StatusCode: s.code, Headers: map[string]string{"Content-Type": "application/json"}}, nil
}

func TestDispatcherRoutes(t *testing.T) {
	createH := &spyHandler{code: 201}
	getH := &spyHandler{code: 200}
	updateH := &spyHandler{code: 200}
	deleteH := &spyHandler{code: 204}
	d := New(slog.Default(), createH, getH, updateH, deleteH)

	tests := []struct {
		name       string
		method     string
		path       string
		expectCode int
		assertCall func()
	}{
		{"create", http.MethodPost, "/users", 201, func() {
			if !createH.called {
				t.Fatal("create handler not called")
			}
		}},
		{"get", http.MethodGet, "/users/550e8400-e29b-41d4-a716-446655440000", 200, func() {
			if !getH.called {
				t.Fatal("get handler not called")
			}
		}},
		{"update", http.MethodPatch, "/users/550e8400-e29b-41d4-a716-446655440000", 200, func() {
			if !updateH.called {
				t.Fatal("update handler not called")
			}
		}},
		{"delete", http.MethodDelete, "/users/550e8400-e29b-41d4-a716-446655440000", 204, func() {
			if !deleteH.called {
				t.Fatal("delete handler not called")
			}
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			createH.called, getH.called, updateH.called, deleteH.called = false, false, false, false
			resp, err := d.Handle(context.Background(), events.APIGatewayV2HTTPRequest{
				RawPath: tt.path,
				RequestContext: events.APIGatewayV2HTTPRequestContext{
					RequestID: "req-1",
					HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{
						Method: tt.method,
						Path:   tt.path,
					},
				},
			})
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if resp.StatusCode != tt.expectCode {
				t.Fatalf("expected %d got %d", tt.expectCode, resp.StatusCode)
			}
			tt.assertCall()
		})
	}
}
