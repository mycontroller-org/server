package policy

import (
	"errors"
	"testing"

	policyTY "github.com/mycontroller-org/server/v2/pkg/types/policy"
	svcAccountTY "github.com/mycontroller-org/server/v2/pkg/types/service_account"
	userTY "github.com/mycontroller-org/server/v2/pkg/types/user"
)

func allow(actions []string, resources ...string) policyTY.Statement {
	return policyTY.Statement{Effect: policyTY.EffectAllow, Actions: actions, Resources: resources}
}

func deny(actions []string, resources ...string) policyTY.Statement {
	return policyTY.Statement{Effect: policyTY.EffectDeny, Actions: actions, Resources: resources}
}

// grantAPI caches the built-in policies plus the given custom ones, and one user
// per entry of users (user id -> attached policy ids).
func grantAPI(t *testing.T, custom []policyTY.Policy, users map[string][]string) *API {
	t.Helper()
	c := newCache()
	for _, p := range append(BuiltInPolicies(), custom...) {
		cp := p
		c.PutPolicy(&cp)
	}
	for id, policies := range users {
		c.PutUser(&userTY.User{ID: id, Username: id, Enabled: true, Policies: policies})
	}
	c.setLoaders(
		func(id string) (*userTY.User, error) { return nil, ErrUserNotFound },
		func(id string) (*policyTY.Policy, error) { return nil, ErrNotFound },
		func(id string) (*svcAccountTY.ServiceAccount, error) { return nil, ErrTokenNotFound },
		func() ([]policyTY.Policy, error) { return nil, nil },
	)
	return &API{cache: c}
}

func TestGrantCovered(t *testing.T) {
	all := []string{"*"}
	cases := []struct {
		name     string
		held     []policyTY.Statement
		action   string
		resource string
		want     bool
	}{
		{"admin covers everything", []policyTY.Statement{allow(all, "*")}, "*", "*", true},
		{"kind-wide hold does not cover *", []policyTY.Statement{allow(all, "gateway")}, "get", "*", false},
		{"named hold does not cover the kind", []policyTY.Statement{allow(all, "gateway:gw1")}, "get", "gateway", false},
		{"named hold does not cover kind:*", []policyTY.Statement{allow(all, "gateway:gw1")}, "get", "gateway:*", false},
		{"kind-wide hold covers a name", []policyTY.Statement{allow(all, "gateway")}, "get", "gateway:gw1", true},
		{"parent covers child pattern", []policyTY.Statement{allow(all, "gateway:gw")}, "get", "field:gw.*", true},
		{"parent kind covers child kind", []policyTY.Statement{allow(all, "gateway:*")}, "get", "node", true},
		{"narrow wildcard does not cover wider", []policyTY.Statement{allow(all, "node:gw.*")}, "get", "node:gw*", false},
		{"get does not cover *", []policyTY.Statement{allow([]string{"get"}, "*")}, "*", "gateway:gw1", false},
		{"deny inside the grant blocks it", []policyTY.Statement{allow(all, "*"), deny([]string{"delete"}, "node:gw.secret")}, "*", "node:gw.*", false},
		{"deny on a parent blocks it", []policyTY.Statement{allow(all, "*"), deny(all, "gateway:gw")}, "get", "field:gw.n.s.f", false},
		{"unrelated deny does not block", []policyTY.Statement{allow(all, "*"), deny(all, "gateway:other")}, "get", "node:gw.*", true},
		{"deny on another action does not block", []policyTY.Statement{allow(all, "*"), deny([]string{"delete"}, "*")}, "get", "node:gw.*", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := grantCovered(tc.held, tc.action, tc.resource); got != tc.want {
				t.Fatalf("grantCovered(%s, %s) = %v, want %v", tc.action, tc.resource, got, tc.want)
			}
		})
	}
}

// A user manager without admin must not attach a custom policy that grants everything.
func TestAuthorizePolicyGrantRejectsWiderCustomPolicy(t *testing.T) {
	userManager := policyTY.Policy{ID: "user-manager", Statements: []policyTY.Statement{
		allow([]string{"*"}, "user"),
	}}
	superuser := policyTY.Policy{ID: "superuser", Statements: []policyTY.Statement{
		allow([]string{"*"}, "*"),
	}}
	a := grantAPI(t, []policyTY.Policy{userManager, superuser}, map[string][]string{
		"manager": {policyTY.PolicyReadWrite, userManager.ID},
		"admin":   {policyTY.PolicyAdmin},
	})
	manager := Subject{UserID: "manager"}

	for _, id := range []string{"superuser", policyTY.PolicyAdmin} {
		if err := a.AuthorizePolicyGrant(manager, []string{id}); !errors.Is(err, ErrAccessDenied) {
			t.Fatalf("grant %s: got %v, want access denied", id, err)
		}
	}
	for _, id := range []string{policyTY.PolicyReadOnly, policyTY.PolicyReadWrite, userManager.ID} {
		if err := a.AuthorizePolicyGrant(manager, []string{id}); err != nil {
			t.Fatalf("grant %s: %v", id, err)
		}
	}
	if err := a.AuthorizePolicyGrant(Subject{UserID: "admin"}, []string{"superuser"}); err != nil {
		t.Fatalf("admin grant superuser: %v", err)
	}
	if err := a.AuthorizePolicyGrant(Subject{UserID: "admin"}, []string{"missing"}); err == nil {
		t.Fatal("grant of an unknown policy id must fail")
	}
}

