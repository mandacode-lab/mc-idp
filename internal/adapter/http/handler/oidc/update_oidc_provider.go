package oidc

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	appoidc "github.com/mandacode-com/mandacode-idp/internal/application/oidc"
	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/encrypt"
)

type UpdateOIDCProviderRequest struct {
	IssuerURL    *string   `json:"issuer_url"`
	ClientID     *string   `json:"client_id"`
	ClientSecret *string   `json:"client_secret"`
	RedirectURI  *string   `json:"redirect_uri"`
	Scopes       *[]string `json:"scopes"`
}

type UpdateOIDCProviderResponse struct {
	Message string `json:"message"`
}

type UpdateOIDCProviderHandler struct {
	service   appoidc.UpdateOIDCProviderService
	encryptor encrypt.Encryptor
}

func NewUpdateOIDCProviderHandler(
	svc appoidc.UpdateOIDCProviderService,
	encryptor encrypt.Encryptor,
) *UpdateOIDCProviderHandler {
	return &UpdateOIDCProviderHandler{
		service:   svc,
		encryptor: encryptor,
	}
}

// Handle updates an existing OIDC provider
// @Summary Update OIDC provider
// @Description Update an existing OIDC provider with new configuration
// @Tags OIDC Provider
// @Accept json
// @Produce json
// @Param provider_id path string true "Provider ID"
// @Param request body UpdateOIDCProviderRequest true "Update OIDC provider request"
// @Success 200 {object} UpdateOIDCProviderResponse "OIDC provider updated successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 404 {object} merrmid.ErrorResponse "OIDC provider not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/oidc-providers/{provider_id} [put]
func (h *UpdateOIDCProviderHandler) Handle(c *gin.Context) {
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

	var req UpdateOIDCProviderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid request body", err))
		return
	}

	cmd := appoidc.UpdateOIDCProviderCmd{
		ProviderID: providerID,
	}

	if req.IssuerURL != nil {
		issuerURL, err := provider.NewIssuerURL(*req.IssuerURL)
		if err != nil {
			_ = c.Error(merr.New(merr.ErrBadRequest, "invalid issuer_url", err))
			return
		}
		cmd.IssuerURL = &issuerURL
	}

	if req.ClientID != nil {
		clientID, err := provider.NewClientID(*req.ClientID)
		if err != nil {
			_ = c.Error(merr.New(merr.ErrBadRequest, "invalid client_id", err))
			return
		}
		cmd.ClientID = &clientID
	}

	if req.ClientSecret != nil {
		// Encrypt client secret
		secureSecret := domain.NewSecureBytes([]byte(*req.ClientSecret))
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
		cmd.ClientSecret = &clientSecret
	}

	if req.RedirectURI != nil {
		redirectURI, err := provider.NewRedirectURI(*req.RedirectURI)
		if err != nil {
			_ = c.Error(merr.New(merr.ErrBadRequest, "invalid redirect_uri", err))
			return
		}
		cmd.RedirectURI = &redirectURI
	}

	if req.Scopes != nil {
		scopes := make([]provider.Scope, len(*req.Scopes))
		for i, s := range *req.Scopes {
			scope, err := provider.NewScope(s)
			if err != nil {
				_ = c.Error(merr.New(merr.ErrBadRequest, "invalid scope", err))
				return
			}
			scopes[i] = scope
		}
		cmd.Scopes = scopes
	}

	if err := h.service.Execute(c.Request.Context(), cmd); err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, UpdateOIDCProviderResponse{
		Message: "OIDC provider updated",
	})
}
