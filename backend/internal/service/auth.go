package service

import (
	"context"
	"crypto/rand"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/example/playlab-paud/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials  = errors.New("invalid email or password")
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
	ErrInvalidAccessToken  = errors.New("invalid access token")
)

type AuthRepository interface {
	CreateParent(ctx context.Context, input models.RegisterParentInput, passwordHash string) (models.Parent, error)
	ParentByEmail(ctx context.Context, email string) (models.ParentCredential, error)
	ParentByID(ctx context.Context, parentID string) (models.Parent, error)
	CreateSession(ctx context.Context, parentID string, refreshTokenHash string, expiresAt time.Time) (models.ParentSession, error)
	SessionByHash(ctx context.Context, refreshTokenHash string) (models.ParentSession, error)
	RotateSession(ctx context.Context, sessionID string, refreshTokenHash string, expiresAt time.Time) (models.ParentSession, error)
	DeleteSessionByHash(ctx context.Context, refreshTokenHash string) error
}

type AuthService struct {
	repo       AuthRepository
	localStore *LocalStore
	secret     []byte
}

func NewAuthService(repo AuthRepository, localStore *LocalStore, secret string) *AuthService {
	secret = strings.TrimSpace(secret)
	if secret == "" {
		secret = "playlab-local-dev-secret-change-me"
	}

	return &AuthService{repo: repo, localStore: localStore, secret: []byte(secret)}
}

func (s *AuthService) RegisterParent(ctx context.Context, input models.RegisterParentInput) (models.Parent, error) {
	if s.repo == nil {
		return s.localStore.ParentProfile(), nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return models.Parent{}, err
	}

	parent, err := s.repo.CreateParent(ctx, models.RegisterParentInput{
		FullName: strings.TrimSpace(input.FullName),
		Email:    strings.TrimSpace(strings.ToLower(input.Email)),
		Password: input.Password,
	}, string(hash))
	if shouldUseFallback(err) {
		return s.localStore.ParentProfile(), nil
	}

	return parent, err
}

func (s *AuthService) LoginParent(ctx context.Context, input models.LoginParentInput) (models.Parent, models.AuthTokens, error) {
	if s.repo == nil {
		parent := s.localStore.ParentProfile()
		return parent, s.fallbackTokens(parent), nil
	}

	parent, err := s.repo.ParentByEmail(ctx, input.Email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Parent{}, models.AuthTokens{}, ErrInvalidCredentials
		}
		if shouldUseFallback(err) {
			parent := s.localStore.ParentProfile()
			return parent, s.fallbackTokens(parent), nil
		}
		return models.Parent{}, models.AuthTokens{}, err
	}

	if bcrypt.CompareHashAndPassword([]byte(parent.PasswordHash), []byte(input.Password)) != nil {
		return models.Parent{}, models.AuthTokens{}, ErrInvalidCredentials
	}

	tokens, err := s.issueTokens(ctx, parent.Parent)
	if err != nil {
		return models.Parent{}, models.AuthTokens{}, err
	}

	return parent.Parent, tokens, nil
}

func (s *AuthService) RefreshToken(ctx context.Context, rawRefreshToken string) (models.AuthTokens, error) {
	if s.repo == nil {
		tokens := s.fallbackTokens(s.localStore.ParentProfile())
		tokens.RefreshToken = ""
		return tokens, nil
	}

	refreshHash := hashToken(strings.TrimSpace(rawRefreshToken))
	session, err := s.repo.SessionByHash(ctx, refreshHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.AuthTokens{}, ErrInvalidRefreshToken
		}
		return models.AuthTokens{}, err
	}

	if time.Now().After(session.ExpiresAt) {
		return models.AuthTokens{}, ErrInvalidRefreshToken
	}

	parent, err := s.repo.ParentByID(ctx, session.ParentID)
	if err != nil {
		return models.AuthTokens{}, err
	}

	refreshToken, err := randomToken(32)
	if err != nil {
		return models.AuthTokens{}, err
	}

	newExpiry := time.Now().Add(7 * 24 * time.Hour)
	refreshTokenValue := "pl_rt_" + refreshToken
	if _, err := s.repo.RotateSession(ctx, session.ID, hashToken(refreshTokenValue), newExpiry); err != nil {
		return models.AuthTokens{}, err
	}

	accessToken, err := s.issueAccessToken(parent)
	if err != nil {
		return models.AuthTokens{}, err
	}

	return models.AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshTokenValue,
		TokenType:    "Bearer",
		ExpiresIn:    3600,
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, rawRefreshToken string) error {
	if s.repo == nil {
		return nil
	}
	if strings.TrimSpace(rawRefreshToken) == "" {
		return ErrInvalidRefreshToken
	}

	err := s.repo.DeleteSessionByHash(ctx, hashToken(strings.TrimSpace(rawRefreshToken)))
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidRefreshToken
	}
	return err
}

