package accounts

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"be-simpletracker/internal/clock"
	"be-simpletracker/internal/core/auth"
	"be-simpletracker/internal/core/auth/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrInvalidCredentials  = errors.New("invalid username or password")
	ErrUsernameExists      = errors.New("username already exists")
	ErrPasswordHash        = errors.New("failed to hash password")
	ErrUserCreation        = errors.New("failed to create user")
	ErrTokenGeneration     = errors.New("failed to generate token")
	ErrInvalidBirthYear    = errors.New("birth_year must be between 1900 and the current year")
	ErrInvalidProfileColor = errors.New("profile_color must be a hex colour like #d4d4d8")
)

var profileColorPattern = regexp.MustCompile(`^#[0-9a-f]{6}$`)

var dummyPasswordHash = func() []byte {
	hash, err := bcrypt.GenerateFromPassword([]byte("invalid-login-password"), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	return hash
}()

// TokenGenerator signs a session token for a stored user (see auth.GenerateToken).
type TokenGenerator func(models.User) (string, error)

type AuthService struct {
	generateToken TokenGenerator
}

type RegisterInput struct {
	Username string
	Password string
	Email    string
}

type LoginInput struct {
	Username string
	Password string
}

type AuthResult struct {
	Token string
	User  models.User
}

func NewAuthService(generateToken TokenGenerator) *AuthService {
	return &AuthService{generateToken: generateToken}
}

func (s *AuthService) Register(ctx context.Context, input RegisterInput) (AuthResult, error) {
	username, err := NormalizeUsername(input.Username)
	if err != nil {
		return AuthResult{}, err
	}
	input.Username = username
	if err := ValidatePassword(input.Password); err != nil {
		return AuthResult{}, err
	}
	if err := checkUsernameFree(ctx, input.Username); err != nil {
		return AuthResult{}, err
	}

	hash, err := hashPassword(input.Password)
	if err != nil {
		return AuthResult{}, err
	}

	user := models.User{
		Username: input.Username,
		Password: hash,
		Email:    input.Email,
	}
	if err := createNewUser(ctx, &user); err != nil {
		return AuthResult{}, err
	}

	return s.issueSession(user)
}

// checkUsernameFree returns ErrUsernameExists if a user has that name. Separate from
// createNewUser so Register can refuse a taken name before it spends a bcrypt.
func checkUsernameFree(ctx context.Context, username string) error {
	_, err := auth.FindUserByUsername(ctx, username)
	if err == nil {
		return ErrUsernameExists
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return nil
}

func createNewUser(ctx context.Context, user *models.User) error {
	err := CreateUser(ctx, user)
	if errors.Is(err, ErrUsernameTaken) {
		return ErrUsernameExists
	}
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUserCreation, err)
	}
	return nil
}

// issueSession signs a token for user and returns both, without the password hash.
func (s *AuthService) issueSession(user models.User) (AuthResult, error) {
	token, err := s.generateToken(user)
	if err != nil {
		return AuthResult{}, fmt.Errorf("%w: %v", ErrTokenGeneration, err)
	}
	user.Password = ""
	return AuthResult{Token: token, User: user}, nil
}

// LoginFailure is an ErrInvalidCredentials with what the audit log needs: the account, when
// the username exists (0 otherwise; the attempted name is never recorded), and why.
type LoginFailure struct {
	UserID uint
	Reason string // unknown_user, wrong_password, no_password, disabled
}

func (f *LoginFailure) Error() string { return ErrInvalidCredentials.Error() + " (" + f.Reason + ")" }
func (f *LoginFailure) Unwrap() error { return ErrInvalidCredentials }

func (s *AuthService) Login(ctx context.Context, input LoginInput) (AuthResult, error) {
	user, err := auth.FindUserByUsername(ctx, input.Username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			_ = bcrypt.CompareHashAndPassword(dummyPasswordHash, []byte(input.Password))
			return AuthResult{}, &LoginFailure{Reason: "unknown_user"}
		}
		return AuthResult{}, err
	}
	// An account created by the admin has no password until its setup link is used. Compare
	// against the dummy hash anyway so it answers in the same time as any other failure.
	if user.Password == "" {
		_ = bcrypt.CompareHashAndPassword(dummyPasswordHash, []byte(input.Password))
		return AuthResult{}, &LoginFailure{UserID: user.ID, Reason: "no_password"}
	}
	// No byte limit here: a password set before the 72-byte rule may be longer (bcrypt compares
	// its first 72 bytes, as it did when hashing). The 72-byte rule applies to new passwords.
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		return AuthResult{}, &LoginFailure{UserID: user.ID, Reason: "wrong_password"}
	}
	// Checked after the password so a disabled account answers exactly like a wrong password.
	if user.DisabledAt != nil {
		return AuthResult{}, &LoginFailure{UserID: user.ID, Reason: "disabled"}
	}

	return s.issueSession(user)
}

func (s *AuthService) CurrentUser(ctx context.Context, userID uint) (models.User, error) {
	user, err := auth.FindUserByID(ctx, userID)
	if err != nil {
		return models.User{}, err
	}
	user.Password = ""
	return user, nil
}

// UpdateProfileColor stores the avatar colour as lowercase #rrggbb.
func (s *AuthService) UpdateProfileColor(ctx context.Context, userID uint, color string) (models.User, error) {
	color = strings.ToLower(color)
	if !profileColorPattern.MatchString(color) {
		return models.User{}, ErrInvalidProfileColor
	}
	user, err := UpdateUserProfileColor(ctx, userID, color)
	if err != nil {
		return models.User{}, err
	}
	user.Password = ""
	return user, nil
}

func (s *AuthService) UpdateBirthYear(ctx context.Context, userID uint, birthYear int) (models.User, error) {
	currentYear := clock.Now().Year()
	if birthYear < 1900 || birthYear > currentYear {
		return models.User{}, ErrInvalidBirthYear
	}
	user, err := UpdateUserBirthYear(ctx, userID, &birthYear)
	if err != nil {
		return models.User{}, err
	}
	user.Password = ""
	return user, nil
}
