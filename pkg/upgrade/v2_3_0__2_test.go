package upgrade

import (
	"fmt"
	"testing"
	"time"

	dashboardTY "github.com/mycontroller-org/server/v2/pkg/types/dashboard"
	policyTY "github.com/mycontroller-org/server/v2/pkg/types/policy"
	userTY "github.com/mycontroller-org/server/v2/pkg/types/user"
	storageTY "github.com/mycontroller-org/server/v2/plugin/database/storage/types"
	"go.uber.org/zap"
)

func TestChooseDashboardOwner(t *testing.T) {
	early := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	later := early.Add(time.Hour)

	owner, ok := chooseDashboardOwner([]userTY.User{
		{ID: "1", Username: "cara", Enabled: true, Policies: []string{policyTY.PolicyAdmin}, CreatedOn: early},
		{ID: "2", Username: "admin", Enabled: true, Policies: []string{policyTY.PolicyAdmin}, CreatedOn: later},
	})
	if !ok || owner.Username != "admin" {
		t.Fatalf("admin username wins, got %+v ok=%v", owner, ok)
	}

	owner, ok = chooseDashboardOwner([]userTY.User{
		{ID: "1", Username: "zoe", Enabled: true, Policies: []string{policyTY.PolicyAdmin}, CreatedOn: later},
		{ID: "2", Username: "cara", Enabled: true, Policies: []string{policyTY.PolicyAdmin}, CreatedOn: early},
	})
	if !ok || owner.Username != "cara" {
		t.Fatalf("earliest admin wins, got %+v", owner)
	}

	owner, ok = chooseDashboardOwner([]userTY.User{
		{ID: "1", Username: "old", Enabled: false, Policies: []string{policyTY.PolicyAdmin}, CreatedOn: early},
		{ID: "2", Username: "live", Enabled: true, Policies: []string{policyTY.PolicyReadWrite}, CreatedOn: later},
	})
	if !ok || owner.Username != "old" {
		t.Fatalf("disabled admin still wins over a non-admin, got %+v", owner)
	}

	owner, ok = chooseDashboardOwner([]userTY.User{
		{ID: "1", Username: "only", Enabled: true, Policies: []string{policyTY.PolicyReadWrite}},
	})
	if !ok || owner.Username != "only" {
		t.Fatalf("single user is used, got %+v ok=%v", owner, ok)
	}

	_, ok = chooseDashboardOwner([]userTY.User{
		{ID: "1", Username: "a", Enabled: true},
		{ID: "2", Username: "b", Enabled: true},
	})
	if ok {
		t.Fatal("several non-admin users are not a guess")
	}
}

func TestMigrateDashboardOwners(t *testing.T) {
	early := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	store := &ownerStore{
		users: []userTY.User{
			{ID: "admin-id", Username: "admin", Enabled: true, Policies: []string{policyTY.PolicyAdmin}, CreatedOn: early},
			{ID: "bob-id", Username: "bob", Enabled: true, Policies: []string{policyTY.PolicyReadWrite}},
		},
		dashboards: []dashboardTY.Config{
			{ID: "old", Title: "kitchen", Widgets: []dashboardTY.Widget{{ID: "w1", Title: "lamp"}}},
			{ID: "named", Owner: "bob", Title: "named"},
			{ID: "kept", Owner: "bob", OwnerID: "bob-id", Title: "kept"},
		},
	}
	if err := migrateDashboardOwners(zap.NewNop(), store); err != nil {
		t.Fatal(err)
	}
	old := store.dashboard("old")
	if old.Owner != "admin" || old.OwnerID != "admin-id" || old.Title != "kitchen" || len(old.Widgets) != 1 || old.Widgets[0].Title != "lamp" {
		t.Fatalf("unowned %+v", old)
	}
	named := store.dashboard("named")
	if named.Owner != "bob" || named.OwnerID != "bob-id" {
		t.Fatalf("name was not backfilled: %+v", named)
	}
	kept := store.dashboard("kept")
	if kept.Owner != "bob" || kept.OwnerID != "bob-id" {
		t.Fatalf("owned dashboard changed: %+v", kept)
	}
	if store.upserts != 2 {
		t.Fatalf("upserts %d", store.upserts)
	}
}