// A service account can only hand out what its restrictions allow.
func TestAuthorizeStatementsGrantHonoursServiceAccount(t *testing.T) {
	a := grantAPI(t, nil, map[string][]string{"admin": {policyTY.PolicyAdmin}})
	a.cache.PutToken(&svcAccountTY.ServiceAccount{
		ID: "sa", UserID: "admin", Enabled: true, NeverExpire: true,
		Token:      svcAccountTY.Token{ID: "t1"},
		Statements: []policyTY.Statement{allow([]string{"*"}, "user", "gateway:gw1")},
	})
	subject := Subject{UserID: "admin", ServiceAccountID: "t1"}

	if err := a.AuthorizeStatementsGrant(subject, []policyTY.Statement{allow([]string{"get"}, "gateway:gw1")}); err != nil {
		t.Fatalf("grant inside token scope: %v", err)
	}
	if err := a.AuthorizeStatementsGrant(subject, []policyTY.Statement{allow([]string{"*"}, "*")}); !errors.Is(err, ErrAccessDenied) {
		t.Fatalf("grant outside token scope: got %v, want access denied", err)
	}
	// deny statements never widen access
	if err := a.AuthorizeStatementsGrant(subject, []policyTY.Statement{deny([]string{"*"}, "*")}); err != nil {
		t.Fatalf("grant deny: %v", err)
	}
}

// A user manager must not reset the password of (or mint tokens for) an admin.
func TestAuthorizeManageUser(t *testing.T) {
	userManager := policyTY.Policy{ID: "user-manager", Statements: []policyTY.Statement{
		allow([]string{"*"}, "user"),
	}}
	a := grantAPI(t, []policyTY.Policy{userManager}, map[string][]string{
		"manager": {policyTY.PolicyReadWrite, userManager.ID},
	})
	manager := Subject{UserID: "manager"}

	admin := &userTY.User{ID: "admin", Username: "admin", Policies: []string{policyTY.PolicyAdmin}}
	if err := a.AuthorizeManageUser(manager, admin); !errors.Is(err, ErrAccessDenied) {
		t.Fatalf("manage admin: got %v, want access denied", err)
	}
	viewer := &userTY.User{ID: "viewer", Username: "viewer", Policies: []string{policyTY.PolicyReadOnly, "deleted-policy"}}
	if err := a.AuthorizeManageUser(manager, viewer); err != nil {
		t.Fatalf("manage viewer: %v", err)
	}
	self := &userTY.User{ID: "manager", Policies: []string{policyTY.PolicyAdmin}}
	if err := a.AuthorizeManageUser(manager, self); err != nil {
		t.Fatalf("manage self: %v", err)
	}
}

func TestNormalizeStatements(t *testing.T) {
	got, err := NormalizeStatements([]policyTY.Statement{
		{Effect: "", Actions: []string{" get ", ""}, Resources: []string{"gateway:gw1"}},
		{Effect: "deny", Actions: []string{"*"}, Resources: []string{" * "}},
	})
	if err != nil {
		t.Fatalf("NormalizeStatements: %v", err)
	}
	if got[0].Effect != policyTY.EffectAllow || got[0].Actions[0] != "get" || len(got[0].Actions) != 1 {
		t.Fatalf("statement 1 = %+v", got[0])
	}
	if got[1].Effect != policyTY.EffectDeny || got[1].Resources[0] != "*" {
		t.Fatalf("statement 2 = %+v", got[1])
	}

	invalid := [][]policyTY.Statement{
		{{Effect: "Denied", Actions: []string{"*"}, Resources: []string{"*"}}},
		{{Effect: "Allow", Actions: []string{" "}, Resources: []string{"*"}}},
		{{Effect: "Allow", Actions: []string{"get"}}},
	}
	for _, statements := range invalid {
		if _, err := NormalizeStatements(statements); !errors.Is(err, ErrInvalidStatement) {
			t.Fatalf("NormalizeStatements(%+v): got %v, want invalid statement", statements, err)
		}
	}
}
