package money

import (
	"context"
	"errors"
	"strings"
	"time"

	"be-simpletracker/internal/api/apierr"
	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AccountInput struct {
	Name               string      `json:"name"`
	Kind               AccountKind `json:"kind"`
	Institution        string      `json:"institution"`
	Notes              string      `json:"notes"`
	ContributionTypeID *uint       `json:"contribution_type_id"`
	Archived           bool        `json:"archived"`
}

type AccountSummary struct {
	Account
	IsLiability bool       `json:"is_liability"`
	BalanceDate *time.Time `json:"balance_date"`
	// PreviousBalance is the snapshot before the latest one, for showing
	// the most recent change.
	PreviousBalance     *float64   `json:"previous_balance"`
	PreviousBalanceDate *time.Time `json:"previous_balance_date"`
	TotalDeposits       float64    `json:"total_deposits"`
	TotalWithdrawals    float64    `json:"total_withdrawals"`
	NetContributions    float64    `json:"net_contributions"`
	TransactionCount    int64      `json:"transaction_count"`
	// Gain is balance minus net contributions. Only meaningful when
	// deposits have been recorded.
	Gain float64 `json:"gain"`
}

func ListAccounts(ctx context.Context, includeArchived bool) ([]AccountSummary, error) {
	db := database.From(ctx)
	query := db.Scopes(database.Owned(ctx)).Preload("ContributionType").Order("name ASC")
	if !includeArchived {
		query = query.Where("archived_at IS NULL")
	}
	var accounts []Account
	if err := query.Find(&accounts).Error; err != nil {
		return nil, err
	}
	return summarizeAccounts(ctx, db, accounts)
}

func GetAccount(ctx context.Context, id uint) (*AccountSummary, error) {
	db := database.From(ctx)
	var account Account
	if err := db.Scopes(database.Owned(ctx)).Preload("ContributionType").First(&account, id).Error; err != nil {
		return nil, err
	}
	summaries, err := summarizeAccounts(ctx, db, []Account{account})
	if err != nil {
		return nil, err
	}
	return &summaries[0], nil
}

func summarizeAccounts(ctx context.Context, db *gorm.DB, accounts []Account) ([]AccountSummary, error) {
	summaries := make([]AccountSummary, 0, len(accounts))
	if len(accounts) == 0 {
		return summaries, nil
	}
	ids := make([]uint, len(accounts))
	for i, account := range accounts {
		ids[i] = account.ID
	}

	type totalRow struct {
		AccountID uint
		Kind      TransactionKind
		Total     float64
		Count     int64
	}
	var totals []totalRow
	if err := db.Scopes(database.Owned(ctx)).Model(&AccountTransaction{}).
		Select("account_id, kind, COALESCE(SUM(amount), 0) AS total, COUNT(*) AS count").
		Where("account_id IN ?", ids).
		Group("account_id, kind").
		Scan(&totals).Error; err != nil {
		return nil, err
	}

	var balances []AccountBalance
	if err := db.Scopes(database.Owned(ctx)).Where("account_id IN ?", ids).Order("account_id ASC, date DESC").Find(&balances).Error; err != nil {
		return nil, err
	}
	latest := map[uint][]AccountBalance{}
	for _, balance := range balances {
		if len(latest[balance.AccountID]) < 2 {
			latest[balance.AccountID] = append(latest[balance.AccountID], balance)
		}
	}

	for _, account := range accounts {
		summary := AccountSummary{Account: account, IsLiability: account.Kind.IsLiability()}
		for _, total := range totals {
			if total.AccountID != account.ID {
				continue
			}
			summary.TransactionCount += total.Count
			if total.Kind == TransactionWithdrawal {
				summary.TotalWithdrawals += total.Total
			} else {
				summary.TotalDeposits += total.Total
			}
		}
		snapshots := latest[account.ID]
		if len(snapshots) > 0 {
			date := snapshots[0].Date
			summary.BalanceDate = &date
			summary.CurrentBalance = snapshots[0].Balance
		}
		if len(snapshots) > 1 {
			previous := snapshots[1].Balance
			previousDate := snapshots[1].Date
			summary.PreviousBalance = &previous
			summary.PreviousBalanceDate = &previousDate
		}
		summary.NetContributions = roundCents(summary.TotalDeposits - summary.TotalWithdrawals)
		summary.Gain = roundCents(summary.CurrentBalance - summary.NetContributions)
		summaries = append(summaries, summary)
	}
	return summaries, nil
}

// CreateAccount creates an account and, when given, records its opening
// balance as the first snapshot.
func CreateAccount(ctx context.Context, input AccountInput, openingBalance *float64, balanceDate time.Time) (*Account, error) {
	db := database.From(ctx)
	account := Account{}
	applyAccountInput(&account, input, clock.Now())
	if err := validateAccount(db, account); err != nil {
		return nil, err
	}
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit(clause.Associations).Create(&account).Error; err != nil {
			return err
		}
		if openingBalance != nil {
			return setBalance(ctx, tx, account.ID, balanceDate, *openingBalance)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &account, nil
}

func UpdateAccount(ctx context.Context, id uint, input AccountInput) (*Account, error) {
	db := database.From(ctx)
	var account Account
	if err := db.Scopes(database.Owned(ctx)).First(&account, id).Error; err != nil {
		return nil, err
	}
	applyAccountInput(&account, input, clock.Now())
	if err := validateAccount(db, account); err != nil {
		return nil, err
	}
	// Omit the association so a stale preloaded type is never written back.
	if err := db.Omit(clause.Associations).Save(&account).Error; err != nil {
		return nil, err
	}
	return &account, nil
}

// DeleteAccount permanently removes an account with its balances and
// transactions. Archive it instead to keep its history.
func DeleteAccount(ctx context.Context, id uint) error {
	db := database.From(ctx)
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Unscoped().Scopes(database.Owned(ctx)).Where("account_id = ?", id).Delete(&AccountBalance{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Scopes(database.Owned(ctx)).Where("account_id = ?", id).Delete(&AccountTransaction{}).Error; err != nil {
			return err
		}
		return database.Affected(tx.Unscoped().Scopes(database.Owned(ctx)).Delete(&Account{}, id))
	})
}

func applyAccountInput(account *Account, input AccountInput, now time.Time) {
	account.Name = strings.TrimSpace(input.Name)
	account.Kind = input.Kind
	if account.Kind == "" {
		account.Kind = AccountKindOther
	}
	account.Institution = strings.TrimSpace(input.Institution)
	account.Notes = strings.TrimSpace(input.Notes)
	account.ContributionTypeID = input.ContributionTypeID
	account.ContributionType = nil
	switch {
	case input.Archived && account.ArchivedAt == nil:
		account.ArchivedAt = &now
	case !input.Archived:
		account.ArchivedAt = nil
	}
}

func validateAccount(db *gorm.DB, account Account) error {
	if account.Name == "" {
		return apierr.Invalidf("name is required")
	}
	if !account.Kind.Valid() {
		return apierr.Invalidf("unknown account kind %q", account.Kind)
	}
	if account.ContributionTypeID != nil {
		if account.Kind.IsLiability() {
			return apierr.Invalidf("liability accounts cannot have a contribution type")
		}
		var contributionType ContributionType
		if err := db.First(&contributionType, *account.ContributionTypeID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apierr.Invalidf("contribution type not found")
			}
			return err
		}
	}
	return nil
}

// accountExists is the "not found or not yours" check every balance and transaction call starts
// with: someone else's account answers like a missing one.
func accountExists(ctx context.Context, db *gorm.DB, id uint) error {
	var account Account
	return db.Scopes(database.Owned(ctx)).Select("id").First(&account, id).Error
}

// ---- Balances ----

func ListBalances(ctx context.Context, accountID uint) ([]AccountBalance, error) {
	db := database.From(ctx)
	if err := accountExists(ctx, db, accountID); err != nil {
		return nil, err
	}
	var balances []AccountBalance
	if err := db.Scopes(database.Owned(ctx)).Where("account_id = ?", accountID).Order("date DESC").Find(&balances).Error; err != nil {
		return nil, err
	}
	return balances, nil
}

// SetBalance records the balance of an account on a day, replacing any
// existing snapshot for that day.
func SetBalance(ctx context.Context, accountID uint, date time.Time, balance float64) error {
	db := database.From(ctx)
	if err := accountExists(ctx, db, accountID); err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		return setBalance(ctx, tx, accountID, date, balance)
	})
}

