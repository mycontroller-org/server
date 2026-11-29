package routes

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gorilla/mux"
	userAPI "github.com/mycontroller-org/server/v2/pkg/api/user"
	middleware "github.com/mycontroller-org/server/v2/pkg/http_router/middleware"
	userTY "github.com/mycontroller-org/server/v2/pkg/types/user"
	"github.com/mycontroller-org/server/v2/pkg/utils"
	handlerUtils "github.com/mycontroller-org/server/v2/pkg/utils/http_handler"
	storageTY "github.com/mycontroller-org/server/v2/plugin/database/storage/types"
)

func (h *Routes) registerUserRoutes() {
	h.router.HandleFunc("/api/user", h.listUsers).Methods(http.MethodGet)
	// Skip reserved auth paths so they are not treated as user ids (e.g. "profile").
	// Match on the request path only - mux.Vars is not reliable inside MatcherFunc.
	h.router.HandleFunc("/api/user/{id}", h.getUser).Methods(http.MethodGet).
		MatcherFunc(func(r *http.Request, _ *mux.RouteMatch) bool {
			path := strings.TrimSuffix(r.URL.Path, "/")
			switch path {
			case "/api/user/profile", "/api/user/login", "/api/user/registration":
				return false
			default:
				return true
			}
		})
	h.router.HandleFunc("/api/user", h.updateUser).Methods(http.MethodPost)
	h.router.HandleFunc("/api/user", h.deleteUsers).Methods(http.MethodDelete)
}

func (h *Routes) listUsers(w http.ResponseWriter, r *http.Request) {
	entityFn := func(f []storageTY.Filter, p *storageTY.Pagination) (interface{}, error) {
		result, err := h.api.User().List(f, p)
		if err != nil {
			return nil, err
		}
		// never expose password hashes over the api
		if users, ok := result.Data.(*[]userTY.User); ok {
			for index := range *users {
				(*users)[index].Password = ""
			}
		}
		return result, nil
	}
	handlerUtils.LoadData(w, r, entityFn)
}

func (h *Routes) getUser(w http.ResponseWriter, r *http.Request) {
	id, ok := mux.Vars(r)["id"]
	if !ok || id == "" {
		http.Error(w, "id should not be an empty", http.StatusBadRequest)
		return
	}
	user, err := h.api.User().GetByID(id)
	if err != nil {
		handlerUtils.WriteError(w, err)
		return
	}
	// never expose the password hash over the api
	user.Password = ""
	handlerUtils.PostSuccessResponse(w, &user)
}

func (h *Routes) updateUser(w http.ResponseWriter, r *http.Request) {
	entity := &userTY.UserAdminUpdate{}
	err := handlerUtils.LoadEntity(w, r, entity)
	if err != nil {
		handlerUtils.WriteError(w, err)
		return
	}
	if entity.ID != "" && entity.Enabled != nil && !*entity.Enabled && entity.ID == middleware.GetUserID(r) {
		http.Error(w, "cannot disable the current user", http.StatusBadRequest)
		return
	}
	subject, err := middleware.SubjectFromRequest(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	pac := h.api.Policy()
	if entity.ID == "" {
		// create new user from admin update payload
		enabled := true
		if entity.Enabled != nil {
			enabled = *entity.Enabled
		}
		policies := entity.Policies
		if len(policies) == 0 {
			policies = userAPI.DefaultPolicies()
		}
		user := &userTY.User{
			Username: entity.Username,
			Email:    entity.Email,
			FullName: entity.FullName,
			Enabled:  enabled,
			Policies: policies,
			Labels:   entity.Labels,
		}
		if entity.Password == "" {
			http.Error(w, "password required for new user", http.StatusBadRequest)
			return
		}
		if err := pac.AuthorizePolicyGrant(subject, policies); err != nil {
			handlerUtils.WriteError(w, accessError(err))
			return
		}
		// hash via SaveAdmin path - create then set password
		if err := h.createUserWithPassword(user, entity.Password); err != nil {
			handlerUtils.WriteError(w, userAPIError(err))
			return
		}
		return
	}
	existing, err := h.api.User().GetByID(entity.ID)
	if err != nil {
		handlerUtils.WriteError(w, err)
		return
	}
	if err := pac.AuthorizeManageUser(subject, &existing); err != nil {
		handlerUtils.WriteError(w, accessError(err))
		return
	}
	// policies already on the account are not re-checked: you may keep (or drop)
	// your own policies even when a deny stops you from handing them to others
	if entity.Policies != nil {
		if err := pac.AuthorizePolicyGrant(subject, addedPolicies(existing.Policies, entity.Policies)); err != nil {
			handlerUtils.WriteError(w, accessError(err))
			return
		}
	}
	err = h.api.User().SaveAdmin(entity)
	if err != nil {
		handlerUtils.WriteError(w, userAPIError(err))
		return
	}
}

// addedPolicies returns the ids in next that are not in current.
func addedPolicies(current, next []string) []string {
	added := make([]string, 0)
	for _, id := range next {
		if !utils.ContainsString(current, id) && !utils.ContainsString(added, id) {
			added = append(added, id)
		}
	}
	return added
}

func (h *Routes) createUserWithPassword(user *userTY.User, plainPassword string) error {
	return h.api.User().Create(user, plainPassword)
}

func (h *Routes) deleteUsers(w http.ResponseWriter, r *http.Request) {
	IDs := make([]string, 0)
	updateFn := func(f []storageTY.Filter, p *storageTY.Pagination, d []byte) (interface{}, error) {
		if len(IDs) == 0 {
			return nil, handlerUtils.BadRequest(errors.New("supply id(s)"))
		}
		subject, err := middleware.SubjectFromRequest(r)
		if err != nil {
			return nil, unauthenticated(err)
		}
		for _, id := range IDs {
			if id == subject.UserID {
				return nil, handlerUtils.BadRequest(errors.New("cannot delete the current user"))
			}
			user, err := h.api.User().GetByID(id)
			if errors.Is(err, storageTY.ErrNoDocuments) {
				continue // nothing to delete
			}
			if err != nil {
				// any other lookup failure must not skip the authorization check
				return nil, err
			}
			if err := h.api.Policy().AuthorizeManageUser(subject, &user); err != nil {
				return nil, accessError(err)
			}
		}
		count, err := h.api.User().Delete(IDs)
		if err != nil {
			return nil, err
		}
		return count, nil
	}
	handlerUtils.UpdateData(w, r, &IDs, updateFn)
}
