package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"middleman/internal/postgres"
	"middleman/streams/internal/domain"

	"github.com/stackus/errors"
)

// UserAccessItem represents a user's access to a stream
type UserAccessItem struct {
	ID         string
	UserID     string
	StreamID   string
	AccessType string // rental, purchase, subscription
	GrantedAt  time.Time
	ExpiresAt  *time.Time
	RevokedAt  *time.Time
}

// UserAccessRepository handles user stream access operations
type UserAccessRepository struct {
	tableName string
	db        postgres.DB
}

// NewUserAccessRepository creates a new user access repository
func NewUserAccessRepository(tableName string, db postgres.DB) UserAccessRepository {
	return UserAccessRepository{
		tableName: tableName,
		db:        db,
	}
}

// GrantAccess grants a user access to a stream
func (r UserAccessRepository) GrantAccess(
	ctx context.Context,
	userID, streamID, accessType string,
	duration time.Duration,
) error {
	const query = `
		INSERT INTO %s (
			id, user_id, stream_id, access_type,
			granted_at, expires_at
		)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (user_id, stream_id, access_type) 
		DO UPDATE SET 
			granted_at = EXCLUDED.granted_at,
			expires_at = EXCLUDED.expires_at,
			revoked_at = NULL
	`

	id := fmt.Sprintf("%s_%s_%s_%d", userID, streamID, accessType, time.Now().Unix())
	grantedAt := time.Now()
	
	var expiresAt *time.Time
	if duration > 0 {
		exp := grantedAt.Add(duration)
		expiresAt = &exp
	}

	_, err := r.db.ExecContext(ctx, r.table(query),
		id, userID, streamID, accessType,
		grantedAt, expiresAt,
	)
	return errors.Wrap(err, "granting user access")
}

// RevokeAccess revokes a user's access to a stream
func (r UserAccessRepository) RevokeAccess(
	ctx context.Context,
	userID, streamID, accessType string,
) error {
	const query = `
		UPDATE %s
		SET revoked_at = $4
		WHERE user_id = $1 AND stream_id = $2 AND access_type = $3 AND revoked_at IS NULL
	`

	_, err := r.db.ExecContext(ctx, r.table(query),
		userID, streamID, accessType, time.Now(),
	)
	return errors.Wrap(err, "revoking user access")
}

// HasAccess checks if a user has active access to a stream
func (r UserAccessRepository) HasAccess(
	ctx context.Context,
	userID, streamID string,
) (bool, error) {
	const query = `
		SELECT COUNT(*)
		FROM %s
		WHERE user_id = $1 
			AND stream_id = $2 
			AND revoked_at IS NULL
			AND (expires_at IS NULL OR expires_at > NOW())
	`

	var count int
	err := r.db.QueryRowContext(ctx, r.table(query), userID, streamID).Scan(&count)
	if err != nil {
		return false, errors.Wrap(err, "checking user access")
	}

	return count > 0, nil
}

// GetUserAccess retrieves a specific access record
func (r UserAccessRepository) GetUserAccess(
	ctx context.Context,
	userID, streamID, accessType string,
) (*UserAccessItem, error) {
	const query = `
		SELECT id, user_id, stream_id, access_type,
			granted_at, expires_at, revoked_at
		FROM %s
		WHERE user_id = $1 AND stream_id = $2 AND access_type = $3
	`

	var access UserAccessItem
	var expiresAt, revokedAt sql.NullTime

	err := r.db.QueryRowContext(ctx, r.table(query), 
		userID, streamID, accessType,
	).Scan(
		&access.ID,
		&access.UserID,
		&access.StreamID,
		&access.AccessType,
		&access.GrantedAt,
		&expiresAt,
		&revokedAt,
	)

	if err == sql.ErrNoRows {
		return nil, errors.Wrap(domain.ErrAccessDenied, "access not found")
	}
	if err != nil {
		return nil, errors.Wrap(err, "getting user access")
	}

	if expiresAt.Valid {
		access.ExpiresAt = &expiresAt.Time
	}
	if revokedAt.Valid {
		access.RevokedAt = &revokedAt.Time
	}

	return &access, nil
}

