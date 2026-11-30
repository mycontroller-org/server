package routes

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	middleware "github.com/mycontroller-org/server/v2/pkg/http_router/middleware"
	"github.com/mycontroller-org/server/v2/pkg/json"
	types "github.com/mycontroller-org/server/v2/pkg/types"
	dashboardTY "github.com/mycontroller-org/server/v2/pkg/types/dashboard"
	filterSort "github.com/mycontroller-org/server/v2/pkg/utils/filter_sort"
	handlerUtils "github.com/mycontroller-org/server/v2/pkg/utils/http_handler"
	storageTY "github.com/mycontroller-org/server/v2/plugin/database/storage/types"
)

// RegisterDashboardRoutes registers dashboard api
func (h *Routes) registerDashboardRoutes() {
	h.router.HandleFunc("/api/dashboard", h.listDashboards).Methods(http.MethodGet)
	h.router.HandleFunc("/api/dashboard/{id}", h.getDashboard).Methods(http.MethodGet)
	h.router.HandleFunc("/api/dashboard", h.updateDashboard).Methods(http.MethodPost)
	h.router.HandleFunc("/api/dashboard", h.deleteDashboards).Methods(http.MethodDelete)
}

func (h *Routes) listDashboards(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	filters, page, err := handlerUtils.Params(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	filters, err = handlerUtils.ApplyListQueryScope(r, types.EntityDashboard, filters)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	callerID, caller, err := h.caller(r)
	if err != nil {
		handlerUtils.WriteError(w, err)
		return
	}

	// Ownership is not a storage column the list filter can express (owner OR
	// share, plus legacy rows). Load the policy-scoped rows, then keep the ones
	// this user may see, then apply the requested page.
	all := make([]dashboardTY.Config, 0)
	fetchPage := &storageTY.Pagination{Limit: -1, Offset: 0, SortBy: page.SortBy}
	if _, err = h.storage.Find(types.EntityDashboard, &all, filters, fetchPage); err != nil {
		handlerUtils.WriteError(w, err)
		return
	}

	visible := make([]interface{}, 0, len(all))
	for i := range all {
		if dashboardTY.Visible(&all[i], callerID, caller) {
			visible = append(visible, all[i])
		}
	}
	paged, count := filterSort.Sort(visible, page)
	out := make([]dashboardTY.Config, 0, len(paged))
	for _, item := range paged {
		cfg, ok := item.(dashboardTY.Config)
		if !ok {
			handlerUtils.WriteError(w, errors.New("dashboard list item has the wrong type"))
			return
		}
		out = append(out, cfg)
	}
	payload, err := json.Marshal(&storageTY.Result{
		Count:  count,
		Limit:  page.Limit,
		Offset: page.Offset,
		Data:   out,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	handlerUtils.WriteResponse(w, payload)
}

func (h *Routes) getDashboard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	filters, _, err := handlerUtils.Params(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	entity := &dashboardTY.Config{}
	if err = h.storage.FindOne(types.EntityDashboard, entity, filters); err != nil {
		handlerUtils.WriteError(w, err)
		return
	}
	callerID, caller, err := h.caller(r)
	if err != nil {
		handlerUtils.WriteError(w, err)
		return
	}
	if !dashboardTY.Visible(entity, callerID, caller) {
		handlerUtils.WriteError(w, handlerUtils.Forbidden(dashboardTY.ErrDashboardDenied))
		return
	}
	payload, err := json.Marshal(entity)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	handlerUtils.WriteResponse(w, payload)
}

func (h *Routes) updateDashboard(w http.ResponseWriter, r *http.Request) {
	bwFunc := func(d interface{}, _ *[]storageTY.Filter) error {
		entity := d.(*dashboardTY.Config)
		if entity.ID == "" {
			return handlerUtils.BadRequest(errors.New("id should not be an empty"))
		}
		callerID, caller, err := h.caller(r)
		if err != nil {
			return err
		}

		existing := &dashboardTY.Config{}
		err = h.storage.FindOne(types.EntityDashboard, existing, []storageTY.Filter{{Key: types.KeyID, Value: entity.ID}})
		if err != nil && !errors.Is(err, storageTY.ErrNoDocuments) {
			return err
		}
		var stored *dashboardTY.Config
		if err == nil {
			stored = existing
		}
		if err = dashboardTY.ApplyOwnership(stored, entity, callerID, caller); err != nil {
			return dashboardAccessError(err)
		}
		if stored == nil || !dashboardTY.SameShares(entity.Shares, stored.Shares) {
			shares, shareErr := h.canonicalizeShares(entity.OwnerID, entity.Owner, entity.Shares)
			if shareErr != nil {
				return shareErr
			}
			entity.Shares = shares
		}
		if stored != nil {
			entity.CreatedOn = stored.CreatedOn
		}
		return nil
	}
	handlerUtils.SaveEntity(h.storage, w, r, types.EntityDashboard, &dashboardTY.Config{}, bwFunc)
}

func (h *Routes) deleteDashboards(w http.ResponseWriter, r *http.Request) {
	ids := []string{}
	updateFn := func(_ []storageTY.Filter, _ *storageTY.Pagination, _ []byte) (interface{}, error) {
		if len(ids) == 0 {
			return nil, handlerUtils.BadRequest(errors.New("supply id(s)"))
		}
		callerID, caller, err := h.caller(r)
		if err != nil {
			return nil, err
		}
		for _, id := range ids {
			existing := &dashboardTY.Config{}
			err = h.storage.FindOne(types.EntityDashboard, existing, []storageTY.Filter{{Key: types.KeyID, Value: id}})
			if errors.Is(err, storageTY.ErrNoDocuments) {
				continue
			}
			if err != nil {
				return nil, err
			}
			if !dashboardTY.CanDelete(existing, callerID, caller) {
				return nil, handlerUtils.Forbidden(fmt.Errorf("dashboard %s: %w", id, dashboardTY.ErrDashboardDenied))
			}
		}
		count, err := h.api.Dashboard().Delete(ids)
		if err != nil {
			return nil, err
		}
		return fmt.Sprintf("deleted: %d", count), nil
	}
	handlerUtils.UpdateData(w, r, &ids, updateFn)
}

func (h *Routes) caller(r *http.Request) (string, string, error) {
	subject, err := middleware.SubjectFromRequest(r)
	if err != nil {
		return "", "", handlerUtils.WithStatus(http.StatusUnauthorized, err)
	}
	user, err := h.api.User().GetByID(subject.UserID)
	if err != nil {
		return "", "", err
	}
	username := strings.TrimSpace(user.Username)
	if username == "" {
		return "", "", handlerUtils.Forbidden(errors.New("user has no username"))
	}
	id := strings.TrimSpace(user.ID)
	if id == "" {
		id = subject.UserID
	}
	return id, username, nil
}

func (h *Routes) canonicalizeShares(ownerID, ownerName string, shares []dashboardTY.Share) ([]dashboardTY.Share, error) {
	ownerID = strings.TrimSpace(ownerID)
	ownerName = strings.TrimSpace(ownerName)
	seen := make(map[string]struct{}, len(shares))
	for i, share := range shares {
		user, err := h.api.User().GetByUsername(share.Username)
		if err != nil {
			if errors.Is(err, storageTY.ErrNoDocuments) {
				return nil, handlerUtils.BadRequest(fmt.Errorf("%w: unknown user %q", dashboardTY.ErrInvalidShare, share.Username))
			}
			return nil, err
		}
		if (ownerID != "" && user.ID == ownerID) || (ownerName != "" && user.Username == ownerName) {
			return nil, handlerUtils.BadRequest(fmt.Errorf("%w: cannot share with the owner", dashboardTY.ErrInvalidShare))
		}
		if _, ok := seen[user.ID]; ok {
			return nil, handlerUtils.BadRequest(fmt.Errorf("%w: duplicate username %q", dashboardTY.ErrInvalidShare, user.Username))
		}
		if user.ID != "" {
			seen[user.ID] = struct{}{}
		}
		shares[i].Username = user.Username
		shares[i].UserID = user.ID
	}
	return shares, nil
}

func dashboardAccessError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, dashboardTY.ErrDashboardDenied) || errors.Is(err, dashboardTY.ErrDashboardReadOnly) {
		return handlerUtils.Forbidden(err)
	}
	if errors.Is(err, dashboardTY.ErrOwnerMismatch) || errors.Is(err, dashboardTY.ErrInvalidShare) {
		return handlerUtils.BadRequest(err)
	}
	return err
}
