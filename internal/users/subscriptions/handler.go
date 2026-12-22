package subscriptions

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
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
	router.GET("/:id", h.get)
	router.GET("", h.list)
	router.DELETE("/:id", h.delete)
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
		response.ServerError(c, "provider is misconfigured, please contact the server administrator")
		c.Error(err)
		return
	case err != nil:
		response.BadRequest(c, "invalid credentials format")
		return
	}

	if err := h.service.Create(c.Request.Context(), name, creds); err != nil {
		response.ServerError(c, "failed to create subscription")
		c.Error(err)
		return
	}

	c.Status(http.StatusCreated)
}

func (h *Handler) get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "")
		return
	}

	sub, err := h.service.Get(c.Request.Context(), id)
	if err != nil {
		response.ServerError(c, "")
		c.Error(err)
		return
	}

	if sub == nil {
		c.Status(http.StatusNotFound)
		return
	}

	dto, err := sub.toDTO()
	if err != nil {
		response.ServerError(c, "")
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, dto)
}

func (h *Handler) list(c *gin.Context) {
	subs, err := h.service.List(c.Request.Context())
	if err != nil {
		response.ServerError(c, "")
		c.Error(err)
		return
	}

	dtos := make([]subscriptionDTO, len(subs))
	for i, sub := range subs {
		dtos[i], err = sub.toDTO()
		if err != nil {
			response.ServerError(c, "")
			c.Error(err)
			return
		}
	}

	c.JSON(http.StatusOK, dtos)
}

func (h *Handler) delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "")
		return
	}

	succ, err := h.service.Delete(c.Request.Context(), id)

	if succ {
		c.Status(http.StatusOK)
	} else {
		c.Status(http.StatusNotFound)
	}
}

type subscriptionDTO struct {
	ID          *uuid.UUID      `json:"id,omitempty"`
	Name        *Name           `json:"name,omitempty"`
	Provider    *provider.Name  `json:"provider,omitempty"`
	Credentials *jsontext.Value `json:"credentials,omitempty"`
}

func (s Subscription) toDTO() (subscriptionDTO, error) {
	providerName := s.Credentials.Provider()

	var creds jsontext.Value
	creds, err := json.Marshal(s.Credentials)
	if err != nil {
		return subscriptionDTO{}, err
	}

	return subscriptionDTO{
		ID:          &s.ID,
		Name:        &s.Name,
		Provider:    &providerName,
		Credentials: &creds,
	}, nil
}
