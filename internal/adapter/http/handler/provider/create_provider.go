package provider

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	appprovider "github.com/mandacode-lab/mc-idp/internal/application/provider"
	"github.com/mandacode-lab/mc-idp/internal/domain"
	"github.com/mandacode-lab/mc-idp/internal/domain/provider"
	"github.com/mandacode-lab/mc-idp/internal/port/encrypt"
)

type CreateProviderRequest struct {
	Name    string                    `json:"name" binding:"required"`
	Type    string                    `json:"type" binding:"required"`
	Enabled bool                      `json:"enabled"`
	OIDC    *CreateOIDCProviderConfig `json:"oidc,omitempty"`
}

type CreateOIDCProviderConfig struct {
	IssuerURL    string   `json:"issuer_url" binding:"required"`
	ClientID     string   `json:"client_id" binding:"required"`
	ClientSecret string   `json:"client_secret" binding:"required"`
	RedirectURI  string   `json:"redirect_uri" binding:"required"`
	Scopes       []string `json:"scopes" binding:"required"`
}

type CreateProviderResponse struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Type      string            `json:"type"`
	Enabled   bool              `json:"enabled"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
	OIDC      *OIDCProviderView `json:"oidc,omitempty"`
}

type CreateProviderHandler struct {
	service   appprovider.CreateProviderService
	encryptor encrypt.Encryptor
}

func NewCreateProviderHandler(
	svc appprovider.CreateProviderService,
	encryptor encrypt.Encryptor,
) *CreateProviderHandler {
	return &CreateProviderHandler{
		service:   svc,
		encryptor: encryptor,
	}
}

// Handle creates a new provider
// @Summary Create provider
// @Description Create a new provider with the specified configuration
// @Tags Provider
// @Accept json
// @Produce json
// @Param request body CreateProviderRequest true "Create provider request"
// @Success 201 {object} CreateProviderResponse "Provider created successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/providers [post]
func (h *CreateProviderHandler) Handle(c *gin.Context) {
	var req CreateProviderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid request body", err))
		return
	}

	name, err := provider.NewProviderName(req.Name)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid provider name", err))
		return
	}

	providerType, err := provider.NewAuthProviderType(req.Type)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid provider type", err))
		return
	}

	var oidcConfig *appprovider.CreateOIDCProviderConfig
	if req.OIDC != nil {
		issuerURL, err := provider.NewIssuerURL(req.OIDC.IssuerURL)
		if err != nil {
			_ = c.Error(merr.New(merr.ErrBadRequest, "invalid issuer_url", err))
			return
		}

		clientID, err := provider.NewClientID(req.OIDC.ClientID)
		if err != nil {
			_ = c.Error(merr.New(merr.ErrBadRequest, "invalid client_id", err))
			return
		}

		secureSecret := domain.NewSecureBytes([]byte(req.OIDC.ClientSecret))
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

		redirectURI, err := provider.NewRedirectURI(req.OIDC.RedirectURI)
		if err != nil {
			_ = c.Error(merr.New(merr.ErrBadRequest, "invalid redirect_uri", err))
			return
		}

		scopes := make([]provider.Scope, len(req.OIDC.Scopes))
		for i, s := range req.OIDC.Scopes {
			scope, err := provider.NewScope(s)
			if err != nil {
				_ = c.Error(merr.New(merr.ErrBadRequest, "invalid scope", err))
				return
			}
			scopes[i] = scope
		}

		oidcConfig = &appprovider.CreateOIDCProviderConfig{
			IssuerURL:    issuerURL,
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURI:  redirectURI,
			Scopes:       scopes,
		}
	}

	cmd := appprovider.CreateProviderCmd{
		Name:         name,
		ProviderType: providerType,
		Enabled:      req.Enabled,
		OIDC:         oidcConfig,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	p := result.Provider

	c.JSON(http.StatusCreated, CreateProviderResponse{
		ID:        p.ID,
		Name:      p.Name,
		Type:      p.Type,
		Enabled:   p.Enabled,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
		OIDC:      toOIDCProviderView(p.OIDC),
	})
}
