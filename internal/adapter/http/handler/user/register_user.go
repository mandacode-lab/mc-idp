package user

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/application/user"
	appattr "github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	apppool "github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	appprovider "github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	appuser "github.com/mandacode-com/mandacode-idp/internal/domain/user"
	appuserprovider "github.com/mandacode-com/mandacode-idp/internal/domain/userprovider"
)

type RegisterUserRequest struct {
	PoolID      string                           `json:"pool_id" binding:"required"`
	ProviderID  string                           `json:"provider_id" binding:"required"`
	ProviderUID string                           `json:"provider_uid" binding:"required"`
	Attributes  map[string]RegisterUserAttribute `json:"attributes"`
}

type RegisterUserAttribute struct {
	AttributeID string `json:"attribute_id" binding:"required"`
	Value       string `json:"value" binding:"required"`
}

type RegisterUserResponse struct {
	User UserView `json:"user"`
}

type RegisterUserHandler struct {
	service user.RegisterUserService
}

func NewRegisterUserHandler(service user.RegisterUserService) *RegisterUserHandler {
	return &RegisterUserHandler{
		service: service,
	}
}

func (h *RegisterUserHandler) Handle(c *gin.Context) {
	var req RegisterUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Convert PoolID
	poolID, err := apppool.NewPoolID(req.PoolID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pool id"})
		return
	}

	// Convert ProviderID
	providerID, err := appprovider.NewProviderID(req.ProviderID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid provider id"})
		return
	}

	// Convert ProviderUID
	providerUID, err := appuserprovider.NewProviderUID(req.ProviderUID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid provider uid"})
		return
	}

	// Convert request to command
	attrs := make(map[appattr.AttributeInternalID]appuser.UserAttribute)
	for _, v := range req.Attributes {
		attrInternalID, err := appattr.NewAttributeInternalID(v.AttributeID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid attribute id"})
			return
		}
		attrValue, err := appuser.NewAttributeValue(v.Value)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid attribute value"})
			return
		}
		attrs[attrInternalID] = appuser.NewUserAttribute(
			attrInternalID,
			attrValue,
			time.Now(),
			time.Now(),
		)
	}

	cmd := user.RegisterUserCmd{
		PoolID:      poolID,
		ProviderID:  providerID,
		ProviderUID: providerUID,
		Attributes:  attrs,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, RegisterUserResponse{
		User: NewUserFromApplication(result.User),
	})
}
