package authz

// RequireAuthenticatedAllowPasswordChange requires an authenticated user or system caller,
// allowing accounts flagged with MustChangePassword (used for /me, /me/password, /auth/logout).
func RequireAuthenticatedAllowPasswordChange(p Principal) error {
	if p.IsSystem {
		return nil
	}
	if !p.IsAuthenticated || !p.UserID.Valid() {
		return ErrUnauthenticated
	}
	return nil
}

// RequireAuthenticated requires an authenticated user (or system caller) whose password
// does not need immediate rotation.
func RequireAuthenticated(p Principal) error {
	if p.IsSystem {
		return nil
	}
	if !p.IsAuthenticated || !p.UserID.Valid() {
		return ErrUnauthenticated
	}
	if p.MustChangePassword {
		return ErrPasswordChangeRequired
	}
	return nil
}

// CanReadCanonicalLexicon authorizes reading canonical radicals and kanji.
// Unauthenticated requests are allowed only when publicLexiconRead is true.
func CanReadCanonicalLexicon(p Principal, publicLexiconRead bool) error {
	if p.IsSystem {
		return nil
	}
	if !p.IsAuthenticated {
		if publicLexiconRead {
			return nil
		}
		return ErrUnauthenticated
	}
	if !p.UserID.Valid() {
		return ErrUnauthenticated
	}
	if p.MustChangePassword {
		return ErrPasswordChangeRequired
	}
	return nil
}

// CanWriteCanonicalLexicon authorizes creating, updating, or deleting canonical lexicon entries.
func CanWriteCanonicalLexicon(p Principal) error {
	if err := RequireAuthenticated(p); err != nil {
		return err
	}
	if p.IsSystem || p.GlobalRole == RoleCurator || p.GlobalRole == RoleAdmin {
		return nil
	}
	return ErrForbidden
}

// CanTriggerLexiconSync authorizes triggering a canonical lexicon sync job.
// Authentication and role checks run before enableJobsAPI so unprivileged callers cannot probe server flags.
func CanTriggerLexiconSync(p Principal, enableJobsAPI bool) error {
	if err := RequireAuthenticated(p); err != nil {
		return err
	}
	if !p.IsSystem && p.GlobalRole != RoleAdmin {
		return ErrForbidden
	}
	if !enableJobsAPI && !p.IsSystem {
		return ErrForbidden
	}
	return nil
}

// CanReadJob authorizes viewing a job run.
// System jobs (ownerUserID == nil) require admin/system; user-owned jobs allow owner or admin/system.
func CanReadJob(p Principal, ownerUserID *int64) error {
	if err := RequireAuthenticated(p); err != nil {
		return err
	}
	if p.IsSystem || p.GlobalRole == RoleAdmin {
		return nil
	}
	if ownerUserID != nil && *ownerUserID == p.UserID.Int64() {
		return nil
	}
	return ErrForbidden
}

// CanCancelJob authorizes cancelling a job run.
// Ownership/role is checked before enableJobsAPI.
func CanCancelJob(p Principal, ownerUserID *int64, enableJobsAPI bool) error {
	if err := CanReadJob(p, ownerUserID); err != nil {
		return err
	}
	if !enableJobsAPI && !p.IsSystem {
		return ErrForbidden
	}
	return nil
}

// CanManageUsers authorizes viewing and managing user accounts and reset links.
func CanManageUsers(p Principal) error {
	if err := RequireAuthenticated(p); err != nil {
		return err
	}
	if p.IsSystem || p.GlobalRole == RoleAdmin {
		return nil
	}
	return ErrForbidden
}

// CanManageInvites authorizes listing, creating, and revoking registration invites.
func CanManageInvites(p Principal) error {
	if err := RequireAuthenticated(p); err != nil {
		return err
	}
	if p.IsSystem || p.GlobalRole == RoleAdmin {
		return nil
	}
	return ErrForbidden
}

// EffectiveCapabilities computes the ordered list of capabilities granted to p for UI ergonomics.
func EffectiveCapabilities(p Principal, enableJobsAPI bool) []Capability {
	if err := RequireAuthenticated(p); err != nil {
		return []Capability{}
	}

	caps := []Capability{CapLexiconRead}
	if p.IsSystem || p.GlobalRole == RoleCurator || p.GlobalRole == RoleAdmin {
		caps = append(caps, CapLexiconWrite, CapCollectionsPublish)
	}
	if p.IsSystem || p.GlobalRole == RoleAdmin {
		caps = append(caps, CapJobsRead, CapAdminUsers, CapAdminInvites)
		if enableJobsAPI || p.IsSystem {
			caps = append(caps, CapLexiconSync, CapJobsCancel)
		}
	}
	return caps
}
