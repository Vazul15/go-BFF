// Package endpoint provides shared HTTP error responses for BFF handlers.
package endpoint

import (
	"context"
	"errors"
	"net/http"

	"bff/internal/model"

	"github.com/gin-gonic/gin"
)

func RespondError(request *gin.Context, err error) {
	status := http.StatusBadGateway
	var upstream *model.UpstreamStatus
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		status = http.StatusGatewayTimeout
	case errors.As(err, &upstream) && upstream.Code >= 400 && upstream.Code < 500:
		status = upstream.Code
	}
	request.JSON(status, gin.H{"message": http.StatusText(status)})
}

func BadRequest(request *gin.Context, message string) {
	request.JSON(http.StatusBadRequest, gin.H{"message": message})
}
