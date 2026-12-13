package authz

import (
	"fmt"

	"github.com/vulpeculaconst/momiji/internal/db"
)

// CollectionKind identifies whether a collection is a standalone/unit deck or a parent course.
type CollectionKind string

const (
	CollectionKindDeck   CollectionKind = "deck"
	CollectionKindCourse CollectionKind = "course"
)

// ParseCollectionKind parses and validates a collection kind string.
func ParseCollectionKind(s string) (CollectionKind, error) {
	k := CollectionKind(s)
	if !k.Valid() {
		return "", fmt.Errorf("authz: invalid collection kind %q", s)
	}
	return k, nil
}

// Valid reports whether k is a supported collection kind.
func (k CollectionKind) Valid() bool {
	switch k {
	case CollectionKindDeck, CollectionKindCourse:
		return true
	default:
		return false
	}
}

// CollectionVisibility identifies whether a root collection is private or published.
type CollectionVisibility string

const (
	VisibilityPrivate   CollectionVisibility = "private"
	VisibilityPublished CollectionVisibility = "published"
)

// ParseCollectionVisibility parses and validates a collection visibility string.
func ParseCollectionVisibility(s string) (CollectionVisibility, error) {
	v := CollectionVisibility(s)
	if !v.Valid() {
		return "", fmt.Errorf("authz: invalid collection visibility %q", s)
	}
	return v, nil
}

// Valid reports whether v is a supported collection visibility.
func (v CollectionVisibility) Valid() bool {
	switch v {
	case VisibilityPrivate, VisibilityPublished:
		return true
	default:
		return false
	}
}

// CollectionMemberRole identifies a principal's explicit ReBAC membership role on a root collection.
type CollectionMemberRole string

const (
	CollectionRoleNone   CollectionMemberRole = ""
	CollectionRoleViewer CollectionMemberRole = "viewer"
	CollectionRoleEditor CollectionMemberRole = "editor"
)

// ParseCollectionMemberRole parses and validates a collection member role string ("viewer" or "editor").
func ParseCollectionMemberRole(s string) (CollectionMemberRole, error) {
	r := CollectionMemberRole(s)
	if r != CollectionRoleViewer && r != CollectionRoleEditor {
		return "", fmt.Errorf("authz: invalid collection member role %q", s)
	}
	return r, nil
}

// Valid reports whether r is an explicit member role ("viewer" or "editor").
func (r CollectionMemberRole) Valid() bool {
	return r == CollectionRoleViewer || r == CollectionRoleEditor
}

// CollectionNode captures the minimal persisted attributes needed to resolve
// effective-root access for either a root collection or a child course unit.
type CollectionNode struct {
	OwnerUserID        db.UserID
	Kind               CollectionKind
	Visibility         CollectionVisibility // Empty on child units (delegated to parent root).
	ParentCollectionID *int64
}

// CollectionAccess carries effective-root ReBAC state for a collection or child course unit.
// For child units, OwnerUserID, Visibility, and MemberRole come from the parent course (effective root).
type CollectionAccess struct {
	OwnerUserID db.UserID
	Visibility  CollectionVisibility
	MemberRole  CollectionMemberRole
	Kind        CollectionKind
	IsChildUnit bool
}

// CollectionPermissions summarizes effective UI/API permissions for a principal on a collection.
type CollectionPermissions struct {
	CanEdit             bool
	CanDelete           bool
	CanManageMembers    bool
	CanChangeVisibility bool
	CanSubscribe        bool
	CanClone            bool
}

// ResolveEffectiveRoot computes the effective-root CollectionAccess for target.
// If target is a child unit (ParentCollectionID != nil), effective OwnerUserID and Visibility
// are inherited from parent; passing a nil parent fails closed with zero owner and empty visibility.
func ResolveEffectiveRoot(target CollectionNode, parent *CollectionNode, memberRole CollectionMemberRole) CollectionAccess {
	if target.ParentCollectionID != nil {
		access := CollectionAccess{
			MemberRole:  memberRole,
			Kind:        target.Kind,
			IsChildUnit: true,
		}
		if parent != nil {
			access.OwnerUserID = parent.OwnerUserID
			access.Visibility = parent.Visibility
		}
		return access
	}
	return CollectionAccess{
		OwnerUserID: target.OwnerUserID,
		Visibility:  target.Visibility,
		MemberRole:  memberRole,
		Kind:        target.Kind,
		IsChildUnit: false,
	}
}

func isCollectionOwner(p Principal, c CollectionAccess) bool {
	return c.OwnerUserID.Valid() && p.UserID == c.OwnerUserID
}

// CanAccessOwnOverlays authorizes reading or mutating the caller's own private lexicon overlays.
func CanAccessOwnOverlays(p Principal) error {
	return RequireAuthenticated(p)
}

// CanPublishCollection authorizes publishing a collection to all authenticated users.
func CanPublishCollection(p Principal) error {
	if err := RequireAuthenticated(p); err != nil {
		return err
	}
	if p.IsSystem || p.GlobalRole == RoleCurator || p.GlobalRole == RoleAdmin {
		return nil
	}
	return ErrForbidden
}

// CanCreateCollection authorizes creating a root collection with the requested visibility.
func CanCreateCollection(p Principal, vis CollectionVisibility) error {
	if err := RequireAuthenticated(p); err != nil {
		return err
	}
	switch vis {
	case VisibilityPrivate:
		return nil
	case VisibilityPublished:
		return CanPublishCollection(p)
	default:
		return ErrForbidden
	}
}

