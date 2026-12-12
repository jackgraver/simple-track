package money

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/api/days"
	"be-simpletracker/internal/clock"
	authmodels "be-simpletracker/internal/core/auth/models"
	"be-simpletracker/internal/database"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
)

func Register(group *gin.RouterGroup) {
	accounts := group.Group("/accounts")
	accounts.GET("", listAccounts)
	accounts.POST("", createAccount)
	accounts.GET("/:id", getAccount)
	accounts.PUT("/:id", updateAccount)
	accounts.DELETE("/:id", deleteAccount)
	accounts.GET("/:id/balances", listBalances)
	accounts.PUT("/:id/balances", putBalance)
	accounts.DELETE("/:id/balances/:balance_id", deleteBalance)
	accounts.GET("/:id/transactions", listTransactions)
	accounts.POST("/:id/transactions", createTransaction)
	accounts.DELETE("/:id/transactions/:transaction_id", deleteTransaction)

	group.PUT("/balances", setBalances)
	group.GET("/net-worth/history", netWorthHistory)

	types := group.Group("/contribution-types")
	types.GET("", listContributionTypes)
	types.POST("", createContributionType)
	types.GET("/presets", listPresets)
	types.POST("/presets", createFromPreset)
	types.GET("/:id", getContributionType)
	types.PUT("/:id", updateContributionType)
	types.PUT("/:id/room", setContributionRoom)
	types.DELETE("/:id", deleteContributionType)
	types.PUT("/:id/limits/:year", upsertLimit)
	types.DELETE("/:id/limits/:year", deleteLimit)
}

// ---- Accounts ----

func listAccounts(c *gin.Context) {
	accounts, err := ListAccounts(c.Request.Context(), c.Query("archived") == "true")
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"accounts": accounts, "kinds": AccountKinds})
}

func getAccount(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	account, err := GetAccount(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"account": account})
}

type createAccountBody struct {
	AccountInput
	OpeningBalance *float64 `json:"opening_balance"`
	BalanceDate    string   `json:"balance_date"`
}

func createAccount(c *gin.Context) {
	var body createAccountBody
	if err := c.ShouldBindJSON(&body); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	date, ok := parseDate(c, body.BalanceDate)
	if !ok {
		return
	}
	account, err := CreateAccount(c.Request.Context(), body.AccountInput, body.OpeningBalance, date)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"account": account})
}

func updateAccount(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	var body AccountInput
	if err := c.ShouldBindJSON(&body); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	account, err := UpdateAccount(c.Request.Context(), id, body)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"account": account})
}

func deleteAccount(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	if err := DeleteAccount(c.Request.Context(), id); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// ---- Balances ----

func listBalances(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	balances, err := ListBalances(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"balances": balances})
}

type balanceBody struct {
	Date    string   `json:"date"`
	Balance *float64 `json:"balance"`
}

func putBalance(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	var body balanceBody
	if err := c.ShouldBindJSON(&body); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	if body.Balance == nil {
		apierr.BadRequest(c, "balance is required")
		return
	}
	date, ok := parseDate(c, body.Date)
	if !ok {
		return
	}
	if err := SetBalance(c.Request.Context(), id, date, *body.Balance); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

type balancesBody struct {
	Date     string         `json:"date"`
	Balances []BalanceEntry `json:"balances"`
}

func setBalances(c *gin.Context) {
	var body balancesBody
	if err := c.ShouldBindJSON(&body); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	date, ok := parseDate(c, body.Date)
	if !ok {
		return
	}
	if err := SetBalances(c.Request.Context(), date, body.Balances); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func deleteBalance(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	balanceID, ok := parseUintParam(c, "balance_id")
	if !ok {
		return
	}
	if err := DeleteBalance(c.Request.Context(), id, balanceID); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func netWorthHistory(c *gin.Context) {
	points, err := NetWorthHistory(c.Request.Context())
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"points": points})
}

// ---- Transactions ----

func listTransactions(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	transactions, err := ListTransactions(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"transactions": transactions})
}

type transactionBody struct {
	TransactionInput
	Date string `json:"date"`
}

func createTransaction(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	var body transactionBody
	if err := c.ShouldBindJSON(&body); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	date, ok := parseDate(c, body.Date)
	if !ok {
		return
	}
	input := body.TransactionInput
	input.Date = date
	transaction, err := CreateTransaction(c.Request.Context(), id, input)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"transaction": transaction})
}

func deleteTransaction(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	transactionID, ok := parseUintParam(c, "transaction_id")
	if !ok {
		return
	}
	if err := DeleteTransaction(c.Request.Context(), id, transactionID); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// ---- Contribution types ----

func listContributionTypes(c *gin.Context) {
	birthYear, ok := currentUserBirthYear(c)
	if !ok {
		return
	}
	types, err := ListContributionTypes(c.Request.Context(), birthYear, clock.Now())
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"contribution_types": types, "birth_year": birthYear})
}

