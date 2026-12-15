package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	db "github.com/blacerxd/cleaning-service/internal/db/sqlc"
	"github.com/blacerxd/cleaning-service/middlewares"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/crypto/bcrypt"
)

type TokenPair struct {
	AccessToken  string
	RefreshToken string
}
type Service struct {
	repository *Repository
	secret     string
}

func NewService(r *Repository, secret string) *Service {
	return &Service{
		repository: r,
		secret:     secret,
	}
}

var ErrInvalidAccount = errors.New("invalid email or password")

func HashPassword(password string) (string, error) {
	hashPass, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashPass), nil
}

func CheckPassword(hashPassword, password string) error {
	if err := bcrypt.CompareHashAndPassword([]byte(hashPassword), []byte(password)); err != nil {
		return fmt.Errorf("invalid password %w", err)
	}
	return nil
}

func (s *Service) GetByEmail(ctx context.Context, email string) (db.Account, error) {
	if email == "" {
		return db.Account{}, fmt.Errorf("email is empty")
	}
	user, err := s.repository.GetByEmail(ctx, email)
	if err != nil {
		return db.Account{}, err
	}
	if !user.IsActive {
		return db.Account{}, ErrInvalidAccount
	}

	return user, nil
}

func (s *Service) Login(ctx context.Context, email, password string) (TokenPair, error) {
	if email == "" || password == "" {
		return TokenPair{}, fmt.Errorf("email or password is empty")
	}

	account, err := s.GetByEmail(ctx, email)
	if errors.Is(err, ErrInvalidAccount) {
		return TokenPair{}, fmt.Errorf("invalid email or password %w", err)
	}
	if err != nil {
		return TokenPair{}, err
	}
	if err := CheckPassword(account.PassHash, password); err != nil {
		return TokenPair{}, fmt.Errorf("invalid password or email: %w", ErrInvalidAccount)
	}
	generateAccessToken, err := middlewares.GenerateToken(account.ID, string(account.Role), s.secret, "access")
	if err != nil {
		return TokenPair{}, err
	}
	generateRefreshToken, err := middlewares.GenerateToken(account.ID, string(account.Role), s.secret, "refresh")
	if err != nil {
		return TokenPair{}, err
	}
	tokenHash := HashToken(generateRefreshToken)

	expiresAt := pgtype.Timestamptz{
		Time:  time.Now().Add(168 * time.Hour),
		Valid: true,
	}

	_, err = s.repository.CreateRefreshToken(ctx, account.ID, tokenHash, expiresAt)
	if err != nil {
		return TokenPair{}, err
	}
	return TokenPair{
		AccessToken:  generateAccessToken,
		RefreshToken: generateRefreshToken,
	}, nil
}

func (s *Service) Refresh(ctx context.Context, refreshToken string) (TokenPair, error) {
	parsedToken, err := middlewares.ParseToken(refreshToken, s.secret, "refresh")
	if err != nil {
		return TokenPair{}, err
	}
	tokenHash := HashToken(refreshToken)

	storedToken, err := s.repository.GetRefreshTokenByHash(ctx, tokenHash)
	if storedToken.AccountID != parsedToken.AccountID {
    	return TokenPair{}, fmt.Errorf("invalid refresh token")
	}
	if err != nil {
		return TokenPair{}, err
	}
	if storedToken.RevokedAt.Valid {
		return TokenPair{}, fmt.Errorf("refresh token revoked")
	}

	if !storedToken.ExpiresAt.Valid || time.Now().After(storedToken.ExpiresAt.Time) {
		return TokenPair{}, fmt.Errorf("refresh token expired")
	}
	if err := s.repository.RevokeRefreshToken(ctx, storedToken.ID); err != nil {
		return TokenPair{}, err
	}
	accessToken, err := middlewares.GenerateToken(parsedToken.AccountID, parsedToken.Role, s.secret, "access")
	if err != nil {
		return TokenPair{}, err
	}
	newRefreshToken, err := middlewares.GenerateToken(parsedToken.AccountID, parsedToken.Role, s.secret, "refresh")
	if err != nil {
		return TokenPair{}, err
	}
	newTokenHash := HashToken(newRefreshToken)

	newExpiresAt := pgtype.Timestamptz{
		Time:  time.Now().Add(168 * time.Hour),
		Valid: true,
	}

	_, err = s.repository.CreateRefreshToken(ctx, parsedToken.AccountID, newTokenHash, newExpiresAt)
	if err != nil {
		return TokenPair{}, err
	}

	return TokenPair{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
	}, nil
}

func HashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
