package dashboard

import (
	"errors"
	"fmt"
	"strings"
)

const maxShares = 32

var (
	// ErrDashboardDenied is returned when the caller cannot see the dashboard.
	ErrDashboardDenied = errors.New("dashboard access denied")
	// ErrDashboardReadOnly is returned when the caller can see the dashboard but cannot change it.
	ErrDashboardReadOnly = errors.New("dashboard is read only")
	// ErrOwnerMismatch is returned when a client tries to assign an owner other than itself.
	ErrOwnerMismatch = errors.New("dashboard owner cannot be changed")
	// ErrInvalidShare is returned when a share entry is rejected.
	ErrInvalidShare = errors.New("invalid dashboard share")
)

// Share grants one user access to a dashboard.
// Write false is view only. The share does not grant resource permissions
// beyond the user's own policy. UserID is the stable identity; Username is
// what the owner types and is updated when that account is renamed.
type Share struct {
	Username string `json:"username" yaml:"username"`
	UserID   string `json:"userId" yaml:"userId"`
	Write    bool   `json:"write" yaml:"write"`
}

// Visible reports whether the caller may see this dashboard.
// A dashboard with an empty owner and owner id is a legacy document and stays
// visible to anyone who already passed the dashboard policy check.
func Visible(cfg *Config, userID, username string) bool {
	if cfg == nil || !namedCaller(userID, username) {
		return false
	}
	if legacy(cfg) {
		return true
	}
	if personMatch(cfg.OwnerID, cfg.Owner, userID, username) {
		return true
	}
	for _, share := range cfg.Shares {
		if personMatch(share.UserID, share.Username, userID, username) {
			return true
		}
	}
	return false
}

// CanWrite reports whether the caller may change the dashboard content.
// Legacy documents (empty owner and owner id) stay editable by anyone the policy allows.
func CanWrite(cfg *Config, userID, username string) bool {
	if cfg == nil || !namedCaller(userID, username) {
		return false
	}
	if legacy(cfg) || personMatch(cfg.OwnerID, cfg.Owner, userID, username) {
		return true
	}
	for _, share := range cfg.Shares {
		if share.Write && personMatch(share.UserID, share.Username, userID, username) {
			return true
		}
	}
	return false
}

// CanDelete reports whether the caller may delete the dashboard.
// Only the owner may delete an owned dashboard. A write share cannot.
func CanDelete(cfg *Config, userID, username string) bool {
	if cfg == nil || !namedCaller(userID, username) {
		return false
	}
	return legacy(cfg) || personMatch(cfg.OwnerID, cfg.Owner, userID, username)
}

// SameShares reports whether both lists carry the same users and write flags, in order.
func SameShares(a, b []Share) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Username != b[i].Username || a[i].Write != b[i].Write {
			return false
		}
	}
	return true
}

// ApplyOwnership enforces owner and shares on a create or update.
// stored is nil on create. incoming is updated in place to the document that
// should be saved. A nil incoming share list on an owned dashboard means the
// client did not edit shares, so the stored list is kept.
// callerID is the stable user id. caller is the current username.
func ApplyOwnership(stored *Config, incoming *Config, callerID, caller string) error {
	if incoming == nil {
		return ErrDashboardDenied
	}
	callerID = strings.TrimSpace(callerID)
	caller = strings.TrimSpace(caller)
	if caller == "" {
		return ErrDashboardDenied
	}

	if stored == nil {
		incoming.Owner = caller
		incoming.OwnerID = callerID
		shares, err := sanitizeShares(incoming.Shares, caller)
		if err != nil {
			return err
		}
		incoming.Shares = shares
		return nil
	}

	if legacy(stored) {
		return claimLegacy(stored, incoming, callerID, caller)
	}

	if !CanWrite(stored, callerID, caller) {
		if Visible(stored, callerID, caller) {
			return ErrDashboardReadOnly
		}
		return ErrDashboardDenied
	}

	if !personMatch(stored.OwnerID, stored.Owner, callerID, caller) {
		// A write share may change the dashboard, not who it belongs to.
		incoming.Owner = stored.Owner
		incoming.OwnerID = stored.OwnerID
		incoming.Shares = cloneShares(stored.Shares)
		return nil
	}

	incoming.Owner = caller
	if strings.TrimSpace(stored.OwnerID) != "" {
		incoming.OwnerID = strings.TrimSpace(stored.OwnerID)
	} else {
		incoming.OwnerID = callerID
	}
	if incoming.Shares == nil {
		incoming.Shares = cloneShares(stored.Shares)
		return nil
	}
	shares, err := sanitizeShares(incoming.Shares, caller, stored.Owner)
	if err != nil {
		return err
	}
	// Same people and flags: keep the stored rows so a client that omits user
	// ids cannot wipe them, and a deleted account is not looked up again.
	if SameShares(shares, stored.Shares) {
		incoming.Shares = cloneShares(stored.Shares)
		return nil
	}
	incoming.Shares = shares
	return nil
}

func claimLegacy(stored *Config, incoming *Config, callerID, caller string) error {
	requested := strings.TrimSpace(incoming.Owner)
	if requested == "" {
		incoming.Owner = ""
		incoming.OwnerID = ""
		incoming.Shares = cloneShares(stored.Shares)
		return nil
	}
	if requested != caller {
		return ErrOwnerMismatch
	}
	incoming.Owner = caller
	incoming.OwnerID = callerID
	shares, err := sanitizeShares(incoming.Shares, caller)
	if err != nil {
		return err
	}
	incoming.Shares = shares
	return nil
}

