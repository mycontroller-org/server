package auth

import (
	"errors"
	"net/http"
	"time"

	entityAPI "github.com/mycontroller-org/server/v2/pkg/api/entities"
	middleware "github.com/mycontroller-org/server/v2/pkg/http_router/middleware"
	svcAccountTY "github.com/mycontroller-org/server/v2/pkg/types/service_account"
	userTY "github.com/mycontroller-org/server/v2/pkg/types/user"
	"github.com/mycontroller-org/server/v2/pkg/utils/hashed"
)

// errInvalidToken is the only error a client sees for a rejected service account token.
var errInvalidToken = errors.New("invalid token")

// authenticateServiceAccount validates a raw "<id>_<secret>" service account token
// and returns the owning user and the token id to embed in the issued JWT.
// Shared by the console login and the oauth login so both apply the same checks.
func authenticateServiceAccount(api *entityAPI.API, rawToken string) (userTY.User, string, error) {
	parsed, err := svcAccountTY.ParseToken(rawToken)
	if err != nil {
		return userTY.User{}, "", errInvalidToken
	}
	account, err := api.ServiceAccount().GetByTokenID(parsed.ID)
	if err != nil {
		return userTY.User{}, "", errInvalidToken
	}
	if !account.Enabled {
		return userTY.User{}, "", errInvalidToken
	}
	// a zero ExpiresOn without NeverExpire is treated as expired, like the middleware does
	if !account.NeverExpire && account.ExpiresOn.Before(time.Now()) {
		return userTY.User{}, "", errInvalidToken
	}
	if !hashed.IsValidPassword(account.Token.Token, parsed.Token) {
		return userTY.User{}, "", errInvalidToken
	}
	user, err := api.User().GetByID(account.UserID)
	if err != nil {
		return userTY.User{}, "", errInvalidToken
	}
	return user, parsed.ID, nil
}

// refreshPrincipal validates the JWT presented to a token refresh endpoint and
// returns the user and service account it was issued for. The service account id
// must carry over into every token minted from it: dropping it would turn a
// restricted service account token into one with the owner's full access, and
// keep it working after the account is disabled or expires.
func refreshPrincipal(api *entityAPI.API, r *http.Request) (userTY.User, string, error) {
	mc, err := middleware.IsValidToken(r)
	if err != nil {
		return userTY.User{}, "", err
	}
	if err := middleware.VerifyPrincipalActive(mc); err != nil {
		return userTY.User{}, "", err
	}
	user, err := api.User().GetByID(mc.UserID)
	if err != nil {
		return userTY.User{}, "", err
	}
	return user, mc.ServiceAccountID, nil
}
