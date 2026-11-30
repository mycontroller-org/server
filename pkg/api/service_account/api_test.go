package service_account

import (
	"context"
	"errors"
	"testing"

	policyAPI "github.com/mycontroller-org/server/v2/pkg/api/policy"
	types "github.com/mycontroller-org/server/v2/pkg/types"
	svcAccountTY "github.com/mycontroller-org/server/v2/pkg/types/service_account"
	"github.com/mycontroller-org/server/v2/pkg/utils/hashed"
	storageTY "github.com/mycontroller-org/server/v2/plugin/database/storage/types"
	"go.uber.org/zap"
)

func TestRegenerateReplacesTokenAndDropsTheOldOne(t *testing.T) {
	store := &memStore{}
	api := New(context.Background(), zap.NewNop(), store)

	created, err := api.Create(&svcAccountTY.ServiceAccount{
		UserID:      "user-1",
		Username:    "alice",
		Name:        "ci-bot",
		Description: "kept",
		Enabled:     true,
		NeverExpire: true,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	oldRaw, err := svcAccountTY.ParseToken(created.Token)
	if err != nil {
		t.Fatalf("parse created token: %v", err)
	}
	before, err := api.GetByID(created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	cache := policyAPI.New(context.Background(), zap.NewNop(), store).Cache()
	if _, err := cache.GetToken(oldRaw.ID); err != nil {
		t.Fatalf("old token should authenticate before regenerate: %v", err)
	}

	rotated, err := api.Regenerate(created.ID)
	if err != nil {
		t.Fatalf("regenerate: %v", err)
	}
	if rotated.ID != created.ID {
		t.Fatalf("account id changed: %s", rotated.ID)
	}
	newRaw, err := svcAccountTY.ParseToken(rotated.Token)
	if err != nil {
		t.Fatalf("parse regenerated token: %v", err)
	}
	if newRaw.ID == oldRaw.ID || newRaw.Token == oldRaw.Token {
		t.Fatal("regenerate returned the previous token")
	}

	after, err := api.GetByID(created.ID)
	if err != nil {
		t.Fatalf("get after: %v", err)
	}
	if after.Name != "ci-bot" || after.Description != "kept" || after.UserID != "user-1" || after.Username != "alice" {
		t.Fatalf("account fields changed: %+v", after)
	}
	if after.Enabled != before.Enabled || !after.CreatedOn.Equal(before.CreatedOn) || after.NeverExpire != before.NeverExpire {
		t.Fatalf("account metadata changed: before=%+v after=%+v", before, after)
	}
	if after.Token.ID != newRaw.ID {
		t.Fatalf("stored token id %s, returned %s", after.Token.ID, newRaw.ID)
	}
	if after.Token.Token == newRaw.Token {
		t.Fatal("stored the raw secret instead of a hash")
	}
	if !hashed.IsValidPassword(after.Token.Token, newRaw.Token) {
		t.Fatal("new secret does not match the stored hash")
	}
	if hashed.IsValidPassword(after.Token.Token, oldRaw.Token) {
		t.Fatal("old secret still matches the stored hash")
	}
	if _, err := api.GetByTokenID(oldRaw.ID); !errors.Is(err, storageTY.ErrNoDocuments) {
		t.Fatalf("old token id still resolves: %v", err)
	}
	if _, err := cache.GetToken(oldRaw.ID); err == nil {
		t.Fatal("old token id still authenticates from the cache")
	}
	cached, err := cache.GetToken(newRaw.ID)
	if err != nil {
		t.Fatalf("new token id does not authenticate: %v", err)
	}
	if cached.ID != created.ID || cached.Token.ID != newRaw.ID {
		t.Fatalf("cache has the wrong account: %+v", cached)
	}

	// a normal save must not rotate the token
	after.Token = svcAccountTY.Token{ID: "client-supplied", Token: "secret"}
	after.Name = "renamed"
	if err := api.Save(&after); err != nil {
		t.Fatalf("save: %v", err)
	}
	saved, err := api.GetByID(created.ID)
	if err != nil {
		t.Fatalf("get saved: %v", err)
	}
	if saved.Name != "renamed" {
		t.Fatalf("name not saved: %s", saved.Name)
	}
	if saved.Token.ID != newRaw.ID {
		t.Fatalf("save rotated the token id to %s", saved.Token.ID)
	}
}

func TestRegenerateRequiresID(t *testing.T) {
	api := New(context.Background(), zap.NewNop(), &memStore{})
	if _, err := api.Regenerate(""); err == nil {
		t.Fatal("expected an error for an empty id")
	}
}

// memStore is the slice of service accounts these tests write.
type memStore struct {
	accounts []svcAccountTY.ServiceAccount
}

func (m *memStore) Name() string { return "mem" }
func (m *memStore) Ping() error  { return nil }
func (m *memStore) Close() error { return nil }
func (m *memStore) Pause() error { return nil }
func (m *memStore) Resume() error {
	return nil
}
func (m *memStore) ClearDatabase() error {
	m.accounts = nil
	return nil
}
func (m *memStore) DoStartupImport() (bool, string, string) { return false, "", "" }
func (m *memStore) Insert(string, interface{}) error        { return errors.New("not used") }
func (m *memStore) Update(string, interface{}, []storageTY.Filter) error {
	return errors.New("not used")
}
func (m *memStore) Delete(string, []storageTY.Filter) (int64, error) { return 0, nil }
func (m *memStore) Find(string, interface{}, []storageTY.Filter, *storageTY.Pagination) (*storageTY.Result, error) {
	return &storageTY.Result{}, nil
}

func (m *memStore) Upsert(entityName string, data interface{}, _ []storageTY.Filter) error {
	if entityName != types.EntityServiceAccount {
		return errors.New("unexpected entity")
	}
	account, ok := data.(*svcAccountTY.ServiceAccount)
	if !ok {
		return errors.New("expected *ServiceAccount")
	}
	cp := *account
	for i := range m.accounts {
		if m.accounts[i].ID == cp.ID {
			m.accounts[i] = cp
			return nil
		}
	}
	m.accounts = append(m.accounts, cp)
	return nil
}

func (m *memStore) FindOne(entityName string, out interface{}, filters []storageTY.Filter) error {
	if entityName != types.EntityServiceAccount {
		return storageTY.ErrNoDocuments
	}
	dest, ok := out.(*svcAccountTY.ServiceAccount)
	if !ok {
		return errors.New("expected *ServiceAccount")
	}
	for _, account := range m.accounts {
		if accountMatches(account, filters) {
			*dest = account
			return nil
		}
	}
	return storageTY.ErrNoDocuments
}

func accountMatches(account svcAccountTY.ServiceAccount, filters []storageTY.Filter) bool {
	if len(filters) == 0 {
		return false
	}
	for _, filter := range filters {
		value, _ := filter.Value.(string)
		switch filter.Key {
		case types.KeyID:
			if account.ID != value {
				return false
			}
		case types.KeyTokenID:
			if account.Token.ID != value {
				return false
			}
		default:
			return false
		}
	}
	return true
}
