package policy

import (
	"testing"

	fieldTY "github.com/mycontroller-org/server/v2/pkg/types/field"
	policyTY "github.com/mycontroller-org/server/v2/pkg/types/policy"
	svcAccountTY "github.com/mycontroller-org/server/v2/pkg/types/service_account"
	userTY "github.com/mycontroller-org/server/v2/pkg/types/user"
)

// tokenScopeAPI builds an API with one user, one policy and one service account in cache.
func tokenScopeAPI(t *testing.T, p policyTY.Policy, tokenResources []string) *API {
	t.Helper()
	c := newCache()
	c.PutUser(&userTY.User{ID: "u1", Username: "u", Enabled: true, Policies: []string{p.ID}})
	cp := p
	c.PutPolicy(&cp)
	c.PutToken(&svcAccountTY.ServiceAccount{
		ID:          "t-entity",
		UserID:      "u1",
		Enabled:     true,
		NeverExpire: true,
		Token:       svcAccountTY.Token{ID: "t1"},
		Statements: []policyTY.Statement{{
			Effect:    policyTY.EffectAllow,
			Actions:   []string{"*"},
			Resources: tokenResources,
		}},
	})
	c.setLoaders(
		func(id string) (*userTY.User, error) { return nil, ErrUserNotFound },
		func(id string) (*policyTY.Policy, error) { return nil, ErrNotFound },
		func(tokenID string) (*svcAccountTY.ServiceAccount, error) { return nil, ErrTokenNotFound },
		func() ([]policyTY.Policy, error) { return nil, nil },
	)
	return &API{cache: c}
}

func TestEnsureServiceAccountActiveRejectsDisabled(t *testing.T) {
	a := tokenScopeAPI(t, policyTY.Policy{ID: "p1", Statements: []policyTY.Statement{{
		Effect: policyTY.EffectAllow, Actions: []string{"*"}, Resources: []string{"*"},
	}}}, []string{"*"})
	tok, err := a.cache.GetToken("t1")
	if err != nil {
		t.Fatalf("token: %v", err)
	}
	tok.Enabled = false
	a.cache.PutToken(tok)
	if err := a.EnsureServiceAccountActive("u1", "t1"); err != ErrTokenDisabled {
		t.Fatalf("got %v, want %v", err, ErrTokenDisabled)
	}
}

// A service account must only be able to narrow the user's scope, never widen it.
func TestResourceNamesForList_TokenCanOnlyNarrow(t *testing.T) {
	userPolicy := policyTY.Policy{
		ID: "p1",
		Statements: []policyTY.Statement{{
			Effect:    policyTY.EffectAllow,
			Actions:   []string{"*"},
			Resources: []string{"field:mysensor.*"},
		}},
	}

	cases := []struct {
		name           string
		tokenResources []string
		wantAllow      []string
		wantDenied     bool
	}{
		{
			name:           "token narrows to one field",
			tokenResources: []string{"field:mysensor.1.s.temp"},
			wantAllow:      []string{"mysensor.1.s.temp"},
		},
		{
			name:           "token names a gateway outside the user scope",
			tokenResources: []string{"gateway:other-gw"},
			wantAllow:      nil, // list api reachable, but no overlap -> no rows
		},
		{
			name:           "token names an unrelated kind only",
			tokenResources: []string{"task:night-mode"},
			wantDenied:     true, // token does not reach this kind at all
		},
		{
			name:           "token parent gateway cascades to fields",
			tokenResources: []string{"gateway:mysensor"},
			wantAllow:      []string{"mysensor"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := tokenScopeAPI(t, userPolicy, tc.tokenResources)
			subject := Subject{UserID: "u1", ServiceAccountID: "t1"}

			unrestricted, patterns, err := a.ResourceNamesForList(subject, policyTY.ResourceField)
			if tc.wantDenied {
				if err == nil {
					t.Fatalf("expected access denied, got patterns %v", patterns)
				}
				return
			}
			if err != nil {
				t.Fatalf("ResourceNamesForList: %v", err)
			}
			if unrestricted {
				t.Fatal("token restricted subject must never be unrestricted")
			}
			allow, _ := splitAllowDenyPatterns(patterns)
			if len(allow) != len(tc.wantAllow) {
				t.Fatalf("allow patterns = %v, want %v", allow, tc.wantAllow)
			}
			for i := range tc.wantAllow {
				if allow[i] != tc.wantAllow[i] {
					t.Fatalf("allow patterns = %v, want %v", allow, tc.wantAllow)
				}
			}

			// an empty scope must produce a query that returns nothing,
			// not a query without scope filters
			_, filters, err := a.StorageFiltersForList(subject, policyTY.ResourceField)
			if err != nil {
				t.Fatalf("StorageFiltersForList: %v", err)
			}
			if len(filters) == 0 {
				t.Fatal("expected scope filters, got none (would list every row)")
			}
		})
	}
}