type BalanceEntry struct {
	AccountID uint    `json:"account_id"`
	Balance   float64 `json:"balance"`
}

// SetBalances records several balances for the same day at once, e.g. a
// monthly check-in of every account.
func SetBalances(ctx context.Context, date time.Time, entries []BalanceEntry) error {
	db := database.From(ctx)
	if len(entries) == 0 {
		return apierr.Invalidf("no balances given")
	}
	return db.Transaction(func(tx *gorm.DB) error {
		for _, entry := range entries {
			if err := accountExists(ctx, tx, entry.AccountID); err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return apierr.Invalidf("account %d not found", entry.AccountID)
				}
				return err
			}
			if err := setBalance(ctx, tx, entry.AccountID, date, entry.Balance); err != nil {
				return err
			}
		}
		return nil
	})
}

func setBalance(ctx context.Context, tx *gorm.DB, accountID uint, date time.Time, balance float64) error {
	snapshot := AccountBalance{AccountID: accountID, Date: date, Balance: roundCents(balance)}
	if err := tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "account_id"}, {Name: "date"}},
		DoUpdates: clause.AssignmentColumns([]string{"balance", "updated_at"}),
	}).Omit(clause.Associations).Create(&snapshot).Error; err != nil {
		return err
	}
	return refreshCachedBalance(ctx, tx, accountID)
}

