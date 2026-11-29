package routes

import (
	"errors"
	"net/http"

	policyAPI "github.com/mycontroller-org/server/v2/pkg/api/policy"
	middleware "github.com/mycontroller-org/server/v2/pkg/http_router/middleware"
	types "github.com/mycontroller-org/server/v2/pkg/types"
	policyTY "github.com/mycontroller-org/server/v2/pkg/types/policy"
	handlerUtils "github.com/mycontroller-org/server/v2/pkg/utils/http_handler"
	storageTY "github.com/mycontroller-org/server/v2/plugin/database/storage/types"
)

func (h *Routes) registerPolicyRoutes() {
	h.router.HandleFunc("/api/policy", h.listPolicies).Methods(http.MethodGet)
	h.router.HandleFunc("/api/policy/{id}", h.getPolicy).Methods(http.MethodGet)
	h.router.HandleFunc("/api/policy", h.updatePolicy).Methods(http.MethodPost)
	h.router.HandleFunc("/api/policy", h.deletePolicies).Methods(http.MethodDelete)
}

func (h *Routes) listPolicies(w http.ResponseWriter, r *http.Request) {
	entityFn := func(f []storageTY.Filter, p *storageTY.Pagination) (interface{}, error) {
		return h.api.Policy().List(f, p)
	}
	handlerUtils.LoadData(w, r, entityFn)
}

func (h *Routes) getPolicy(w http.ResponseWriter, r *http.Request) {
	handlerUtils.FindOne(h.storage, w, r, types.EntityPolicy, &policyTY.Policy{})
}

func (h *Routes) updatePolicy(w http.ResponseWriter, r *http.Request) {
	entity := &policyTY.Policy{}
	err := handlerUtils.LoadEntity(w, r, entity)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if entity.ID == "" {
		http.Error(w, "id should not be an empty", http.StatusBadRequest)
		return
	}
	// a policy may only grant what its author already holds, otherwise anyone who
	// may write policies could widen one that is attached to themselves. Editing an
	// existing policy also requires holding everything it grants today.
	if err := h.authorizePolicyWrite(r, entity.ID, entity.Statements); err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	err = h.api.Policy().Save(entity)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, policyAPI.ErrSystemPolicyImmutable) || errors.Is(err, policyAPI.ErrSystemFlagNotAllowed) ||
			errors.Is(err, policyAPI.ErrInvalidStatement) {
			status = http.StatusBadRequest
		}
		http.Error(w, err.Error(), status)
		return
	}
}

// authorizePolicyWrite checks the caller holds everything the policy grants, before
// and after the write. newStatements is nil for a delete.
func (h *Routes) authorizePolicyWrite(r *http.Request, id string, newStatements []policyTY.Statement) error {
	subject, err := middleware.SubjectFromRequest(r)
	if err != nil {
		return err
	}
	pac := h.api.Policy()
	if existing, err := pac.GetByID(id); err == nil && existing.ID != "" && !existing.System {
		if err := pac.AuthorizeStatementsGrant(subject, existing.Statements); err != nil {
			return err
		}
	}
	return pac.AuthorizeStatementsGrant(subject, newStatements)
}

func (h *Routes) deletePolicies(w http.ResponseWriter, r *http.Request) {
	IDs := make([]string, 0)
	updateFn := func(f []storageTY.Filter, p *storageTY.Pagination, d []byte) (interface{}, error) {
		if len(IDs) == 0 {
			return nil, errors.New("supply id(s)")
		}
		for _, id := range IDs {
			if err := h.authorizePolicyWrite(r, id, nil); err != nil {
				return nil, err
			}
		}
		count, err := h.api.Policy().Delete(IDs)
		if err != nil {
			return nil, err
		}
		return count, nil
	}
	handlerUtils.UpdateData(w, r, &IDs, updateFn)
}