// Deny patterns must not survive alone when the token empties the allow scope:
// a deny-only pattern list means "everything except ..." downstream.
func TestResourceNamesForList_TokenEmptiesScopeDropsDenyOnly(t *testing.T) {
	userPolicy := policyTY.Policy{
		ID: "p1",
		Statements: []policyTY.Statement{
			{
				Effect:    policyTY.EffectAllow,
				Actions:   []string{"*"},
				Resources: []string{"field:mysensor.*"},
			},
			{
				Effect:    policyTY.EffectDeny,
				Actions:   []string{"*"},
				Resources: []string{"field:mysensor.1.s.f"},
			},
		},
	}
	// token reaches the field kind (gateway is an ancestor) but names a gateway
	// the user policy does not cover
	a := tokenScopeAPI(t, userPolicy, []string{"gateway:other-gw"})
	subject := Subject{UserID: "u1", ServiceAccountID: "t1"}

	_, patterns, err := a.ResourceNamesForList(subject, policyTY.ResourceField)
	if err != nil {
		t.Fatalf("ResourceNamesForList: %v", err)
	}
	allow, deny := splitAllowDenyPatterns(patterns)
	if len(allow) != 0 || len(deny) != 0 {
		t.Fatalf("expected empty scope, got allow=%v deny=%v", allow, deny)
	}
}

// A deny cancelling every allow must give no rows, not "everything except the deny".
func TestResourceNamesForList_CancelledAllowListsNothing(t *testing.T) {
	a := mockAPIWithPolicy(t, "u1", policyTY.Policy{ID: "p1", Statements: []policyTY.Statement{
		{Effect: policyTY.EffectAllow, Actions: []string{"*"}, Resources: []string{"node:gw.n1"}},
		{Effect: policyTY.EffectDeny, Actions: []string{"*"}, Resources: []string{"node:gw.*"}},
	}})
	unrestricted, patterns, err := a.ResourceNamesForList(Subject{UserID: "u1"}, policyTY.ResourceNode)
	if err != nil {
		t.Fatalf("ResourceNamesForList: %v", err)
	}
	if unrestricted || len(patterns) != 0 {
		t.Fatalf("expected no rows, got unrestricted=%v patterns=%v", unrestricted, patterns)
	}
}

// Service account deny statements must hide rows, like policy denies do.
func TestResourceNamesForList_TokenDenyExcludesRows(t *testing.T) {
	userPolicy := policyTY.Policy{ID: "p1", Statements: []policyTY.Statement{
		{Effect: policyTY.EffectAllow, Actions: []string{"*"}, Resources: []string{"*"}},
	}}
	a := tokenScopeAPI(t, userPolicy, []string{"*"})
	tok, _ := a.cache.GetToken("t1")
	tok.Statements = append(tok.Statements, policyTY.Statement{
		Effect: policyTY.EffectDeny, Actions: []string{"*"}, Resources: []string{"gateway:secret"},
	})
	a.cache.PutToken(tok)

	unrestricted, patterns, err := a.ResourceNamesForList(Subject{UserID: "u1", ServiceAccountID: "t1"}, policyTY.ResourceField)
	if err != nil {
		t.Fatalf("ResourceNamesForList: %v", err)
	}
	if unrestricted {
		t.Fatal("token deny must restrict the list")
	}
	allowPart, denyPart := splitAllowDenyPatterns(patterns)
	if len(allowPart) != 0 || len(denyPart) != 1 || denyPart[0] != "!secret" {
		t.Fatalf("got allow=%v deny=%v, want deny=[!secret]", allowPart, denyPart)
	}
	if ItemAllowedForList(policyTY.ResourceField, patterns, fieldItem("secret", "n", "s", "f")) {
		t.Fatal("field under the denied gateway must be hidden")
	}
	if !ItemAllowedForList(policyTY.ResourceField, patterns, fieldItem("gw", "n", "s", "f")) {
		t.Fatal("field under another gateway must stay visible")
	}
}

// Token allows for other actions must not widen what the token may list.
func TestResourceNamesForList_TokenScopedByAction(t *testing.T) {
	userPolicy := policyTY.Policy{ID: "p1", Statements: []policyTY.Statement{
		{Effect: policyTY.EffectAllow, Actions: []string{"*"}, Resources: []string{"*"}},
	}}
	a := tokenScopeAPI(t, userPolicy, []string{"node:gw.a"})
	tok, _ := a.cache.GetToken("t1")
	tok.Statements = []policyTY.Statement{
		{Effect: policyTY.EffectAllow, Actions: []string{"list"}, Resources: []string{"node:gw.a"}},
		{Effect: policyTY.EffectAllow, Actions: []string{"delete"}, Resources: []string{"node:gw.b"}},
	}
	a.cache.PutToken(tok)

	_, patterns, err := a.ResourceNamesForList(Subject{UserID: "u1", ServiceAccountID: "t1"}, policyTY.ResourceNode)
	if err != nil {
		t.Fatalf("ResourceNamesForList: %v", err)
	}
	if len(patterns) != 1 || patterns[0] != "gw.a" {
		t.Fatalf("got %v, want [gw.a]", patterns)
	}
}

func fieldItem(gatewayID, nodeID, sourceID, fieldID string) fieldTY.Field {
	return fieldTY.Field{GatewayID: gatewayID, NodeID: nodeID, SourceID: sourceID, FieldID: fieldID}
}
