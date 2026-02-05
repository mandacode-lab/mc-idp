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

type UpdateProviderRequest struct {
	Name    *string                   `json:"name"`
	Enabled *bool                     `json:"enabled"`
	OIDC    *UpdateOIDCProviderConfig `json:"oidc,omitempty"`
}

type UpdateOIDCProviderConfig struct {
	IssuerURL    *string `json:"issuer_url,omitempty"`
	ClientSecret *string `json:"client_secret,omitempty"`
	RedirectURI  *string `json:"redirect_uri,omitempty"`
}

type UpdateProviderResponse struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Type      string            `json:"type"`
	Enabled   bool              `json:"enabled"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
	OIDC      *OIDCProviderView `json:"oidc,omitempty"`
}

type UpdateProviderHandler struct {
	service   appprovider.UpdateProviderService
	encryptor encrypt.Encryptor
}

func NewUpdateProviderHandler(svc appprovider.UpdateProviderService, encryptor encrypt.Encryptor) *UpdateProviderHandler {
	return &UpdateProviderHandler{
		service:   svc,
		encryptor: encryptor,
	}
}

// Handle updates an existing provider
// @Summary Update provider
// @Description Update an existing provider with new configuration
// @Tags Provider
// @Accept json
// @Produce json
// @Param provider_id path string true "Provider ID"
// @Param request body UpdateProviderRequest true "Update provider request"
// @Success 200 {object} UpdateProviderResponse "Provider updated successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 404 {object} merrmid.ErrorResponse "Provider not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/providers/{provider_id} [put]
func (h *UpdateProviderHandler) Handle(c *gin.Context) {
	providerIDStr := c.Param("provider_id")
	if providerIDStr == "" {
		_ = c.Error(merr.New(merr.ErrBadRequest, "provider_id is required", nil))
		return
	}

	providerID, err := provider.NewProviderID(providerIDStr)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid provider_id", err))
		return
	}

	var req UpdateProviderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid request body", err))
		return
	}

	cmd := appprovider.UpdateProviderCmd{
		ProviderID: providerID,
	}

	if req.Name != nil {
		name, err := provider.NewProviderName(*req.Name)
		if err != nil {
			_ = c.Error(merr.New(merr.ErrBadRequest, "invalid provider name", err))
			return
		}
		cmd.Name = &name
	}

	if req.Enabled != nil {
		cmd.Enabled = req.Enabled
	}

	// Handle OIDC updates
	if req.OIDC != nil {
		var oidcConfig *appprovider.UpdateOIDCProviderConfig

		if req.OIDC.IssuerURL != nil {
			issuerURL, err := provider.NewIssuerURL(*req.OIDC.IssuerURL)
			if err != nil {
				_ = c.Error(merr.New(merr.ErrBadRequest, "invalid issuer_url", err))
				return
			}
			oidcConfig = &appprovider.UpdateOIDCProviderConfig{}
			oidcConfig.IssuerURL = &issuerURL
		}

		if req.OIDC.RedirectURI != nil {
			redirectURI, err := provider.NewRedirectURI(*req.OIDC.RedirectURI)
			if err != nil {
				_ = c.Error(merr.New(merr.ErrBadRequest, "invalid redirect_uri", err))
				return
			}
			if oidcConfig == nil {
				oidcConfig = &appprovider.UpdateOIDCProviderConfig{}
			}
			oidcConfig.RedirectURI = &redirectURI
		}

		if req.OIDC.ClientSecret != nil {
			secureSecret := domain.NewSecureBytes([]byte(*req.OIDC.ClientSecret))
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

			if oidcConfig == nil {
				oidcConfig = &appprovider.UpdateOIDCProviderConfig{}
			}
			oidcConfig.ClientSecret = &clientSecret
		}

		cmd.OIDC = oidcConfig
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	p := result.Provider

	c.JSON(http.StatusOK, UpdateProviderResponse{
		ID:        p.ID,
		Name:      p.Name,
		Type:      p.Type,
		Enabled:   p.Enabled,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
		OIDC:      toOIDCProviderView(p.OIDC),
	})
}
