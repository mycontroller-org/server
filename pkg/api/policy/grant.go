package policy

import (
	"fmt"
	"strings"

	policyTY "github.com/mycontroller-org/server/v2/pkg/types/policy"
	userTY "github.com/mycontroller-org/server/v2/pkg/types/user"
)

// Granting access is checked differently from using it.
//
// Allowed answers "may the subject do X to Y?". A grant hands a whole statement
// to someone else (attaching a policy to a user, authoring a policy), so the
// question becomes "does the subject already hold everything this statement
// gives away?". Without that rule anyone who may update users could attach a
// custom policy granting "*", and anyone who may write policies could widen one
// that is attached to themselves.
//
// Deny statements never widen access, so they can always be handed out.

// AuthorizeStatementsGrant reports whether subject may hand out the statements:
// every Allow (action, resource) pair must already be held by the subject,
// through its user policies and, when the request uses a service account,
// through the account restrictions as well.
func (a *API) AuthorizeStatementsGrant(subject Subject, statements []policyTY.Statement) error {
	user, err := a.activeUser(subject)
	if err != nil {
		return err
	}
	token, err := a.activeToken(subject)
	if err != nil {
		return err
	}
	held := a.collectStatements(user.Policies)

	for _, st := range statements {
		if normalizeEffect(st.Effect) != policyTY.EffectAllow {
			continue
		}
		for _, action := range st.Actions {
			for _, resource := range st.Resources {
				if !grantCovered(held, action, resource) {
					return fmt.Errorf("granting %s on %s: %w", action, resource, ErrAccessDenied)
				}
				if token != nil && len(token.Statements) > 0 && !grantCovered(token.Statements, action, resource) {
					return fmt.Errorf("granting %s on %s: %w", action, resource, ErrAccessDenied)
				}
			}
		}
	}
	return nil
}

// AuthorizePolicyGrant reports whether subject may attach (or detach) the policies.
// An unknown policy id is an error: attaching a dangling id would silently grant
// whatever a policy with that id is later created with.
func (a *API) AuthorizePolicyGrant(subject Subject, policyIDs []string) error {
	for _, id := range policyIDs {
		p, err := a.cache.GetPolicy(id)
		if err != nil {
			return fmt.Errorf("%w: %s", ErrPolicyNotFound, id)
		}
		if err := a.AuthorizeStatementsGrant(subject, p.Statements); err != nil {
			return fmt.Errorf("policy %s: %w", id, err)
		}
	}
	return nil
}

// grantCovered reports whether held statements contain the whole (action, resource)
// pattern: an Allow covering it, and no Deny overlapping any part of it.
func grantCovered(held []policyTY.Statement, action, resource string) bool {
	action = strings.TrimSpace(action)
	resource = strings.TrimSpace(resource)
	if action == "" || resource == "" {
		return false
	}
	allowed := false
	for _, st := range held {
		switch normalizeEffect(st.Effect) {
		case policyTY.EffectDeny:
			if actionsOverlap(st.Actions, action) && resourcesOverlap(st.Resources, resource) {
				return false
			}
		case policyTY.EffectAllow:
			if !allowed && anyActionMatch(st.Actions, action) && anyResourceCovers(st.Resources, resource) {
				allowed = true
			}
		}
	}
	return allowed
}

// actionsOverlap: a granted "*" overlaps every denied action and vice versa.
func actionsOverlap(patterns []string, action string) bool {
	for _, p := range patterns {
		if MatchAction(p, action) || MatchAction(action, p) {
			return true
		}
	}
	return false
}

// resourcesOverlap reports whether a denied pattern and the granted pattern share
// any resource: the deny covers the grant, or the grant covers the deny.
func resourcesOverlap(denyPatterns []string, resource string) bool {
	for _, d := range denyPatterns {
		if MatchResourceDenyCascade(d, resource) || MatchResourceAllowCascade(resource, d) {
			return true
		}
	}
	return false
}

// anyResourceCovers reports whether one held Allow pattern covers the whole
// granted pattern. A kind-wide grant ("node", "node:*") needs a kind-wide hold:
// the kind-only resource check used for list reachability accepts any named
// object, which is far too weak to give a kind away.
func anyResourceCovers(patterns []string, resource string) bool {
	rKind, rName := splitResource(resource)
	kindWide := rName == "" || rName == "*"
	for _, p := range patterns {
		p = strings.TrimSpace(p)
		if p == "*" {
			return true
		}
		pKind, pName := splitResource(p)
		if rKind == "*" {
			// "*" or "*:name" grants across kinds: only a cross-kind hold covers it
			if pKind == "*" && (pName == "" || pName == "*" || (!kindWide && nameMatchesPattern(pName, rName))) {
				return true
			}
			continue
		}
		if kindWide {
			if (pName == "" || pName == "*") && (pKind == "*" || pKind == rKind || deviceTreeCascadesTo(pKind, rKind)) {
				return true
			}
			continue
		}
		if MatchResourceAllowCascade(p, resource) {
			return true
		}
	}
	return false
}

// AuthorizeManageUser reports whether subject may act on another user's account
// (edit, reset the password, disable, delete, own its service accounts). The
// caller must hold everything the target holds, otherwise a user manager could
// take over an administrator by resetting the password or minting a token for
// them. Acting on yourself is always allowed here; changes to your own policies
// are checked separately by AuthorizePolicyGrant.
//
// Policy ids that no longer resolve grant nothing and are skipped, so a stale id
// cannot lock administrators out of an account.
func (a *API) AuthorizeManageUser(subject Subject, target *userTY.User) error {
	if target == nil || target.ID == subject.UserID {
		return nil
	}
	for _, id := range target.Policies {
		p, err := a.cache.GetPolicy(id)
		if err != nil {
			continue
		}
		if err := a.AuthorizeStatementsGrant(subject, p.Statements); err != nil {
			return fmt.Errorf("user %s holds policy %s: %w", target.Username, id, err)
		}
	}
	return nil
}
