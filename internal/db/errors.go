package db

import (
	"errors"
	"strings"

	"modernc.org/sqlite"
	sqlitelib "modernc.org/sqlite/lib"
)

func sqliteErrorCode(err error) (int, bool) {
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) {
		return 0, false
	}
	return sqliteErr.Code(), true
}

// IsUniqueViolation reports whether err is a SQLite UNIQUE or PRIMARY KEY constraint error.
func IsUniqueViolation(err error) bool {
	code, ok := sqliteErrorCode(err)
	if !ok {
		return false
	}
	return code == sqlitelib.SQLITE_CONSTRAINT_UNIQUE ||
		code == sqlitelib.SQLITE_CONSTRAINT_PRIMARYKEY
}

// IsUniqueViolationOn reports whether err is a SQLite UNIQUE violation mentioning colName.
func IsUniqueViolationOn(err error, colName string) bool {
	return IsUniqueViolation(err) && strings.Contains(err.Error(), colName)
}

// IsForeignKeyViolation reports whether err is a SQLite FOREIGN KEY constraint error.
// SQLite raises SQLITE_CONSTRAINT_FOREIGNKEY for invalid FK values and
// SQLITE_CONSTRAINT_TRIGGER ("FOREIGN KEY constraint failed") for ON DELETE RESTRICT.
func IsForeignKeyViolation(err error) bool {
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) {
		return false
	}
	code := sqliteErr.Code()
	if code == sqlitelib.SQLITE_CONSTRAINT_FOREIGNKEY {
		return true
	}
	return code == sqlitelib.SQLITE_CONSTRAINT_TRIGGER &&
		strings.Contains(sqliteErr.Error(), "FOREIGN KEY constraint failed")
}

// IsCheckViolation reports whether err is a SQLite CHECK constraint error.
func IsCheckViolation(err error) bool {
	code, ok := sqliteErrorCode(err)
	if !ok {
		return false
	}
	return code == sqlitelib.SQLITE_CONSTRAINT_CHECK
}
