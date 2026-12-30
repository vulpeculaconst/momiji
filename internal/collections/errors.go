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
	// ErrItemAlreadyPresent indicates the target collection already contains the item.
	ErrItemAlreadyPresent = errors.New("collections: item already present in target collection")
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
	// ErrChildrenLimitReached indicates the parent collection has reached the maximum number of direct child collections.
	ErrChildrenLimitReached = errors.New("collections: child collection limit reached")
	// ErrChildrenReorderMismatch indicates the provided child IDs do not match the collection's current direct children.
	ErrChildrenReorderMismatch = errors.New("collections: child reorder list mismatch")
	// ErrPositionChildOnly indicates position updates are only valid on non-root child collections.
	ErrPositionChildOnly = errors.New("collections: position is only valid on child collections")
	// ErrMaxDepthExceeded indicates creating or attaching a child would exceed MaxCollectionDepth.
	ErrMaxDepthExceeded = errors.New("collections: maximum collection tree depth exceeded")
	// ErrCycleDetected indicates attaching a collection under itself or one of its descendants would create a cycle.
	ErrCycleDetected = errors.New("collections: tree cycle detected")
	// ErrMoveRequiresSameOwner indicates moving a collection into a parent owned by a different user is not allowed.
	ErrMoveRequiresSameOwner = errors.New("collections: moving a collection requires the same owner")
	// ErrItemsLimitReached indicates the collection has reached the maximum number of items.
	ErrItemsLimitReached = errors.New("collections: collection item limit reached")
	// ErrExpansionLimitExceeded indicates component expansion exceeded the per-request node cap.
	ErrExpansionLimitExceeded = errors.New("collections: component expansion limit exceeded")
	// ErrReorderMismatch indicates the provided entry IDs do not match the collection's current items.
	ErrReorderMismatch = errors.New("collections: item reorder list mismatch")
	// ErrItemPositionInvalid indicates the requested item position is out of range.
	ErrItemPositionInvalid = errors.New("collections: item position out of range")
	// ErrKanjiNotFound indicates the requested kanji entry does not exist or is not a kanji.
	ErrKanjiNotFound = errors.New("collections: kanji not found")
	// ErrInvalidGroupOrder indicates a reorder permutation split attached vocab away from their parent kanji.
	ErrInvalidGroupOrder = errors.New("collections: attached items must remain contiguous beneath parent kanji")
	// ErrMembersLimitReached indicates the collection has reached the maximum number of members.
	ErrMembersLimitReached = errors.New("collections: member limit reached")
	// ErrCannotAddOwnerAsMember indicates the collection owner cannot be added as a member.
	ErrCannotAddOwnerAsMember = errors.New("collections: cannot add owner as member")
	// ErrMemberUserUnavailable indicates the target username does not exist or the account is disabled.
	ErrMemberUserUnavailable = errors.New("collections: member user unavailable")
	// ErrImportLimitExceeded indicates an imported deck exceeds collection or total item caps.
	ErrImportLimitExceeded = errors.New("collections: import limit exceeded")
)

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
