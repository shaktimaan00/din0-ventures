package handler

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/dinoventures/wallet-service/internal/middleware"
	"github.com/dinoventures/wallet-service/internal/service"
)

// TransactionHandler handles transaction-related HTTP requests.
type TransactionHandler struct {
	txService *service.TransactionService
}

// NewTransactionHandler creates a new transaction handler.
func NewTransactionHandler(txService *service.TransactionService) *TransactionHandler {
	return &TransactionHandler{txService: txService}
}

// TopUp handles POST /api/v1/transactions/topup
// @Summary Process a top-up transaction
// @Description Credits user account from Treasury
// @Tags transactions
// @Accept json
// @Produce json
// @Param Idempotency-Key header string true "Unique request identifier"
// @Param request body TopUpRequest true "Top-up details"
// @Success 201 {object} TransactionResponse
// @Failure 400 {object} middleware.APIError
// @Failure 404 {object} middleware.APIError
// @Router /api/v1/transactions/topup [post]
func (h *TransactionHandler) TopUp(c *gin.Context) {
	h.processTransaction(c, h.txService.TopUp)
}

// Bonus handles POST /api/v1/transactions/bonus
// @Summary Process a bonus transaction
// @Description Credits user account from Revenue
// @Tags transactions
// @Accept json
// @Produce json
// @Param Idempotency-Key header string true "Unique request identifier"
// @Param request body BonusRequest true "Bonus details"
// @Success 201 {object} TransactionResponse
// @Failure 400 {object} middleware.APIError
// @Failure 404 {object} middleware.APIError
// @Router /api/v1/transactions/bonus [post]
func (h *TransactionHandler) Bonus(c *gin.Context) {
	h.processTransaction(c, h.txService.Bonus)
}

// Spend handles POST /api/v1/transactions/spend
// @Summary Process a spend transaction
// @Description Debits user account to Revenue
// @Tags transactions
// @Accept json
// @Produce json
// @Param Idempotency-Key header string true "Unique request identifier"
// @Param request body SpendRequest true "Spend details"
// @Success 201 {object} TransactionResponse
// @Failure 400 {object} middleware.APIError
// @Failure 402 {object} middleware.APIError
// @Failure 404 {object} middleware.APIError
// @Router /api/v1/transactions/spend [post]
func (h *TransactionHandler) Spend(c *gin.Context) {
	h.processTransaction(c, h.txService.Spend)
}

// transactionFunc is the signature for transaction service methods.
type transactionFunc func(ctx context.Context, input service.TransactionInput) (*service.TransactionResult, error)

// processTransaction is a common handler for all transaction types.
// It extracts and validates the request, then delegates to the appropriate service method.
func (h *TransactionHandler) processTransaction(c *gin.Context, txFunc transactionFunc) {
	// Get idempotency key from context (set by middleware)
	idempotencyKey := middleware.GetIdempotencyKey(c)

	// Parse request body
	var req TransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, middleware.APIError{
			Code:    "VALIDATION_ERROR",
			Message: err.Error(),
		})
		return
	}

	// Parse account ID
	accountID, err := uuid.Parse(req.AccountID)
	if err != nil {
		c.JSON(http.StatusBadRequest, middleware.APIError{
			Code:    "INVALID_UUID",
			Message: "Invalid account ID format",
		})
		return
	}

	// Parse amount
	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		c.JSON(http.StatusBadRequest, middleware.APIError{
			Code:    "INVALID_AMOUNT",
			Message: "Amount must be a valid decimal number",
		})
		return
	}

	// Execute transaction
	result, err := txFunc(c.Request.Context(), service.TransactionInput{
		AccountID:      accountID,
		AssetTypeCode:  req.AssetType,
		Amount:         amount,
		IdempotencyKey: idempotencyKey,
		Reference:      req.Reference,
	})
	if err != nil {
		middleware.RespondWithError(c, err)
		return
	}

	c.JSON(http.StatusCreated, ToTransactionResponse(result.Transaction, result.NewBalance))
}

// GetByID handles GET /api/v1/transactions/:id
// @Summary Get transaction by ID
// @Tags transactions
// @Produce json
// @Param id path string true "Transaction ID (UUID)"
// @Success 200 {object} TransactionResponse
// @Failure 400 {object} middleware.APIError
// @Failure 404 {object} middleware.APIError
// @Router /api/v1/transactions/{id} [get]
func (h *TransactionHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, middleware.APIError{
			Code:    "INVALID_UUID",
			Message: "Invalid transaction ID format",
		})
		return
	}

	tx, err := h.txService.GetTransaction(c.Request.Context(), id)
	if err != nil {
		middleware.RespondWithError(c, err)
		return
	}

	c.JSON(http.StatusOK, ToTransactionResponse(tx, decimal.Zero))
}

// ListByAccount handles GET /api/v1/accounts/:id/transactions
// @Summary List transactions for an account
// @Tags accounts, transactions
// @Produce json
// @Param id path string true "Account ID (UUID)"
// @Param limit query int false "Number of records to return" default(50)
// @Param offset query int false "Number of records to skip" default(0)
// @Success 200 {object} TransactionListResponse
// @Failure 400 {object} middleware.APIError
// @Router /api/v1/accounts/{id}/transactions [get]
func (h *TransactionHandler) ListByAccount(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, middleware.APIError{
			Code:    "INVALID_UUID",
			Message: "Invalid account ID format",
		})
		return
	}

	// Parse pagination parameters
	limit := 50
	offset := 0

	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	if offsetStr := c.Query("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	transactions, err := h.txService.ListTransactionsByAccount(c.Request.Context(), id, limit, offset)
	if err != nil {
		middleware.RespondWithError(c, err)
		return
	}

	resp := TransactionListResponse{
		Transactions: make([]TransactionResponse, len(transactions)),
		Limit:        limit,
		Offset:       offset,
	}
	for i := range transactions {
		resp.Transactions[i] = ToTransactionResponse(&transactions[i], decimal.Zero)
	}

	c.JSON(http.StatusOK, resp)
}
