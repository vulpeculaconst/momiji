package collections

import (
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrInvalidID indicates a public identifier is syntactically invalid.
	ErrInvalidID = errors.New("collections: invalid public id")
	// ErrInvalidCursor indicates a pagination cursor is malformed or incompatible with the query.
	ErrInvalidCursor = errors.New("collections: invalid pagination cursor")
	// ErrItemNotFound indicates the requested item is not present in the collection.
	ErrItemNotFound = errors.New("collections: item not found")
	// ErrMemberNotFound indicates the requested member does not exist on the collection.
	ErrMemberNotFound = errors.New("collections: member not found")
	// ErrSubscriptionNotFound indicates the caller has no subscription to remove.
	ErrSubscriptionNotFound = errors.New("collections: subscription not found")

	// ErrCannotSubscribeOwn indicates the collection owner attempted to subscribe to their own collection.
	ErrCannotSubscribeOwn = errors.New("collections: cannot subscribe to own collection")
	// ErrMemberAlreadyExists indicates the target user is already a member of the collection.
	ErrMemberAlreadyExists = errors.New("collections: member already exists")

	// ErrCollectionLimitReached indicates the caller has reached the maximum number of owned root collections.
	ErrCollectionLimitReached = errors.New("collections: owned collection limit reached")
	// ErrUnitsCourseOnly indicates unit operations require a root course collection.
	ErrUnitsCourseOnly = errors.New("collections: units require a root course collection")
	// ErrUnitsLimitReached indicates the course has reached the maximum number of units.
	ErrUnitsLimitReached = errors.New("collections: course unit limit reached")
	// ErrUnitsReorderMismatch indicates the provided unit IDs do not match the course's current units.
	ErrUnitsReorderMismatch = errors.New("collections: unit reorder list mismatch")
	// ErrPositionUnitOnly indicates position updates are only valid on child course units.
	ErrPositionUnitOnly = errors.New("collections: position is only valid on child course units")
	// ErrUnitPositionInvalid indicates the requested unit position is out of range.
	ErrUnitPositionInvalid = errors.New("collections: unit position out of range")
	// ErrItemsDeckOnly indicates item operations require a deck or course unit, not a course container.
	ErrItemsDeckOnly = errors.New("collections: items require a deck or course unit")
	// ErrItemsLimitReached indicates the deck or unit has reached the maximum number of items.
	ErrItemsLimitReached = errors.New("collections: collection item limit reached")
	// ErrCourseItemsLimitReached indicates the course has reached the maximum total items across all units.
	ErrCourseItemsLimitReached = errors.New("collections: course total item limit reached")
	// ErrExpansionLimitExceeded indicates component expansion exceeded the per-request node cap.
	ErrExpansionLimitExceeded = errors.New("collections: component expansion limit exceeded")
	// ErrReorderMismatch indicates the provided entry IDs do not match the collection's current items.
	ErrReorderMismatch = errors.New("collections: item reorder list mismatch")
	// ErrItemPositionInvalid indicates the requested item position is out of range.
	ErrItemPositionInvalid = errors.New("collections: item position out of range")
	// ErrMembersLimitReached indicates the collection has reached the maximum number of members.
	ErrMembersLimitReached = errors.New("collections: member limit reached")
	// ErrCannotAddOwnerAsMember indicates the collection owner cannot be added as a member.
	ErrCannotAddOwnerAsMember = errors.New("collections: cannot add owner as member")
	// ErrMemberUserUnavailable indicates the target username does not exist or the account is disabled.
	ErrMemberUserUnavailable = errors.New("collections: member user unavailable")
)

// RateLimitError indicates a per-user or per-IP rate limit was exceeded.
type RateLimitError struct {
	RetryAfterSeconds int
}

func (e *RateLimitError) Error() string {
	return fmt.Sprintf("collections: rate limit exceeded (retry after %ds)", max(1, e.RetryAfterSeconds))
}

// ValidationIssue describes a single domain validation failure.
type ValidationIssue struct {
	Field  string
	Code   string
	Params map[string]any
}

// ValidationError carries one or more domain validation issues.
type ValidationError struct {
	Issues []ValidationIssue
}

func (e *ValidationError) Error() string {
	if e == nil || len(e.Issues) == 0 {
		return "collections: validation failed"
	}
	parts := make([]string, 0, len(e.Issues))
	for _, iss := range e.Issues {
		if iss.Field != "" {
			parts = append(parts, fmt.Sprintf("%s: %s", iss.Field, iss.Code))
		} else {
			parts = append(parts, iss.Code)
		}
	}
	return "collections: validation failed: " + strings.Join(parts, "; ")
}
