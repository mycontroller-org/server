package routes

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	policyAPI "github.com/mycontroller-org/server/v2/pkg/api/policy"
	userAPI "github.com/mycontroller-org/server/v2/pkg/api/user"
	handlerUtils "github.com/mycontroller-org/server/v2/pkg/utils/http_handler"
)

func TestRouteErrorStatus(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"denied grant", accessError(fmt.Errorf("granting: %w", policyAPI.ErrAccessDenied)), http.StatusForbidden},
		{"unknown policy id", accessError(fmt.Errorf("%w: x", policyAPI.ErrPolicyNotFound)), http.StatusBadRequest},
		{"username taken", userAPIError(fmt.Errorf("%w: admin", userAPI.ErrUsernameExists)), http.StatusConflict},
		{"invalid user", userAPIError(fmt.Errorf("%w: password", userAPI.ErrInvalidUser)), http.StatusBadRequest},
		{"other user api error", userAPIError(errors.New("db down")), http.StatusInternalServerError},
		{"policy in use", policyAPIError(fmt.Errorf("%w: p1", policyAPI.ErrPolicyInUse)), http.StatusConflict},
		{"system policy delete", policyAPIError(fmt.Errorf("%w: admin", policyAPI.ErrSystemPolicyDelete)), http.StatusBadRequest},
		{"system policy edit", policyAPIError(fmt.Errorf("%w: admin", policyAPI.ErrSystemPolicyImmutable)), http.StatusBadRequest},
		{"invalid statement", policyAPIError(fmt.Errorf("%w 1", policyAPI.ErrInvalidStatement)), http.StatusBadRequest},
		{"unauthenticated", unauthenticated(errors.New("no identity")), http.StatusUnauthorized},
	}
	for _, tc := range cases {
		if got := handlerUtils.ErrorStatus(tc.err); got != tc.want {
			t.Errorf("%s: status %d, want %d", tc.name, got, tc.want)
		}
	}
}
