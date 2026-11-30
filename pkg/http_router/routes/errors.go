package routes

import (
	"errors"
	"net/http"

	policyAPI "github.com/mycontroller-org/server/v2/pkg/api/policy"
	userAPI "github.com/mycontroller-org/server/v2/pkg/api/user"
	handlerUtils "github.com/mycontroller-org/server/v2/pkg/utils/http_handler"
)

// accessError reports a failed authorization check: an unknown policy id is bad
// input (400), anything else means the caller may not do it (403).
func accessError(err error) error {
	if errors.Is(err, policyAPI.ErrPolicyNotFound) {
		return handlerUtils.BadRequest(err)
	}
	return handlerUtils.Forbidden(err)
}

// userAPIError attaches the http status to errors returned by the user api.
func userAPIError(err error) error {
	switch {
	case errors.Is(err, userAPI.ErrUsernameExists):
		return handlerUtils.Conflict(err)
	case errors.Is(err, userAPI.ErrInvalidUser):
		return handlerUtils.BadRequest(err)
	}
	return err
}

// unauthenticated reports a request without a verified identity. Only reachable
// when the auth middleware did not run, so it is a real authentication failure.
func unauthenticated(err error) error {
	return handlerUtils.WithStatus(http.StatusUnauthorized, err)
}

// statementError reports invalid policy / service account statements as bad input.
func statementError(err error) error {
	if errors.Is(err, policyAPI.ErrInvalidStatement) {
		return handlerUtils.BadRequest(err)
	}
	return err
}

// policyAPIError attaches the http status to errors returned by the policy api.
func policyAPIError(err error) error {
	switch {
	case errors.Is(err, policyAPI.ErrPolicyInUse):
		return handlerUtils.Conflict(err)
	case errors.Is(err, policyAPI.ErrSystemPolicyImmutable),
		errors.Is(err, policyAPI.ErrSystemPolicyDelete),
		errors.Is(err, policyAPI.ErrSystemFlagNotAllowed):
		return handlerUtils.BadRequest(err)
	}
	return statementError(err)
}
