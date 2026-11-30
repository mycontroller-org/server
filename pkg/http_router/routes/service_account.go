package routes

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gorilla/mux"
	middleware "github.com/mycontroller-org/server/v2/pkg/http_router/middleware"
	types "github.com/mycontroller-org/server/v2/pkg/types"
	policyTY "github.com/mycontroller-org/server/v2/pkg/types/policy"
	svcAccountTY "github.com/mycontroller-org/server/v2/pkg/types/service_account"
	userTY "github.com/mycontroller-org/server/v2/pkg/types/user"
	handlerUtils "github.com/mycontroller-org/server/v2/pkg/utils/http_handler"
	storageTY "github.com/mycontroller-org/server/v2/plugin/database/storage/types"
)

// registers service account routes
func (h *Routes) registerServiceAccountRoutes() {
	h.router.HandleFunc("/api/serviceaccount", h.listServiceAccount).Methods(http.MethodGet)
	h.router.HandleFunc("/api/serviceaccount/{id}", h.getServiceAccount).Methods(http.MethodGet)
	h.router.HandleFunc("/api/serviceaccount/create", h.createServiceAccount).Methods(http.MethodPost)
	h.router.HandleFunc("/api/serviceaccount/update", h.updateServiceAccount).Methods(http.MethodPost)
	h.router.HandleFunc("/api/serviceaccount/regenerate", h.regenerateServiceAccount).Methods(http.MethodPost)
	h.router.HandleFunc("/api/serviceaccount/enable", h.enableServiceAccount).Methods(http.MethodPost)
	h.router.HandleFunc("/api/serviceaccount/disable", h.disableServiceAccount).Methods(http.MethodPost)
	h.router.HandleFunc("/api/serviceaccount", h.deleteServiceAccount).Methods(http.MethodDelete)
}

// ownedByCaller limits list results to the logged-in user. Callers who can
// manage users (kind-wide user update) see every service account.
func (h *Routes) ownedByCaller(r *http.Request) []storageTY.Filter {
	return []storageTY.Filter{{Key: types.KeyUserID, Value: middleware.GetUserID(r)}}
}

func (h *Routes) canManageOtherUsers(r *http.Request) bool {
	subject, err := middleware.SubjectFromRequest(r)
	if err != nil {
		return false
	}
	return h.api.Policy().AllowedKindWide(subject, policyTY.ActionUpdate, policyTY.ResourceUser) == nil
}

func (h *Routes) lookupUser(ref string) (*userTY.User, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return nil, handlerUtils.BadRequest(errors.New("user not found"))
	}
	if user, err := h.api.User().GetByID(ref); err == nil && user.ID != "" {
		return &user, nil
	}
	if user, err := h.api.User().GetByUsername(ref); err == nil && user.ID != "" {
		return &user, nil
	}
	return nil, handlerUtils.BadRequest(errors.New("user not found"))
}

// errNotAccountOwner is returned when the caller may not act on another user's accounts.
var errNotAccountOwner = errors.New("not allowed to manage service accounts of another user")

// authorizeAccountOwner allows the caller to act on service accounts owned by
// ownerID. Other users' accounts need kind-wide user update and the caller must
// hold everything the owner holds: a token acts with its owner's policies, so
// minting one for a more privileged user is a privilege escalation.
func (h *Routes) authorizeAccountOwner(r *http.Request, owner *userTY.User) error {
	subject, err := middleware.SubjectFromRequest(r)
	if err != nil {
		return unauthenticated(err)
	}
	if owner.ID == subject.UserID {
		return nil
	}
	if !h.canManageOtherUsers(r) {
		return handlerUtils.Forbidden(errNotAccountOwner)
	}
	if err := h.api.Policy().AuthorizeManageUser(subject, owner); err != nil {
		return handlerUtils.Forbidden(fmt.Errorf("%w: %s", errNotAccountOwner, err.Error()))
	}
	return nil
}