func TestMigrateDashboardOwnersPages(t *testing.T) {
	store := &ownerStore{
		users: []userTY.User{{ID: "u", Username: "admin", Enabled: true, Policies: []string{policyTY.PolicyAdmin}}},
	}
	for i := 0; i < int(dashboardOwnerPage)+1; i++ {
		store.dashboards = append(store.dashboards, dashboardTY.Config{ID: fmt.Sprintf("d%d", i)})
	}
	if err := migrateDashboardOwners(zap.NewNop(), store); err != nil {
		t.Fatal(err)
	}
	for _, cfg := range store.dashboards {
		if cfg.Owner != "admin" || cfg.OwnerID != "u" {
			t.Fatalf("page missed %+v", cfg)
		}
	}
}

func TestMigrateDashboardOwnersRefusesToGuess(t *testing.T) {
	store := &ownerStore{
		users: []userTY.User{
			{ID: "1", Username: "a", Enabled: true},
			{ID: "2", Username: "b", Enabled: true},
		},
		dashboards: []dashboardTY.Config{{ID: "old", Title: "kitchen"}},
	}
	err := migrateDashboardOwners(zap.NewNop(), store)
	if err == nil {
		t.Fatal("expected an error")
	}
	if store.upserts != 0 || store.dashboard("old").Owner != "" {
		t.Fatalf("wrote an owner without a chosen user: %+v upserts=%d", store.dashboard("old"), store.upserts)
	}
}

type ownerStore struct {
	users      []userTY.User
	dashboards []dashboardTY.Config
	upserts    int
}

func (s *ownerStore) dashboard(id string) dashboardTY.Config {
	for _, cfg := range s.dashboards {
		if cfg.ID == id {
			return cfg
		}
	}
	return dashboardTY.Config{}
}

func (s *ownerStore) Find(entityName string, out interface{}, _ []storageTY.Filter, pagination *storageTY.Pagination) (*storageTY.Result, error) {
	offset := int64(0)
	limit := int64(0)
	if pagination != nil {
		offset = pagination.Offset
		limit = pagination.Limit
	}
	switch dest := out.(type) {
	case *[]userTY.User:
		pageInto(dest, s.users, offset, limit)
		return &storageTY.Result{Count: int64(len(s.users)), Offset: offset, Limit: limit, Data: out}, nil
	case *[]dashboardTY.Config:
		pageInto(dest, s.dashboards, offset, limit)
		return &storageTY.Result{Count: int64(len(s.dashboards)), Offset: offset, Limit: limit, Data: out}, nil
	default:
		return nil, fmt.Errorf("unexpected type %T", out)
	}
}

func (s *ownerStore) Upsert(entityName string, data interface{}, _ []storageTY.Filter) error {
	cfg, ok := data.(*dashboardTY.Config)
	if !ok || entityName != "dashboard" {
		return fmt.Errorf("unexpected upsert %s %T", entityName, data)
	}
	for i := range s.dashboards {
		if s.dashboards[i].ID == cfg.ID {
			s.dashboards[i] = *cfg
			s.upserts++
			return nil
		}
	}
	return fmt.Errorf("missing dashboard %s", cfg.ID)
}

func (s *ownerStore) Name() string                     { return "fake" }
func (s *ownerStore) Ping() error                      { return nil }
func (s *ownerStore) Close() error                     { return nil }
func (s *ownerStore) Insert(string, interface{}) error { return nil }
func (s *ownerStore) Update(string, interface{}, []storageTY.Filter) error {
	return nil
}
func (s *ownerStore) FindOne(string, interface{}, []storageTY.Filter) error { return nil }
func (s *ownerStore) Delete(string, []storageTY.Filter) (int64, error)      { return 0, nil }
func (s *ownerStore) Pause() error                                          { return nil }
func (s *ownerStore) Resume() error                                         { return nil }
func (s *ownerStore) ClearDatabase() error                                  { return nil }
func (s *ownerStore) DoStartupImport() (bool, string, string)               { return false, "", "" }

func pageInto[T any](dest *[]T, all []T, offset, limit int64) {
	if offset < 0 || offset > int64(len(all)) {
		offset = int64(len(all))
	}
	end := int64(len(all))
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}
	*dest = append([]T(nil), all[offset:end]...)
}
