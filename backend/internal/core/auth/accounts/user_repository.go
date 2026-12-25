package accounts

import (
	"context"
	"errors"

	"be-simpletracker/internal/core/auth"
	"be-simpletracker/internal/core/auth/models"
	"be-simpletracker/internal/database"

	"gorm.io/gorm"
)

// ErrUsernameTaken: the insert hit the case-insensitive username index (a soft-deleted user with
// that name, or a concurrent create).
var ErrUsernameTaken = errors.New("username already taken")

func CreateUser(ctx context.Context, user *models.User) error {
	if user.TokenVersion == 0 {
		user.TokenVersion = models.InitialTokenVersion
	}
	db := database.From(ctx)
	if user.Email == "" {
		// NULL, not '': accounts without an email don't collide on the email unique index.
		db = db.Omit("Email")
	}
	// In a savepoint: the request can still answer after the unique violation (B2 gotcha).
	err := database.CreateInSavepoint(db, user)
	if database.IsUniqueViolationOn(err, "idx_users_username_lower") {
		return ErrUsernameTaken
	}
	return err
}

func UpdateUserProfileColor(ctx context.Context, id uint, color string) (models.User, error) {
	result := database.From(ctx).Model(&models.User{}).Where("id = ?", id).Update("profile_color", color)
	if result.Error != nil {
		return models.User{}, result.Error
	}
	if result.RowsAffected == 0 {
		return models.User{}, gorm.ErrRecordNotFound
	}
	return auth.FindUserByID(ctx, id)
}

func UpdateUserBirthYear(ctx context.Context, id uint, birthYear *int) (models.User, error) {
	result := database.From(ctx).Model(&models.User{}).Where("id = ?", id).Update("birth_year", birthYear)
	if result.Error != nil {
		return models.User{}, result.Error
	}
	if result.RowsAffected == 0 {
		return models.User{}, gorm.ErrRecordNotFound
	}
	return auth.FindUserByID(ctx, id)
}
