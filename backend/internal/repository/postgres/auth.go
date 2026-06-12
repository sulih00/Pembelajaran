package postgres

import (
	"context"
	"time"

	"github.com/example/playlab-paud/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthRepository struct {
	db *pgxpool.Pool
}

func NewAuthRepository(db *pgxpool.Pool) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) CreateParent(ctx context.Context, input models.RegisterParentInput, passwordHash string) (models.Parent, error) {
	var parent models.Parent
	err := r.db.QueryRow(ctx, `
		insert into parents (full_name, email, password_hash)
		values ($1, lower($2), $3)
		returning id::text, full_name, email
	`, input.FullName, input.Email, passwordHash).Scan(&parent.ID, &parent.FullName, &parent.Email)
	return parent, err
}

func (r *AuthRepository) ParentByEmail(ctx context.Context, email string) (models.ParentCredential, error) {
	var parent models.ParentCredential
	err := r.db.QueryRow(ctx, `
		select id::text, full_name, email, password_hash
		from parents
		where lower(email) = lower($1)
	`, email).Scan(&parent.ID, &parent.FullName, &parent.Email, &parent.PasswordHash)
	return parent, err
}

func (r *AuthRepository) ParentByID(ctx context.Context, parentID string) (models.Parent, error) {
	var parent models.Parent
	err := r.db.QueryRow(ctx, `
		select id::text, full_name, email
		from parents
		where id::text = $1
	`, parentID).Scan(&parent.ID, &parent.FullName, &parent.Email)
	return parent, err
}

func (r *AuthRepository) GetByID(ctx context.Context, parentID string) (models.Parent, error) {
	return r.ParentByID(ctx, parentID)
}

func (r *AuthRepository) Update(ctx context.Context, parentID string, input models.ParentProfileUpdateInput) (models.Parent, error) {
	var parent models.Parent
	err := r.db.QueryRow(ctx, `
		update parents
		set
			full_name = coalesce(nullif($2, ''), full_name),
			email = coalesce(lower(nullif($3, '')), email)
		where id::text = $1
		returning id::text, full_name, email
	`, parentID, nullableStringValue(input.FullName), nullableStringValue(input.Email)).Scan(&parent.ID, &parent.FullName, &parent.Email)
	return parent, err
}

func (r *AuthRepository) CreateSession(ctx context.Context, parentID string, refreshTokenHash string, expiresAt time.Time) (models.ParentSession, error) {
	var session models.ParentSession
	err := r.db.QueryRow(ctx, `
		insert into parent_sessions (parent_id, refresh_token_hash, expires_at)
		values ($1::uuid, $2, $3)
		returning id::text, parent_id::text, refresh_token_hash, expires_at
	`, parentID, refreshTokenHash, expiresAt).Scan(&session.ID, &session.ParentID, &session.RefreshTokenHash, &session.ExpiresAt)
	return session, err
}

func (r *AuthRepository) SessionByHash(ctx context.Context, refreshTokenHash string) (models.ParentSession, error) {
	var session models.ParentSession
	err := r.db.QueryRow(ctx, `
		select id::text, parent_id::text, refresh_token_hash, expires_at
		from parent_sessions
		where refresh_token_hash = $1
	`, refreshTokenHash).Scan(&session.ID, &session.ParentID, &session.RefreshTokenHash, &session.ExpiresAt)
	return session, err
}

func (r *AuthRepository) RotateSession(ctx context.Context, sessionID string, refreshTokenHash string, expiresAt time.Time) (models.ParentSession, error) {
	var session models.ParentSession
	err := r.db.QueryRow(ctx, `
		update parent_sessions
		set refresh_token_hash = $2,
		    expires_at = $3
		where id::text = $1
		returning id::text, parent_id::text, refresh_token_hash, expires_at
	`, sessionID, refreshTokenHash, expiresAt).Scan(&session.ID, &session.ParentID, &session.RefreshTokenHash, &session.ExpiresAt)
	return session, err
}

func (r *AuthRepository) DeleteSessionByHash(ctx context.Context, refreshTokenHash string) error {
	commandTag, err := r.db.Exec(ctx, `
		delete from parent_sessions
		where refresh_token_hash = $1
	`, refreshTokenHash)
	if err != nil {
		return err
	}
	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func nullableStringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
