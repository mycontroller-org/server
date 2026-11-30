package policy

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	types "github.com/mycontroller-org/server/v2/pkg/types"
	policyTY "github.com/mycontroller-org/server/v2/pkg/types/policy"
	quickIdUL "github.com/mycontroller-org/server/v2/pkg/utils/quick_id"
)

// AuthorizeQuickIDRequest enforces access for GET /api/quickid?id=...
// Bare "quickid" in a policy only opens the API; each requested id is checked
// against the underlying resource (field:/node:/…), including device-tree cascade.
// A denied id is dropped from the query so the caller still receives the
// resources they may see. The request fails only when every id is denied.
func (a *API) AuthorizeQuickIDRequest(subject Subject, r *http.Request) error {
	ids := r.URL.Query()["id"]
	if len(ids) == 0 {
		// no targets: require generic quickid access
		return a.Allowed(subject, policyTY.ActionGet, policyTY.ResourceQuickID)
	}

	allowed, denied, err := a.FilterQuickIDs(subject, ids)
	if err != nil {
		return err
	}
	if len(allowed) == 0 {
		if denied > 0 {
			return fmt.Errorf("quickid: %w", ErrAccessDenied)
		}
		return a.Allowed(subject, policyTY.ActionGet, policyTY.ResourceQuickID)
	}
	if denied > 0 {
		q := r.URL.Query()
		q.Del("id")
		for _, id := range allowed {
			q.Add("id", id)
		}
		r.URL.RawQuery = q.Encode()
	}
	return nil
}

// FilterQuickIDs returns the ids subject may read. Blank ids are skipped.
// A malformed id fails the call. Denied ids are counted and omitted.
func (a *API) FilterQuickIDs(subject Subject, ids []string) (allowed []string, denied int, err error) {
	for _, quickID := range ids {
		quickID = strings.TrimSpace(quickID)
		if quickID == "" {
			continue
		}
		res, resErr := ResourceFromQuickID(quickID)
		if resErr != nil {
			return nil, 0, resErr
		}
		if allowErr := a.Allowed(subject, policyTY.ActionGet, res); allowErr != nil {
			if !errors.Is(allowErr, ErrAccessDenied) {
				return nil, 0, allowErr
			}
			denied++
			continue
		}
		allowed = append(allowed, quickID)
	}
	return allowed, denied, nil
}

// ResourceFromQuickID maps a quick id (e.g. field:gw.n.s.f) to a policy resource string.
func ResourceFromQuickID(quickID string) (string, error) {
	rt, kv, err := quickIdUL.EntityKeyValueMap(quickID)
	if err != nil {
		return "", err
	}

	switch strings.ToLower(rt) {
	case quickIdUL.QuickIdGateway:
		return FormatResource(policyTY.ResourceGateway, kv[types.KeyGatewayID]), nil
	case quickIdUL.QuickIdNode:
		return FormatResource(policyTY.ResourceNode, joinIDs(kv[types.KeyGatewayID], kv[types.KeyNodeID])), nil
	case quickIdUL.QuickIdSource:
		return FormatResource(policyTY.ResourceSource, joinIDs(kv[types.KeyGatewayID], kv[types.KeyNodeID], kv[types.KeySourceID])), nil
	case quickIdUL.QuickIdField:
		return FormatResource(policyTY.ResourceField, joinIDs(
			kv[types.KeyGatewayID], kv[types.KeyNodeID], kv[types.KeySourceID], kv[types.KeyFieldID],
		)), nil
	case quickIdUL.QuickIdTask:
		return FormatResource(policyTY.ResourceTask, firstNonEmpty(kv[types.KeyID], kv["id"])), nil
	case quickIdUL.QuickIdSchedule:
		return FormatResource(policyTY.ResourceSchedule, firstNonEmpty(kv[types.KeyID], kv["id"])), nil
	case quickIdUL.QuickIdHandler:
		return FormatResource(policyTY.ResourceHandler, firstNonEmpty(kv[types.KeyID], kv["id"])), nil
	case quickIdUL.QuickIdFirmware:
		return FormatResource(policyTY.ResourceFirmware, firstNonEmpty(kv[types.KeyID], kv["id"])), nil
	case quickIdUL.QuickIdDataRepository, "datarepository":
		return FormatResource(policyTY.ResourceDataRepository, firstNonEmpty(kv[types.KeyID], kv["id"])), nil
	case quickIdUL.QuickIdForwardPayload, "forwardpayload":
		return FormatResource(policyTY.ResourceForwardPayload, firstNonEmpty(kv[types.KeyID], kv["id"])), nil
	default:
		// unknown: fall back to kind:rest so custom kinds still gate somehow
		if i := strings.Index(quickID, ":"); i > 0 {
			return FormatResource(normalizeKind(quickID[:i]), quickID[i+1:]), nil
		}
		return "", fmt.Errorf("unsupported quick id type: %s", rt)
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
