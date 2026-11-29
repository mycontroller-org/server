package policy

import (
	"errors"
	"fmt"
	"strings"

	policyTY "github.com/mycontroller-org/server/v2/pkg/types/policy"
)

// ErrInvalidStatement reports a statement that cannot be evaluated as written.
var ErrInvalidStatement = errors.New("invalid statement")

// NormalizeStatements validates statements and rewrites them in canonical form.
//
// The evaluator ignores a statement whose effect is neither Allow nor Deny, so a
// mistyped "Deny" would silently deny nothing. Reject it instead, together with
// statements that name no action or no resource (they can never match).
// Effects are stored canonically ("Allow" / "Deny"); empty means Allow.
func NormalizeStatements(statements []policyTY.Statement) ([]policyTY.Statement, error) {
	out := make([]policyTY.Statement, 0, len(statements))
	for index, st := range statements {
		effect := normalizeEffect(st.Effect)
		if effect != policyTY.EffectAllow && effect != policyTY.EffectDeny {
			return nil, fmt.Errorf("%w %d: effect must be %s or %s, got %q",
				ErrInvalidStatement, index+1, policyTY.EffectAllow, policyTY.EffectDeny, st.Effect)
		}
		actions := trimNonEmpty(st.Actions)
		if len(actions) == 0 {
			return nil, fmt.Errorf("%w %d: no actions", ErrInvalidStatement, index+1)
		}
		resources := trimNonEmpty(st.Resources)
		if len(resources) == 0 {
			return nil, fmt.Errorf("%w %d: no resources", ErrInvalidStatement, index+1)
		}
		out = append(out, policyTY.Statement{Effect: effect, Actions: actions, Resources: resources})
	}
	return out, nil
}

func trimNonEmpty(values []string) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}
