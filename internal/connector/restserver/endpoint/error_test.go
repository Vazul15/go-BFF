package endpoint

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"bff/internal/model"

	"github.com/gin-gonic/gin"
)

func TestRespondError(t *testing.T) {
	for _, test := range []struct {
		name   string
		err    error
		status int
	}{
		{"wrapped deadline", fmt.Errorf("private: %w", context.DeadlineExceeded), http.StatusGatewayTimeout},
		{"wrapped upstream conflict", fmt.Errorf("private: %w", &model.UpstreamStatus{Code: 409}), http.StatusConflict},
		{"upstream internal error", &model.UpstreamStatus{Code: 500}, http.StatusBadGateway},
		{"transport error", errors.New("private transport details"), http.StatusBadGateway},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			request, _ := gin.CreateTestContext(response)
			RespondError(request, test.err)
			want := fmt.Sprintf(`{"message":%q}`, http.StatusText(test.status))
			if response.Code != test.status || response.Body.String() != want {
				t.Fatalf("got %d %s, want %d %s", response.Code, response.Body, test.status, want)
			}
		})
	}
}
