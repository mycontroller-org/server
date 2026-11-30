package policy

import (
	"net/http"
	"net/http/httptest"
	"testing"

	policyTY "github.com/mycontroller-org/server/v2/pkg/types/policy"
)

func TestMapRequestWebsocketSkipsRBAC(t *testing.T) {
	access := MapRequest(httptest.NewRequest(http.MethodGet, "/api/ws", nil))
	if !access.Skip {
		t.Fatalf("websocket should skip RBAC after auth, got %+v", access)
	}
}

func TestMapRequestRegenerateServiceAccountIsUpdate(t *testing.T) {
	access := MapRequest(httptest.NewRequest(http.MethodPost, "/api/serviceaccount/regenerate", nil))
	if access.Skip || access.Action != policyTY.ActionUpdate || access.Kind != policyTY.ResourceServiceAccount || access.Name != "" || access.Resource != policyTY.ResourceServiceAccount {
		t.Fatalf("regenerate should be an update of the account named in the body, got %+v", access)
	}
}

func TestMapRequestUserProfileExact(t *testing.T) {
	profile := MapRequest(httptest.NewRequest(http.MethodGet, "/api/user/profile", nil))
	if profile.Name != "" || profile.Kind != policyTY.ResourceUser || profile.Action != policyTY.ActionGet {
		t.Fatalf("profile: %+v", profile)
	}

	named := MapRequest(httptest.NewRequest(http.MethodGet, "/api/user/profileX", nil))
	if named.Name != "profileX" || named.Action != policyTY.ActionGet {
		t.Fatalf("named profileX should be a user get, got %+v", named)
	}
}

// Only the exact auth paths skip RBAC; a user id that merely starts with "login" does not.
func TestMapRequestSkipIsExact(t *testing.T) {
	for path, wantSkip := range map[string]bool{
		"/api/user/login":       true,
		"/api/oauth/token":      true,
		"/api/user/login-admin": false,
		"/api/oauth/other":      false,
	} {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		if got := MapRequest(r).Skip; got != wantSkip {
			t.Fatalf("MapRequest(%s).Skip = %v, want %v", path, got, wantSkip)
		}
	}
}