// RenameUser moves dashboards and shares onto a user's new username.
// The user id is written at the same time so a later account that takes the
// old name does not inherit them. Returns whether cfg changed.
func RenameUser(cfg *Config, userID, oldName, newName string) bool {
	userID = strings.TrimSpace(userID)
	oldName = strings.TrimSpace(oldName)
	newName = strings.TrimSpace(newName)
	if cfg == nil || userID == "" || oldName == "" || newName == "" || oldName == newName {
		return false
	}
	changed := false
	if personMatch(cfg.OwnerID, cfg.Owner, userID, oldName) {
		if cfg.Owner != newName || strings.TrimSpace(cfg.OwnerID) != userID {
			cfg.Owner = newName
			cfg.OwnerID = userID
			changed = true
		}
	}
	if cfg.Shares == nil {
		return changed
	}
	out := make([]Share, 0, len(cfg.Shares))
	seen := make(map[string]int, len(cfg.Shares))
	listChanged := false
	owner := strings.TrimSpace(cfg.Owner)
	for _, share := range cfg.Shares {
		next := share
		if personMatch(share.UserID, share.Username, userID, oldName) {
			next.Username = newName
			next.UserID = userID
		}
		name := strings.TrimSpace(next.Username)
		id := strings.TrimSpace(next.UserID)
		if name == "" || (owner != "" && name == owner) {
			listChanged = true
			continue
		}
		if idx, ok := seen[name]; ok {
			if next.Write && !out[idx].Write {
				out[idx].Write = true
			}
			if id != "" && out[idx].UserID == "" {
				out[idx].UserID = id
			}
			listChanged = true
			continue
		}
		if name != strings.TrimSpace(share.Username) || id != strings.TrimSpace(share.UserID) {
			listChanged = true
		}
		seen[name] = len(out)
		out = append(out, Share{Username: name, UserID: id, Write: next.Write})
	}
	if listChanged {
		cfg.Shares = out
		changed = true
	}
	return changed
}

// DropUser detaches a deleted account. An owned dashboard keeps that user's id
// so a new account with the same username does not inherit it. Share rows for
// the account are removed. The deleted user can no longer sign in, so the
// owned dashboard stays stored but is not visible.
func DropUser(cfg *Config, userID, username string) bool {
	userID = strings.TrimSpace(userID)
	username = strings.TrimSpace(username)
	if cfg == nil || (userID == "" && username == "") {
		return false
	}
	changed := false
	if userID != "" && personMatch(cfg.OwnerID, cfg.Owner, userID, username) && strings.TrimSpace(cfg.OwnerID) != userID {
		cfg.OwnerID = userID
		changed = true
	}
	if cfg.Shares == nil {
		return changed
	}
	out := make([]Share, 0, len(cfg.Shares))
	listChanged := false
	for _, share := range cfg.Shares {
		if personMatch(share.UserID, share.Username, userID, username) {
			listChanged = true
			continue
		}
		out = append(out, share)
	}
	if listChanged {
		cfg.Shares = out
		changed = true
	}
	return changed
}

func sanitizeShares(in []Share, owners ...string) ([]Share, error) {
	reserved := make([]string, 0, len(owners))
	for _, owner := range owners {
		owner = strings.TrimSpace(owner)
		if owner != "" {
			reserved = append(reserved, owner)
		}
	}
	seen := make(map[string]struct{}, len(in))
	out := make([]Share, 0, len(in))
	for _, share := range in {
		name := strings.TrimSpace(share.Username)
		if name == "" {
			continue
		}
		if strings.ContainsAny(name, " \t") {
			return nil, fmt.Errorf("%w: username %q", ErrInvalidShare, name)
		}
		for _, owner := range reserved {
			if name == owner {
				return nil, fmt.Errorf("%w: cannot share with the owner", ErrInvalidShare)
			}
		}
		if _, ok := seen[name]; ok {
			return nil, fmt.Errorf("%w: duplicate username %q", ErrInvalidShare, name)
		}
		if len(out) >= maxShares {
			return nil, fmt.Errorf("%w: at most %d users", ErrInvalidShare, maxShares)
		}
		seen[name] = struct{}{}
		out = append(out, Share{Username: name, UserID: strings.TrimSpace(share.UserID), Write: share.Write})
	}
	return out, nil
}

func cloneShares(in []Share) []Share {
	if in == nil {
		return nil
	}
	out := make([]Share, len(in))
	copy(out, in)
	return out
}

func legacy(cfg *Config) bool {
	return cfg != nil && strings.TrimSpace(cfg.Owner) == "" && strings.TrimSpace(cfg.OwnerID) == ""
}

func namedCaller(userID, username string) bool {
	return strings.TrimSpace(userID) != "" || strings.TrimSpace(username) != ""
}

// personMatch reports whether the stored id/name is the caller.
// When both sides have an id, the id wins. The username is only a fallback
// for documents saved before ids were stored, so a reused username does not
// inherit a dashboard that already has an id.
func personMatch(id, name, userID, username string) bool {
	id = strings.TrimSpace(id)
	userID = strings.TrimSpace(userID)
	if id != "" && userID != "" {
		return id == userID
	}
	name = strings.TrimSpace(name)
	username = strings.TrimSpace(username)
	return name != "" && name == username
}
