package policy

import (
	"testing"

	policyTY "github.com/mycontroller-org/server/v2/pkg/types/policy"
)

func TestDottedGatewayIdDenyDoesNotMatchNode(t *testing.T) {
	cases := []struct {
		pattern, resource string
		want              bool
	}{
		{"gateway:lab.west", "node:lab.west", false},
		{"gateway:lab.west", "source:lab.west.s1", false},
		{"gateway:lab.west", "field:lab.west.s1.temp", false},
		{"gateway:lab.west", "metric:lab.west.s1.temp", false},
		{"gateway:lab.west", "gateway:lab.west", true},
		{"gateway:lab", "metric:lab.1.s1.temp", true},
		{"field:lab.1.s1.temp", "metric:lab.1.s1.temp", true},
	}
	for _, c := range cases {
		if got := MatchResourceDenyCascade(c.pattern, c.resource); got != c.want {
			t.Errorf("MatchResourceDenyCascade(%q,%q)=%v want %v", c.pattern, c.resource, got, c.want)
		}
	}
}

func TestGetGrantsMetricUntilDenied(t *testing.T) {
	device := []policyTY.Statement{{
		Effect:    policyTY.EffectAllow,
		Actions:   []string{"get", "list"},
		Resources: []string{"node:lab.1"},
	}}
	if !statementsAllow(device, "get", "metric:lab.1.s.temp") {
		t.Fatal("get on a node must grant metrics under that node")
	}
	if statementsAllow(device, "get", "metric:lab.2.s.temp") {
		t.Fatal("node get must not grant another node's metrics")
	}
	blocked := append(device, policyTY.Statement{
		Effect:    policyTY.EffectDeny,
		Actions:   []string{"get", "list"},
		Resources: []string{"metric"},
	})
	if statementsAllow(blocked, "get", "metric:lab.1.s.temp") {
		t.Fatal("deny metric must block the series")
	}
	if !statementsAllow(blocked, "get", "field:lab.1.s.temp") {
		t.Fatal("deny metric must leave field get in place")
	}
}
