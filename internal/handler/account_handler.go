package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/dinoventures/wallet-service/internal/middleware"
	"github.com/dinoventures/wallet-service/internal/service"
)

// AccountHandler handles account-related HTTP requests.
type AccountHandler struct {
	accountService *service.AccountService
}

// NewAccountHandler creates a new account handler.
func NewAccountHandler(accountService *service.AccountService) *AccountHandler {
	return &AccountHandler{accountService: accountService}
}

// Create handles POST /api/v1/accounts
// @Summary Create a new user account
// @Tags accounts
// @Accept json
// @Produce json
// @Param request body CreateAccountRequest true "Account details"
// @Success 201 {object} AccountResponse
// @Failure 400 {object} middleware.APIError
// @Failure 409 {object} middleware.APIError
// @Router /api/v1/accounts [post]
func (h *AccountHandler) Create(c *gin.Context) {
	var req CreateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, middleware.APIError{
			Code:    "VALIDATION_ERROR",
			Message: err.Error(),
		})
		return
	}

	account, err := h.accountService.CreateAccount(c.Request.Context(), service.CreateAccountInput{
		ExternalID: req.ExternalID,
		Name:       req.Name,
	})
	if err != nil {
		middleware.RespondWithError(c, err)
		return
	}

	c.JSON(http.StatusCreated, ToAccountResponse(account))
}

// GetByID handles GET /api/v1/accounts/:id
// @Summary Get account by ID
// @Tags accounts
// @Produce json
// @Param id path string true "Account ID (UUID)"
// @Success 200 {object} AccountResponse
// @Failure 400 {object} middleware.APIError
// @Failure 404 {object} middleware.APIError
// @Router /api/v1/accounts/{id} [get]
func (h *AccountHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, middleware.APIError{
			Code:    "INVALID_UUID",
			Message: "Invalid account ID format",
		})
		return
	}

	account, err := h.accountService.GetAccount(c.Request.Context(), id)
	if err != nil {
		middleware.RespondWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, ToAccountResponse(account))
}

// GetBalances handles GET /api/v1/accounts/:id/balances
// @Summary Get all balances for an account
// @Tags accounts
// @Produce json
// @Param id path string true "Account ID (UUID)"
// @Success 200 {object} BalancesResponse
// @Failure 400 {object} middleware.APIError
// @Failure 404 {object} middleware.APIError
// @Router /api/v1/accounts/{id}/balances [get]
func (h *AccountHandler) GetBalances(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, middleware.APIError{
			Code:    "INVALID_UUID",
			Message: "Invalid account ID format",
		})
		return
	}

	balances, err := h.accountService.GetBalances(c.Request.Context(), id)
	if err != nil {
		middleware.RespondWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, ToBalancesResponse(id, balances))
}

// GetBalance handles GET /api/v1/accounts/:id/balances/:asset
// @Summary Get balance for a specific asset type
// @Tags accounts
// @Produce json
// @Param id path string true "Account ID (UUID)"
// @Param asset path string true "Asset type code"
// @Success 200 {object} BalanceResponse
// @Failure 400 {object} middleware.APIError
// @Failure 404 {object} middleware.APIError
// @Router /api/v1/accounts/{id}/balances/{asset} [get]
func (h *AccountHandler) GetBalance(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, middleware.APIError{
			Code:    "INVALID_UUID",
			Message: "Invalid account ID format",
		})
		return
	}

	assetType := c.Param("asset")
	if assetType == "" {
		c.JSON(http.StatusBadRequest, middleware.APIError{
			Code:    "VALIDATION_ERROR",
			Message: "Asset type is required",
		})
		return
	}

	balance, err := h.accountService.GetBalance(c.Request.Context(), id, assetType)
	if err != nil {
		middleware.RespondWithError(c, err)
		return
	}

	// Get asset type info for the response
	assetTypes, _ := h.accountService.GetAssetTypes(c.Request.Context())
	var assetName string
	for _, at := range assetTypes {
		if at.Code == assetType {
			assetName = at.Name
			break
		}
	}

	c.JSON(http.StatusOK, BalanceResponse{
		AssetType:        assetType,
		AssetName:        assetName,
		AvailableBalance: balance.AvailableBalance,
		UpdatedAt:        balance.UpdatedAt,
	})
}

// ListAssetTypes handles GET /api/v1/asset-types
// @Summary List all available asset types
// @Tags asset-types
// @Produce json
// @Success 200 {object} AssetTypesResponse
// @Router /api/v1/asset-types [get]
func (h *AccountHandler) ListAssetTypes(c *gin.Context) {
	assetTypes, err := h.accountService.GetAssetTypes(c.Request.Context())
	if err != nil {
		middleware.RespondWithError(c, err)
		return
	}

	resp := AssetTypesResponse{
		AssetTypes: make([]AssetTypeResponse, len(assetTypes)),
	}
	for i, at := range assetTypes {
		resp.AssetTypes[i] = AssetTypeResponse{
			ID:          at.ID,
			Code:        at.Code,
			Name:        at.Name,
			Description: at.Description,
		}
	}

	c.JSON(http.StatusOK, resp)
}
