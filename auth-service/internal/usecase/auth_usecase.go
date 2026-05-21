package usecase

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"time"

	"auth-service/internal/domain"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthUseCase struct {
	repo      domain.UserRepository
	jwtSecret []byte
}

func NewAuthUseCase(repo domain.UserRepository) *AuthUseCase {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "supersecretkey"
	}
	return &AuthUseCase{repo: repo, jwtSecret: []byte(secret)}
}

func (uc *AuthUseCase) Register(ctx context.Context, email, phone, password, firstName, lastName string) (*domain.User, *domain.TokenPair, error) {

	if _, err := uc.repo.GetByEmail(ctx, email); err == nil {
		return nil, nil, domain.ErrEmailTaken
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, nil, fmt.Errorf("hash password: %w", err)
	}

	user := &domain.User{
		ID:           uuid.New().String(),
		Email:        email,
		Phone:        phone,
		PasswordHash: string(hash),
		FirstName:    firstName,
		LastName:     lastName,
		Role:         domain.RoleUser,
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := uc.repo.Create(ctx, user); err != nil {
		return nil, nil, fmt.Errorf("create user: %w", err)
	}

	tokens, err := uc.generateTokens(ctx, user)
	if err != nil {
		return nil, nil, err
	}

	return user, tokens, nil
}

func (uc *AuthUseCase) Login(ctx context.Context, email, password string) (*domain.User, *domain.TokenPair, error) {
	user, err := uc.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, nil, domain.ErrInvalidCredentials
	}
	if !user.IsActive {
		return nil, nil, domain.ErrUserInactive
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, nil, domain.ErrInvalidCredentials
	}

	tokens, err := uc.generateTokens(ctx, user)
	if err != nil {
		return nil, nil, err
	}
	return user, tokens, nil
}

func (uc *AuthUseCase) RefreshToken(ctx context.Context, refreshToken string) (*domain.TokenPair, error) {
	hash := hashToken(refreshToken)
	userID, err := uc.repo.GetRefreshToken(ctx, hash)
	if err != nil {
		return nil, domain.ErrTokenInvalid
	}

	user, err := uc.repo.GetByID(ctx, userID)
	if err != nil {
		return nil, domain.ErrUserNotFound
	}

	_ = uc.repo.DeleteRefreshToken(ctx, hash)

	tokens, err := uc.generateTokens(ctx, user)
	if err != nil {
		return nil, err
	}
	return tokens, nil
}

func (uc *AuthUseCase) Logout(ctx context.Context, refreshToken string) error {
	hash := hashToken(refreshToken)
	return uc.repo.DeleteRefreshToken(ctx, hash)
}

func (uc *AuthUseCase) ValidateToken(tokenStr string) (*domain.Claims, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, domain.ErrTokenInvalid
		}
		return uc.jwtSecret, nil
	})
	if err != nil || !token.Valid {
		return nil, domain.ErrTokenInvalid
	}

	mapClaims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, domain.ErrTokenInvalid
	}

	return &domain.Claims{
		UserID: mapClaims["user_id"].(string),
		Email:  mapClaims["email"].(string),
		Role:   domain.Role(mapClaims["role"].(string)),
	}, nil
}

func (uc *AuthUseCase) GetProfile(ctx context.Context, userID string) (*domain.User, error) {
	return uc.repo.GetByID(ctx, userID)
}

func (uc *AuthUseCase) generateTokens(ctx context.Context, user *domain.User) (*domain.TokenPair, error) {
	expiresAt := time.Now().Add(24 * time.Hour)

	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    string(user.Role),
		"exp":     expiresAt.Unix(),
		"iat":     time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	accessToken, err := token.SignedString(uc.jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("sign token: %w", err)
	}

	refreshToken := uuid.New().String() + "-" + uuid.New().String()
	refreshExpiry := time.Now().Add(30 * 24 * time.Hour)

	if err := uc.repo.SaveRefreshToken(ctx, user.ID, hashToken(refreshToken), refreshExpiry); err != nil {
		return nil, fmt.Errorf("save refresh token: %w", err)
	}

	return &domain.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    expiresAt,
	}, nil
}

func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return fmt.Sprintf("%x", h)
}