// GetUserStreams retrieves all streams a user has access to
func (r UserAccessRepository) GetUserStreams(
	ctx context.Context,
	userID string,
	limit, offset int,
) ([]*UserAccessItem, int64, error) {
	const query = `
		SELECT id, user_id, stream_id, access_type,
			granted_at, expires_at, revoked_at
		FROM %s
		WHERE user_id = $1 
			AND revoked_at IS NULL
			AND (expires_at IS NULL OR expires_at > NOW())
		ORDER BY granted_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, r.table(query), userID, limit, offset)
	if err != nil {
		return nil, 0, errors.Wrap(err, "querying user streams")
	}
	defer rows.Close()

	var items []*UserAccessItem
	for rows.Next() {
		var access UserAccessItem
		var expiresAt, revokedAt sql.NullTime

		err := rows.Scan(
			&access.ID,
			&access.UserID,
			&access.StreamID,
			&access.AccessType,
			&access.GrantedAt,
			&expiresAt,
			&revokedAt,
		)
		if err != nil {
			return nil, 0, errors.Wrap(err, "scanning user access")
		}

		if expiresAt.Valid {
			access.ExpiresAt = &expiresAt.Time
		}
		if revokedAt.Valid {
			access.RevokedAt = &revokedAt.Time
		}

		items = append(items, &access)
	}

	// Get total count
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s 
		WHERE user_id = $1 
			AND revoked_at IS NULL
			AND (expires_at IS NULL OR expires_at > NOW())
	`, r.tableName)
	
	var total int64
	err = r.db.QueryRowContext(ctx, countQuery, userID).Scan(&total)
	if err != nil {
		return nil, 0, errors.Wrap(err, "counting user streams")
	}

	return items, total, nil
}

// GetStreamUsers retrieves all users with access to a stream
func (r UserAccessRepository) GetStreamUsers(
	ctx context.Context,
	streamID string,
	limit, offset int,
) ([]*UserAccessItem, int64, error) {
	const query = `
		SELECT id, user_id, stream_id, access_type,
			granted_at, expires_at, revoked_at
		FROM %s
		WHERE stream_id = $1 
			AND revoked_at IS NULL
			AND (expires_at IS NULL OR expires_at > NOW())
		ORDER BY granted_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, r.table(query), streamID, limit, offset)
	if err != nil {
		return nil, 0, errors.Wrap(err, "querying stream users")
	}
	defer rows.Close()

	var items []*UserAccessItem
	for rows.Next() {
		var access UserAccessItem
		var expiresAt, revokedAt sql.NullTime

		err := rows.Scan(
			&access.ID,
			&access.UserID,
			&access.StreamID,
			&access.AccessType,
			&access.GrantedAt,
			&expiresAt,
			&revokedAt,
		)
		if err != nil {
			return nil, 0, errors.Wrap(err, "scanning user access")
		}

		if expiresAt.Valid {
			access.ExpiresAt = &expiresAt.Time
		}
		if revokedAt.Valid {
			access.RevokedAt = &revokedAt.Time
		}

		items = append(items, &access)
	}

	// Get total count
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s 
		WHERE stream_id = $1 
			AND revoked_at IS NULL
			AND (expires_at IS NULL OR expires_at > NOW())
	`, r.tableName)
	
	var total int64
	err = r.db.QueryRowContext(ctx, countQuery, streamID).Scan(&total)
	if err != nil {
		return nil, 0, errors.Wrap(err, "counting stream users")
	}

	return items, total, nil
}

// CleanupExpiredAccess removes expired access records
func (r UserAccessRepository) CleanupExpiredAccess(ctx context.Context) (int64, error) {
	const query = `
		DELETE FROM %s
		WHERE expires_at < NOW() OR revoked_at < NOW() - INTERVAL '30 days'
	`

	result, err := r.db.ExecContext(ctx, r.table(query))
	if err != nil {
		return 0, errors.Wrap(err, "cleaning up expired access")
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return 0, errors.Wrap(err, "getting rows affected")
	}

	return rows, nil
}

// Helper method to format table name
func (r UserAccessRepository) table(query string) string {
	return fmt.Sprintf(query, r.tableName)
}