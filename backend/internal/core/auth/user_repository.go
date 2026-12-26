package auth

import (
	"context"

	"be-simpletracker/internal/core/auth/models"
	"be-simpletracker/internal/database"
)

// FindUserByUsername matches case-insensitively (usernames are unique on lower(username)).
func FindUserByUsername(ctx context.Context, username string) (models.User, error) {
	var user models.User
	if err := database.From(ctx).Where("lower(username) = lower(?)", username).First(&user).Error; err != nil {
		return models.User{}, err
	}
	return user, nil
}

// FindUserByID returns a live (not soft-deleted) user. Disabled users are returned; callers
// decide what disabled means for them.
func FindUserByID(ctx context.Context, id uint) (models.User, error) {
	var user models.User
	if err := database.From(ctx).First(&user, id).Error; err != nil {
		return models.User{}, err
	}
	return user, nil
}
