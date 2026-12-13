package db

import "errors"

// ErrInvalidUserID indicates a zero or negative database user ID.
var ErrInvalidUserID = errors.New("db: invalid user id")

// UserID is a nominal, validated database user primary key.
type UserID struct {
	id int64
}

// NewUserID constructs a validated UserID, rejecting non-positive IDs.
func NewUserID(id int64) (UserID, error) {
	if id <= 0 {
		return UserID{}, ErrInvalidUserID
	}
	return UserID{id: id}, nil
}

// Int64 returns the underlying positive row ID, or 0 if invalid.
func (u UserID) Int64() int64 {
	return u.id
}

// Valid reports whether u represents a valid positive user ID.
func (u UserID) Valid() bool {
	return u.id > 0
}
