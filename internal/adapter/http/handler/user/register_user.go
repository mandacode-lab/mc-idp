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

	// Convert request to command
	attrs := make(map[appattr.AttributeInternalID]appuser.UserAttribute)
	for _, v := range req.Attributes {
		attrInternalID := appattr.AttributeInternalID(v.AttributeID)
		attrValue := appuser.AttributeValue(v.Value)
		attrs[attrInternalID] = appuser.NewUserAttribute(
			attrInternalID,
			attrValue,
			time.Now(),
			time.Now(),
		)
	}

	cmd := user.RegisterUserCmd{
		PoolID:      apppool.PoolID(req.PoolID),
		ProviderID:  appprovider.ProviderID(req.ProviderID),
		ProviderUID: appuserprovider.ProviderUID(req.ProviderUID),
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
