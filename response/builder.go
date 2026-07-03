package response

import (
	"net/http"

	"github.com/SINAU-Team/sinau/libs/apperr"
	"github.com/SINAU-Team/sinau/libs/rc"
	"github.com/gin-gonic/gin"
)

// Builder constructs standard API responses.
type Builder struct {
	response   Response
	ctx        *gin.Context
	httpStatus int
}

// New creates a new response builder.
func New(c *gin.Context) *Builder {
	return &Builder{
		ctx:        c,
		httpStatus: http.StatusOK,
	}
}

func (b *Builder) withMeta() *Builder {
	if b.ctx != nil {
		b.response.Meta = NewMeta(b.ctx)
	}
	return b
}

// WithData sets the response data payload.
func (b *Builder) WithData(data interface{}) *Builder {
	b.response.Data = data
	return b
}

// Message sets a custom success or error message.
func (b *Builder) Message(msg string) *Builder {
	b.response.Message = msg
	return b
}

// OK sends a success response.
func (b *Builder) OK() {
	b.sendSuccess(http.StatusOK)
}

// Created sends a 201 success response.
func (b *Builder) Created() {
	b.sendSuccess(http.StatusCreated)
}

func (b *Builder) sendSuccess(httpStatus int) {
	def := rc.Lookup(rc.CodeSuccess)
	b.response.Code = rc.CodeSuccess
	b.response.Error = ""
	if b.response.Message == "" {
		b.response.Message = def.Message
	}
	b.httpStatus = httpStatus
	b.withMeta().json()
}

// BuildError sends an AppError response.
func (b *Builder) BuildError(ae *apperr.AppError) {
	def := rc.Lookup(ae.Code)
	b.response.Code = ae.Code
	b.response.Message = resolveMessage(ae, def.Message)
	b.response.Data = nil

	if ae.Err != nil {
		b.response.Error = ae.Err.Error()
	} else {
		b.response.Error = ae.Code
	}

	b.httpStatus = ae.HttpStatus
	if b.httpStatus == 0 {
		b.httpStatus = def.HTTPStatus
	}
	if b.httpStatus == 0 {
		b.httpStatus = http.StatusInternalServerError
	}

	b.withMeta().jsonAbort()
}

// Error sends a generic error response.
func (b *Builder) Error(err error) {
	def := rc.Lookup(rc.CodeInternalError)
	b.response.Code = rc.CodeInternalError
	if b.response.Message == "" {
		b.response.Message = def.Message
	}
	b.response.Data = nil
	if err != nil {
		b.response.Error = err.Error()
	}
	b.httpStatus = def.HTTPStatus
	b.withMeta().jsonAbort()
}

func resolveMessage(ae *apperr.AppError, registryMessage string) string {
	if ae.Message != "" {
		return ae.Message
	}
	if registryMessage != "" && registryMessage != ae.Code {
		return registryMessage
	}
	return ae.Code
}

func (b *Builder) json() {
	b.ctx.JSON(b.httpStatus, b.response)
}

func (b *Builder) jsonAbort() {
	b.ctx.AbortWithStatusJSON(b.httpStatus, b.response)
}