func (s *AuthService) issueTokens(ctx context.Context, parent models.Parent) (models.AuthTokens, error) {
	refreshToken, err := randomToken(32)
	if err != nil {
		return models.AuthTokens{}, err
	}
	accessToken, err := s.issueAccessToken(parent)
	if err != nil {
		return models.AuthTokens{}, err
	}

	expiresAt := time.Now().Add(7 * 24 * time.Hour)
	refreshTokenValue := "pl_rt_" + refreshToken
	if _, err := s.repo.CreateSession(ctx, parent.ID, hashToken(refreshTokenValue), expiresAt); err != nil {
		return models.AuthTokens{}, err
	}

	return models.AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshTokenValue,
		TokenType:    "Bearer",
		ExpiresIn:    3600,
	}, nil
}

func (s *AuthService) AuthenticateAccessToken(rawToken string) (models.Parent, error) {
	claims, err := s.parseAccessToken(rawToken)
	if err != nil {
		return models.Parent{}, err
	}

	return models.Parent{
		ID:       claims.ParentID,
		FullName: claims.FullName,
		Email:    claims.Email,
	}, nil
}

func (s *AuthService) issueAccessToken(parent models.Parent) (string, error) {
	claims := models.AccessTokenClaims{
		ParentID: parent.ID,
		FullName: parent.FullName,
		Email:    parent.Email,
		Expires:  time.Now().Add(time.Hour).Unix(),
		IssuedAt: time.Now().Unix(),
	}

	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	encoded := base64.RawURLEncoding.EncodeToString(payload)
	signature := s.sign(encoded)
	return "pl_at_" + encoded + "." + signature, nil
}

func (s *AuthService) parseAccessToken(rawToken string) (models.AccessTokenClaims, error) {
	token := strings.TrimSpace(rawToken)
	token = strings.TrimPrefix(token, "Bearer ")
	token = strings.TrimPrefix(token, "bearer ")
	token = strings.TrimPrefix(token, "pl_at_")

	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return models.AccessTokenClaims{}, ErrInvalidAccessToken
	}

	if !hmac.Equal([]byte(parts[1]), []byte(s.sign(parts[0]))) {
		return models.AccessTokenClaims{}, ErrInvalidAccessToken
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return models.AccessTokenClaims{}, ErrInvalidAccessToken
	}

	var claims models.AccessTokenClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return models.AccessTokenClaims{}, ErrInvalidAccessToken
	}

	if claims.ParentID == "" || claims.Email == "" || time.Now().Unix() >= claims.Expires {
		return models.AccessTokenClaims{}, ErrInvalidAccessToken
	}

	return claims, nil
}

func (s *AuthService) sign(value string) string {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(value))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func randomToken(size int) (string, error) {
	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func hashToken(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func (s *AuthService) fallbackTokens(parent models.Parent) models.AuthTokens {
	accessToken, err := s.issueAccessToken(parent)
	if err != nil {
		accessToken = "pl_at_local-dev-token"
	}

	return models.AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: "pl_rt_local-dev-token",
		TokenType:    "Bearer",
		ExpiresIn:    3600,
	}
}
