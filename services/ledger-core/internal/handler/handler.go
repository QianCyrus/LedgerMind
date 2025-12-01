package handler

import (
	"net/http"

	"github.com/cyrusqian/ledgermind/ledger-core/internal/domain"
	"github.com/cyrusqian/ledgermind/ledger-core/internal/usecase"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

// Handler HTTP处理器
type Handler struct {
	transferUC *usecase.TransferUseCase
	accountUC  *usecase.AccountUseCase
	logger     *zap.Logger
}

// NewHandler 创建HTTP处理器实例
func NewHandler(
	transferUC *usecase.TransferUseCase,
	accountUC *usecase.AccountUseCase,
	logger *zap.Logger,
) *Handler {
	return &Handler{
		transferUC: transferUC,
		accountUC:  accountUC,
		logger:     logger,
	}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(e *echo.Echo) {
	api := e.Group("/api/v1")

	// 健康检查
	api.GET("/health", h.HealthCheck)

	// 账户相关
	api.POST("/accounts", h.CreateAccount)
	api.GET("/accounts/:id", h.GetAccount)
	api.GET("/users/:user_id/accounts", h.ListUserAccounts)

	// 交易相关
	api.POST("/transfers", h.Transfer)
	api.GET("/transactions/:id", h.GetTransaction)
}

// HealthCheck 健康检查
func (h *Handler) HealthCheck(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{
		"status":  "ok",
		"service": "ledger-core",
	})
}

// CreateAccount 创建账户
func (h *Handler) CreateAccount(c echo.Context) error {
	var req usecase.CreateAccountRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid request",
		})
	}

	account, err := h.accountUC.CreateAccount(c.Request().Context(), req)
	if err != nil {
		h.logger.Error("create account failed", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, account)
}

// GetAccount 查询账户
func (h *Handler) GetAccount(c echo.Context) error {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid account id",
		})
	}

	account, err := h.accountUC.GetAccount(c.Request().Context(), id)
	if err != nil {
		if err == domain.ErrAccountNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{
				"error": "account not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, account)
}

// ListUserAccounts 查询用户的所有账户
func (h *Handler) ListUserAccounts(c echo.Context) error {
	userIDStr := c.Param("user_id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid user id",
		})
	}

	accounts, err := h.accountUC.ListUserAccounts(c.Request().Context(), userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, accounts)
}

// Transfer 执行转账
func (h *Handler) Transfer(c echo.Context) error {
	var req usecase.TransferRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid request",
		})
	}

	resp, err := h.transferUC.Execute(c.Request().Context(), req)
	if err != nil {
		h.logger.Error("transfer failed", zap.Error(err))

		// 根据不同的错误类型返回不同的状态码
		switch err {
		case domain.ErrInvalidAmount:
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})
		case domain.ErrInsufficientBalance:
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})
		case domain.ErrAccountNotFound:
			return c.JSON(http.StatusNotFound, map[string]string{
				"error": err.Error(),
			})
		case domain.ErrConcurrentConflict:
			return c.JSON(http.StatusConflict, map[string]string{
				"error": err.Error(),
			})
		default:
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"error": err.Error(),
			})
		}
	}

	return c.JSON(http.StatusOK, resp)
}

// GetTransaction 查询交易详情
func (h *Handler) GetTransaction(c echo.Context) error {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid transaction id",
		})
	}

	tx, err := h.transferUC.GetTransaction(c.Request().Context(), id)
	if err != nil {
		if err == domain.ErrTransactionNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{
				"error": "transaction not found",
			})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, tx)
}
