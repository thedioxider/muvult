package subscriptions

import (
	"encoding/json/jsontext"
	"errors"
	"net/http"
	"uuid"

	"dev.diomentia.space/muvult/internal/music/provider"
	"dev.diomentia.space/muvult/internal/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	router.POST("", h.create)
}

func (h *Handler) create(c *gin.Context) {
	var sub subscriptionDTO

	switch err := c.ShouldBindJSON(&sub); {
	case errors.Is(err, ErrInvalidName):
		response.BadRequest(c, err.Error())
		return
	case err != nil, sub.ID != nil, sub.Provider == nil, sub.Credentials == nil:
		response.InvalidRequestBody(c)
		return
	}

	var name Name
	if sub.Name != nil {
		name = *sub.Name
	}

	creds, err := provider.UnmarshalCredentials(*sub.Provider, *sub.Credentials)
	switch {
	case errors.Is(err, provider.ErrCredentialsFactoryMissing):
		c.Error(err)
		response.ServerError(c, "provider is misconfigured, please contact the server administrator")
		return
	case err != nil:
		response.BadRequest(c, "invalid credentials format")
		return
	}

	if err := h.service.Create(c.Request.Context(), name, creds); err != nil {
		response.ServerError(c, "failed to create subscription")
		return
	}

	c.Status(http.StatusCreated)
}

type subscriptionDTO struct {
	ID          *uuid.UUID      `json:"id,omitempty"`
	Name        *Name           `json:"name,omitempty"`
	Provider    *provider.Name  `json:"provider,omitempty"`
	Credentials *jsontext.Value `json:"credentials,omitempty"`
}
