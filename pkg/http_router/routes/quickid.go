package routes

import (
	"net/http"

	middleware "github.com/mycontroller-org/server/v2/pkg/http_router/middleware"
	"github.com/mycontroller-org/server/v2/pkg/json"
	handlerUtils "github.com/mycontroller-org/server/v2/pkg/utils/http_handler"
)

// RegisterQuickIDRoutes registers quickId api
func (h *Routes) registerQuickIDRoutes() {
	h.router.HandleFunc("/api/quickid", h.getResources).Methods(http.MethodGet)
}

func (h *Routes) getResources(w http.ResponseWriter, r *http.Request) {
	query, err := handlerUtils.ReceivedQueryMap(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	ids := query["id"]
	if len(ids) == 0 {
		http.Error(w, "there is no id supplied", http.StatusBadRequest)
		return
	}

	// Drop ids this caller cannot read. A widget asks for every resource on
	// the dashboard; one denied id must not hide the rest or return that data.
	subject, err := middleware.SubjectFromRequest(r)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	allowed, denied, err := h.api.Policy().FilterQuickIDs(subject, ids)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if len(allowed) == 0 {
		if denied > 0 {
			http.Error(w, "403 Forbidden", http.StatusForbidden)
			return
		}
		http.Error(w, "there is no id supplied", http.StatusBadRequest)
		return
	}

	result, err := h.quickIdAPI.GetResources(allowed)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data, err := json.Marshal(result)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	handlerUtils.WriteResponse(w, data)
}