func DeleteBalance(ctx context.Context, accountID, balanceID uint) error {
	db := database.From(ctx)
	return db.Transaction(func(tx *gorm.DB) error {
		res := tx.Unscoped().Scopes(database.Owned(ctx)).Where("account_id = ?", accountID).Delete(&AccountBalance{}, balanceID)
		if err := database.Affected(res); err != nil {
			return err
		}
		return refreshCachedBalance(ctx, tx, accountID)
	})
}

func refreshCachedBalance(ctx context.Context, tx *gorm.DB, accountID uint) error {
	var latest AccountBalance
	balance := 0.0
	err := tx.Scopes(database.Owned(ctx)).Where("account_id = ?", accountID).Order("date DESC").First(&latest).Error
	if err == nil {
		balance = latest.Balance
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return tx.Scopes(database.Owned(ctx)).Model(&Account{}).Where("id = ?", accountID).Update("current_balance", balance).Error
}

// ---- Transactions ----

func ListTransactions(ctx context.Context, accountID uint) ([]AccountTransaction, error) {
	db := database.From(ctx)
	if err := accountExists(ctx, db, accountID); err != nil {
		return nil, err
	}
	var transactions []AccountTransaction
	if err := db.Scopes(database.Owned(ctx)).Where("account_id = ?", accountID).Order("date DESC, id DESC").Find(&transactions).Error; err != nil {
		return nil, err
	}
	return transactions, nil
}

type TransactionInput struct {
	Kind   TransactionKind `json:"kind"`
	Amount float64         `json:"amount"`
	Date   time.Time       `json:"-"`
	Note   string          `json:"note"`
	// UpdateBalance also moves the account balance by the amount (deposit adds,
	// withdrawal subtracts), recorded as a snapshot on the transaction's date.
	// Both writes happen in one DB transaction, so a failure leaves neither.
	UpdateBalance bool `json:"update_balance"`
}

func CreateTransaction(ctx context.Context, accountID uint, input TransactionInput) (*AccountTransaction, error) {
	db := database.From(ctx)
	if input.Kind == "" {
		input.Kind = TransactionDeposit
	}
	if !input.Kind.Valid() {
		return nil, apierr.Invalidf("kind must be deposit or withdrawal")
	}
	if input.Amount <= 0 {
		return nil, apierr.Invalidf("amount must be positive")
	}
	transaction := AccountTransaction{
		AccountID: accountID,
		Kind:      input.Kind,
		Amount:    roundCents(input.Amount),
		Date:      input.Date,
		Note:      strings.TrimSpace(input.Note),
	}
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := accountExists(ctx, tx, accountID); err != nil {
			return err
		}
		if err := tx.Omit(clause.Associations).Create(&transaction).Error; err != nil {
			return err
		}
		if !input.UpdateBalance {
			return nil
		}
		return applyTransactionToBalance(ctx, tx, accountID, transaction)
	})
	if err != nil {
		return nil, err
	}
	return &transaction, nil
}

// applyTransactionToBalance records latest balance +/- the transaction amount
// as a snapshot on the transaction's date. Only allowed on or after the latest
// snapshot: a back-dated adjustment would be overwritten by the later one.
func applyTransactionToBalance(ctx context.Context, tx *gorm.DB, accountID uint, transaction AccountTransaction) error {
	var latest AccountBalance
	current := 0.0
	err := tx.Scopes(database.Owned(ctx)).Where("account_id = ?", accountID).Order("date DESC").First(&latest).Error
	switch {
	case err == nil:
		if transaction.Date.Format(time.DateOnly) < latest.Date.Format(time.DateOnly) {
			return apierr.Invalidf("cannot update the balance from a transaction before the latest balance (%s)", latest.Date.Format(time.DateOnly))
		}
		current = latest.Balance
	case !errors.Is(err, gorm.ErrRecordNotFound):
		return err
	}
	delta := transaction.Amount
	if transaction.Kind == TransactionWithdrawal {
		delta = -delta
	}
	return setBalance(ctx, tx, accountID, transaction.Date, current+delta)
}

func DeleteTransaction(ctx context.Context, accountID, transactionID uint) error {
	db := database.From(ctx)
	return database.Affected(db.Scopes(database.Owned(ctx)).Where("account_id = ?", accountID).Delete(&AccountTransaction{}, transactionID))
}