// CanViewCollection authorizes viewing a collection or child course unit.
// Unauthorized private collections return ErrNotFound for strict 404 concealment
// (admins do not silently read other users' private collections).
func CanViewCollection(p Principal, c CollectionAccess) error {
	if err := RequireAuthenticated(p); err != nil {
		return err
	}
	if p.IsSystem {
		return nil
	}
	if c.Visibility == VisibilityPublished {
		return nil
	}
	if isCollectionOwner(p, c) {
		return nil
	}
	if c.MemberRole == CollectionRoleViewer || c.MemberRole == CollectionRoleEditor {
		return nil
	}
	return ErrNotFound
}

// CanEditCollection authorizes editing metadata, units, or items of a collection.
// Enforces CanViewCollection first so unauthorized private IDs return ErrNotFound.
func CanEditCollection(p Principal, c CollectionAccess) error {
	if err := CanViewCollection(p, c); err != nil {
		return err
	}
	if p.IsSystem || isCollectionOwner(p, c) || c.MemberRole == CollectionRoleEditor {
		return nil
	}
	if c.Visibility == VisibilityPublished && p.GlobalRole == RoleAdmin {
		return nil
	}
	return ErrForbidden
}

// CanDeleteCollection authorizes deleting a root collection or a child course unit.
// Child units follow CanEditCollection (owner, course editor, or admin on published course);
// root collections allow only owner, system, or admin on published collections.
func CanDeleteCollection(p Principal, c CollectionAccess) error {
	if err := CanViewCollection(p, c); err != nil {
		return err
	}
	if c.IsChildUnit {
		return CanEditCollection(p, c)
	}
	if p.IsSystem || isCollectionOwner(p, c) {
		return nil
	}
	if c.Visibility == VisibilityPublished && p.GlobalRole == RoleAdmin {
		return nil
	}
	return ErrForbidden
}

// CanManageCollectionMembers authorizes listing, adding, updating, or removing members on a root collection.
// Enforces 404 concealment before rejecting child units with ErrNotRootCollection.
func CanManageCollectionMembers(p Principal, c CollectionAccess) error {
	if err := CanViewCollection(p, c); err != nil {
		return err
	}
	if c.IsChildUnit {
		return ErrNotRootCollection
	}
	if p.IsSystem || isCollectionOwner(p, c) {
		return nil
	}
	if c.Visibility == VisibilityPublished && p.GlobalRole == RoleAdmin {
		return nil
	}
	return ErrForbidden
}

// CanLeaveCollection authorizes a non-owner member to remove themselves from a root collection.
// Enforces 404 concealment before rejecting child units with ErrNotRootCollection.
func CanLeaveCollection(p Principal, c CollectionAccess) error {
	if err := CanViewCollection(p, c); err != nil {
		return err
	}
	if c.IsChildUnit {
		return ErrNotRootCollection
	}
	if isCollectionOwner(p, c) {
		return ErrForbidden
	}
	if c.MemberRole == CollectionRoleViewer || c.MemberRole == CollectionRoleEditor {
		return nil
	}
	return ErrForbidden
}

// CanChangeCollectionVisibility authorizes transitioning a root collection's visibility to target.
// Enforces 404 concealment before rejecting child units with ErrNotRootCollection.
// Admins may unpublish (published -> private) for moderation; publishing requires CapCollectionsPublish.
func CanChangeCollectionVisibility(p Principal, c CollectionAccess, target CollectionVisibility) error {
	if err := CanViewCollection(p, c); err != nil {
		return err
	}
	if c.IsChildUnit {
		return ErrNotRootCollection
	}
	if !target.Valid() {
		return ErrForbidden
	}
	isAdminUnpublish := c.Visibility == VisibilityPublished && target == VisibilityPrivate && p.GlobalRole == RoleAdmin
	if !p.IsSystem && !isCollectionOwner(p, c) && !isAdminUnpublish {
		return ErrForbidden
	}
	if target == VisibilityPublished {
		return CanPublishCollection(p)
	}
	return nil
}

// CanSubscribeCollection authorizes subscribing to a root collection.
// Enforces 404 concealment before rejecting child units with ErrNotRootCollection.
// Owner self-subscription is rejected in the collection service with 409 collection.cannot_subscribe_own.
func CanSubscribeCollection(p Principal, c CollectionAccess) error {
	if err := CanViewCollection(p, c); err != nil {
		return err
	}
	if c.IsChildUnit {
		return ErrNotRootCollection
	}
	return nil
}

// CanCloneCollection authorizes cloning a deck, course, or single child unit into a new private collection.
func CanCloneCollection(p Principal, c CollectionAccess) error {
	return CanViewCollection(p, c)
}

// EffectiveCollectionPermissions computes the UI/API permission flags for p on c.
// Uses CanChangeCollectionVisibility against the opposite visibility so demoted curators
// (who can unpublish but not re-publish) and admin unpublish moderation are represented accurately.
func EffectiveCollectionPermissions(p Principal, c CollectionAccess) CollectionPermissions {
	if CanViewCollection(p, c) != nil {
		return CollectionPermissions{}
	}
	oppositeVisibility := VisibilityPublished
	if c.Visibility == VisibilityPublished {
		oppositeVisibility = VisibilityPrivate
	}
	return CollectionPermissions{
		CanEdit:             CanEditCollection(p, c) == nil,
		CanDelete:           CanDeleteCollection(p, c) == nil,
		CanManageMembers:    !c.IsChildUnit && CanManageCollectionMembers(p, c) == nil,
		CanChangeVisibility: !c.IsChildUnit && CanChangeCollectionVisibility(p, c, oppositeVisibility) == nil,
		CanSubscribe:        !c.IsChildUnit && CanSubscribeCollection(p, c) == nil && !isCollectionOwner(p, c),
		CanClone:            CanCloneCollection(p, c) == nil,
	}
}
