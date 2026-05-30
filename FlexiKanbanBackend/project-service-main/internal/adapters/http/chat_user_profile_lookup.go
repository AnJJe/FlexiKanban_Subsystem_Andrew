package http

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/google/uuid"
)

type ChatUserProfile struct {
	DisplayName string
	AvatarURL   string
	SafeMode    bool
}

type ChatUserProfileLookup interface {
	LookupChatUserProfile(ctx context.Context, userID uuid.UUID) (ChatUserProfile, bool, error)
}

type DBChatUserProfileLookup struct {
	db *sql.DB
}

func NewDBChatUserProfileLookup(db *sql.DB) *DBChatUserProfileLookup {
	if db == nil {
		return nil
	}
	return &DBChatUserProfileLookup{db: db}
}

func (l *DBChatUserProfileLookup) LookupChatUserProfile(ctx context.Context, userID uuid.UUID) (ChatUserProfile, bool, error) {
	if l == nil || l.db == nil || userID == uuid.Nil {
		return ChatUserProfile{}, false, nil
	}

	var (
		profile ChatUserProfile
		avatar  sql.NullString
	)
	err := l.db.QueryRowContext(ctx, `
		SELECT name, avatar_url, safe_mode
		FROM users
		WHERE id = $1
	`, userID).Scan(&profile.DisplayName, &avatar, &profile.SafeMode)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ChatUserProfile{}, false, nil
		}
		return ChatUserProfile{}, false, err
	}

	profile.DisplayName = strings.TrimSpace(profile.DisplayName)
	if avatar.Valid {
		profile.AvatarURL = strings.TrimSpace(avatar.String)
	}
	return profile, true, nil
}
