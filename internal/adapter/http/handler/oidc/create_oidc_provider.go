package oidc

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	appoidc "github.com/mandacode-com/mandacode-idp/internal/application/oidc"
	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/encrypt"
)

type CreateOIDCProviderRequest struct {
	Name         string   `json:"name" binding:"required"`
	IssuerURL    string   `json:"issuer_url" binding:"required"`
	ClientID     string   `json:"client_id" binding:"required"`
	ClientSecret string   `json:"client_secret" binding:"required"`
	RedirectURI  string   `json:"redirect_uri" binding:"required"`
	Scopes       []string `json:"scopes" binding:"required"`
}

type CreateOIDCProviderResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateOIDCProviderHandler struct {
	service   appoidc.CreateOIDCProviderService
	encryptor encrypt.Encryptor
}

func NewCreateOIDCProviderHandler(
	svc appoidc.CreateOIDCProviderService,
	encryptor encrypt.Encryptor,
) *CreateOIDCProviderHandler {
	return &CreateOIDCProviderHandler{
		service:   svc,
		encryptor: encryptor,
	}
}

// Handle creates a new OIDC provider
// @Summary Create OIDC provider
// @Description Create a new OIDC provider with the specified configuration
// @Tags OIDC Provider
// @Accept json
// @Produce json
// @Param request body CreateOIDCProviderRequest true "Create OIDC provider request"
// @Success 201 {object} CreateOIDCProviderResponse "OIDC provider created successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/oidc-providers [post]
func (h *CreateOIDCProviderHandler) Handle(c *gin.Context) {
	var req CreateOIDCProviderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid request body", err))
		return
	}

	name, err := provider.NewProviderName(req.Name)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid provider name", err))
		return
	}

	issuerURL, err := provider.NewIssuerURL(req.IssuerURL)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid issuer_url", err))
		return
	}

	clientID, err := provider.NewClientID(req.ClientID)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid client_id", err))
		return
	}

	// Encrypt client secret
	secureSecret := domain.NewSecureBytes([]byte(req.ClientSecret))
	encryptedSecret, err := h.encryptor.Encrypt(secureSecret)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrInternal, "failed to encrypt client secret", err))
		return
	}

	clientSecret, err := provider.NewEncryptedClientSecret(encryptedSecret)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid client secret", err))
		return
	}

	redirectURI, err := provider.NewRedirectURI(req.RedirectURI)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid redirect_uri", err))
		return
	}

	scopes := make([]provider.Scope, len(req.Scopes))
	for i, s := range req.Scopes {
		scope, err := provider.NewScope(s)
		if err != nil {
			_ = c.Error(merr.New(merr.ErrBadRequest, "invalid scope", err))
			return
		}
		scopes[i] = scope
	}

	cmd := appoidc.CreateOIDCProviderCmd{
		Name:         name,
		IssuerURL:    issuerURL,
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURI:  redirectURI,
		Scopes:       scopes,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	p := result.Provider

	c.JSON(http.StatusCreated, CreateOIDCProviderResponse{
		ID:        p.ID,
		Name:      p.Name,
		Type:      p.Type,
		Enabled:   p.Enabled,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	})
}