func getContributionType(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	birthYear, ok := currentUserBirthYear(c)
	if !ok {
		return
	}
	contributionType, err := GetContributionType(c.Request.Context(), id, birthYear, clock.Now())
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"contribution_type": contributionType, "birth_year": birthYear})
}

func listPresets(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"presets": ListContributionPresets()})
}

func createFromPreset(c *gin.Context) {
	var body PresetInput
	if err := c.ShouldBindJSON(&body); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	contributionType, err := CreateContributionTypeFromPreset(c.Request.Context(), body)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"contribution_type": contributionType})
}

func createContributionType(c *gin.Context) {
	var body ContributionTypeCreateInput
	if err := c.ShouldBindJSON(&body); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	contributionType, err := CreateContributionType(c.Request.Context(), body)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"contribution_type": contributionType})
}

func updateContributionType(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	var body ContributionTypeInput
	if err := c.ShouldBindJSON(&body); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	contributionType, err := UpdateContributionType(c.Request.Context(), id, body)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"contribution_type": contributionType})
}

// setContributionRoom saves the caller's own room figures (start year, opening room) for a type.
// They are per user, so anyone signed in may set theirs on a shared type.
func setContributionRoom(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	var body RoomInput
	if err := c.ShouldBindJSON(&body); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	if err := SetContributionRoom(c.Request.Context(), id, body); err != nil {
		respondError(c, err)
		return
	}
	birthYear, ok := currentUserBirthYear(c)
	if !ok {
		return
	}
	contributionType, err := GetContributionType(c.Request.Context(), id, birthYear, clock.Now())
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"contribution_type": contributionType})
}

func deleteContributionType(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	if err := DeleteContributionType(c.Request.Context(), id); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

type limitBody struct {
	AnnualLimit *float64 `json:"annual_limit"`
}

func upsertLimit(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	year, ok := parseYearParam(c)
	if !ok {
		return
	}
	var body limitBody
	if err := c.ShouldBindJSON(&body); err != nil {
		apierr.BadRequest(c, "Invalid request body")
		return
	}
	if body.AnnualLimit == nil {
		apierr.BadRequest(c, "annual_limit is required")
		return
	}
	limit, err := UpsertContributionLimit(c.Request.Context(), id, year, *body.AnnualLimit)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"limit": limit})
}

func deleteLimit(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	year, ok := parseYearParam(c)
	if !ok {
		return
	}
	if err := DeleteContributionLimit(c.Request.Context(), id, year); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// ---- Helpers ----

func parseUintParam(c *gin.Context, name string) (uint, bool) {
	value, err := strconv.ParseUint(c.Param(name), 10, 32)
	if err != nil {
		apierr.BadRequest(c, "invalid "+name)
		return 0, false
	}
	return uint(value), true
}

func parseYearParam(c *gin.Context) (int, bool) {
	year, err := strconv.Atoi(c.Param("year"))
	if err != nil || year < 1900 || year > 9999 {
		apierr.BadRequest(c, "invalid year")
		return 0, false
	}
	return year, true
}

// parseDate parses YYYY-MM-DD; an empty string means today.
func parseDate(c *gin.Context, value string) (time.Time, bool) {
	date, err := days.Parse(value)
	if err != nil {
		apierr.BadRequest(c, "invalid date, expected YYYY-MM-DD")
		return time.Time{}, false
	}
	return date, true
}

// respondError maps a service error to a response: 400 for bad input, 403 for a shared row the
// caller can see but may not change, 404 for a missing or someone else's row, else a logged 500.
func respondError(c *gin.Context, err error) {
	var validation ValidationError
	switch {
	case errors.As(err, &validation):
		apierr.BadRequest(c, validation.Message)
	case errors.Is(err, ErrForbidden):
		apierr.Forbidden(c, "not allowed")
	case isUniqueViolation(err):
		// Two requests adding the same shared type (or first room row) at once: the loser retries.
		apierr.Conflict(c, "already exists, reload and try again")
	default:
		apierr.NotFoundOrInternal(c, err)
	}
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func currentUserBirthYear(c *gin.Context) (*int, bool) {
	id, ok := database.CurrentIdentity(c.Request.Context())
	if !ok {
		apierr.Unauthorized(c, "Not authenticated")
		return nil, false
	}
	var user authmodels.User
	if err := database.From(c.Request.Context()).Select("birth_year").First(&user, id.UserID).Error; err != nil {
		if database.IsNotFound(err) {
			return nil, true
		}
		apierr.Internal(c, err)
		return nil, false
	}
	return user.BirthYear, true
}
