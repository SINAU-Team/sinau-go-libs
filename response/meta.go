package response

import (
	"time"

	reqctx "github.com/SINAU-Team/sinau/libs/context"
	"github.com/gin-gonic/gin"
)

// Meta contains request metadata for tracing and debugging.
type Meta struct {
	CorrelationID string `json:"correlationId"`
	TraceID       string `json:"traceId"`
	RequestID     string `json:"requestId"`
	Timestamp     string `json:"timestamp"`
	Path          string `json:"path"`
	Method        string `json:"method"`
	Latency       string `json:"latency,omitempty"`
	Version       string `json:"version,omitempty"`
}

// NewMeta creates Meta from gin.Context.
func NewMeta(c *gin.Context) *Meta {
	rc := reqctx.FromGin(c)

	meta := &Meta{
		CorrelationID: rc.CorrelationID,
		TraceID:       rc.TraceID,
		RequestID:     rc.RequestID,
		Timestamp:     time.Now().Local().Format(time.RFC3339),
		Path:          rc.Path,
		Method:        rc.Method,
	}

	if !rc.StartTime.IsZero() {
		meta.Latency = rc.Latency().String()
	}

	meta.Version = "v1.0.0"

	return meta
}