// resolveOwner returns the user the service account should belong to.
// Empty userId/username means the caller; anyone else is checked by
// authorizeAccountOwner.
func (h *Routes) resolveOwner(r *http.Request, userID, username string) (*userTY.User, error) {
	callerID := middleware.GetUserID(r)
	ref := strings.TrimSpace(userID)
	if ref == "" {
		ref = strings.TrimSpace(username)
	}
	if ref == "" || ref == callerID {
		user, err := h.api.User().GetByID(callerID)
		if err != nil {
			return nil, err
		}
		return &user, nil
	}
	user, err := h.lookupUser(ref)
	if err != nil {
		return nil, err
	}
	if err := h.authorizeAccountOwner(r, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (h *Routes) listServiceAccount(w http.ResponseWriter, r *http.Request) {
	entityFn := func(f []storageTY.Filter, p *storageTY.Pagination) (interface{}, error) {
		filters := f
		if !h.canManageOtherUsers(r) {
			filters = append(filters, h.ownedByCaller(r)...)
		}
		return h.api.ServiceAccount().List(filters, p)
	}
	handlerUtils.LoadData(w, r, entityFn)
}

func (h *Routes) getServiceAccount(w http.ResponseWriter, r *http.Request) {
	token, err := h.loadServiceAccount(r, mux.Vars(r)["id"])
	if err != nil {
		handlerUtils.WriteError(w, err)
		return
	}
	handlerUtils.PostSuccessResponse(w, token)
}

// loadServiceAccount loads an account if the caller owns it or can manage users.
// An account the caller may not see is reported as not found (404), so its
// existence is not revealed.
func (h *Routes) loadServiceAccount(r *http.Request, id string) (*svcAccountTY.ServiceAccount, error) {
	if id == "" {
		return nil, handlerUtils.BadRequest(errors.New("id should not be an empty"))
	}
	token, err := h.api.ServiceAccount().GetByID(id)
	if err != nil {
		return nil, err
	}
	if token.UserID != middleware.GetUserID(r) {
		owner, err := h.api.User().GetByID(token.UserID)
		if errors.Is(err, storageTY.ErrNoDocuments) {
			// orphaned account: only someone who may manage every user touches it
			owner = userTY.User{ID: token.UserID}
		} else if err != nil {
			// any other lookup failure must not weaken the owner check
			return nil, err
		}
		if err := h.authorizeAccountOwner(r, &owner); err != nil {
			return nil, handlerUtils.NotFound(errors.New("service account not found"))
		}
	}
	return &token, nil
}

func (h *Routes) updateServiceAccount(w http.ResponseWriter, r *http.Request) {
	entity := &svcAccountTY.ServiceAccount{}
	err := handlerUtils.LoadEntity(w, r, entity)
	if err != nil {
		handlerUtils.WriteError(w, err)
		return
	}

	existing, err := h.loadServiceAccount(r, entity.ID)
	if err != nil {
		handlerUtils.WriteError(w, err)
		return
	}
	// owner is immutable
	entity.UserID = existing.UserID
	entity.Username = existing.Username
	if user, err := h.api.User().GetByID(existing.UserID); err == nil {
		entity.Username = user.Username
	}

	err = h.api.ServiceAccount().Save(entity)
	if err != nil {
		handlerUtils.WriteError(w, statementError(err))
		return
	}
}

func (h *Routes) createServiceAccount(w http.ResponseWriter, r *http.Request) {
	entity := &svcAccountTY.ServiceAccount{}
	err := handlerUtils.LoadEntity(w, r, entity)
	if err != nil {
		handlerUtils.WriteError(w, err)
		return
	}

	owner, err := h.resolveOwner(r, entity.UserID, entity.Username)
	if err != nil {
		handlerUtils.WriteError(w, err)
		return
	}
	entity.UserID = owner.ID
	entity.Username = owner.Username

	generatedToken, err := h.api.ServiceAccount().Create(entity)
	if err != nil {
		handlerUtils.WriteError(w, statementError(err))
		return
	}

	handlerUtils.PostSuccessResponse(w, generatedToken)
}

func (h *Routes) regenerateServiceAccount(w http.ResponseWriter, r *http.Request) {
	body := &struct {
		ID string `json:"id"`
	}{}
	if err := handlerUtils.LoadEntity(w, r, body); err != nil {
		handlerUtils.WriteError(w, err)
		return
	}
	// same owner check as update: a token acts as its owner, so rotating
	// someone else's account is the same privilege escalation as creating one
	if _, err := h.loadServiceAccount(r, body.ID); err != nil {
		handlerUtils.WriteError(w, err)
		return
	}
	generated, err := h.api.ServiceAccount().Regenerate(body.ID)
	if err != nil {
		handlerUtils.WriteError(w, err)
		return
	}
	handlerUtils.PostSuccessResponse(w, generated)
}

func (h *Routes) enableServiceAccount(w http.ResponseWriter, r *http.Request) {
	h.setServiceAccountsEnabled(w, r, true)
}

func (h *Routes) disableServiceAccount(w http.ResponseWriter, r *http.Request) {
	h.setServiceAccountsEnabled(w, r, false)
}

func (h *Routes) setServiceAccountsEnabled(w http.ResponseWriter, r *http.Request, enabled bool) {
	IDs := []string{}
	updateFn := func(f []storageTY.Filter, p *storageTY.Pagination, d []byte) (interface{}, error) {
		if len(IDs) == 0 {
			return nil, handlerUtils.BadRequest(errors.New("supply id(s)"))
		}
		for _, id := range IDs {
			if _, err := h.loadServiceAccount(r, id); err != nil {
				return nil, err
			}
		}
		var err error
		if enabled {
			err = h.api.ServiceAccount().Enable(IDs)
		} else {
			err = h.api.ServiceAccount().Disable(IDs)
		}
		if err != nil {
			return nil, err
		}
		if enabled {
			return "Enabled", nil
		}
		return "Disabled", nil
	}
	handlerUtils.UpdateData(w, r, &IDs, updateFn)
}

func (h *Routes) deleteServiceAccount(w http.ResponseWriter, r *http.Request) {
	IDs := []string{}
	updateFn := func(f []storageTY.Filter, p *storageTY.Pagination, d []byte) (interface{}, error) {
		if len(IDs) == 0 {
			return nil, handlerUtils.BadRequest(errors.New("supply id(s)"))
		}
		for _, id := range IDs {
			if _, err := h.loadServiceAccount(r, id); err != nil {
				return nil, err
			}
		}
		count, err := h.api.ServiceAccount().Delete(IDs)
		if err != nil {
			return nil, err
		}
		return fmt.Sprintf("deleted: %d", count), nil
	}
	handlerUtils.UpdateData(w, r, &IDs, updateFn)
}
