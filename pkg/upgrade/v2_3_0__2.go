package upgrade

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	entitiesAPI "github.com/mycontroller-org/server/v2/pkg/api/entities"
	"github.com/mycontroller-org/server/v2/pkg/types"
	dashboardTY "github.com/mycontroller-org/server/v2/pkg/types/dashboard"
	policyTY "github.com/mycontroller-org/server/v2/pkg/types/policy"
	userTY "github.com/mycontroller-org/server/v2/pkg/types/user"
	storageTY "github.com/mycontroller-org/server/v2/plugin/database/storage/types"
	"go.uber.org/zap"
)

const dashboardOwnerPage = int64(20)

// Dashboards saved before ownership have no owner. Assign each of those to
// one admin user so the running server does not keep a special case for them.
func upgrade_2_3_0__2(ctx context.Context, logger *zap.Logger, storage storageTY.Plugin, api *entitiesAPI.API) error {
	return migrateDashboardOwners(logger, storage)
}

func migrateDashboardOwners(logger *zap.Logger, storage storageTY.Plugin) error {
	users, err := loadUsers(storage)
	if err != nil {
		logger.Error("error on getting users", zap.Error(err))
		return err
	}
	dashboards, err := loadDashboards(storage)
	if err != nil {
		logger.Error("error on getting dashboards", zap.Error(err))
		return err
	}

	needsOwner := 0
	for i := range dashboards {
		if dashboardHasNoOwner(&dashboards[i]) {
			needsOwner++
		}
	}
	var owner userTY.User
	if needsOwner > 0 {
		chosen, ok := chooseDashboardOwner(users)
		if !ok {
			return fmt.Errorf("cannot assign %d dashboard(s): no admin user is available", needsOwner)
		}
		owner = chosen
	}

	byID := make(map[string]userTY.User, len(users))
	byName := make(map[string]userTY.User, len(users))
	for _, user := range users {
		if id := strings.TrimSpace(user.ID); id != "" {
			byID[id] = user
		}
		if name := strings.TrimSpace(user.Username); name != "" {
			byName[name] = user
		}
	}

	assigned := 0
	backfilled := 0
	for i := range dashboards {
		cfg := dashboards[i]
		changed := false
		if dashboardHasNoOwner(&cfg) {
			cfg.Owner = strings.TrimSpace(owner.Username)
			cfg.OwnerID = strings.TrimSpace(owner.ID)
			changed = true
			assigned++
		} else if fillDashboardOwner(&cfg, byID, byName) {
			changed = true
			backfilled++
		}
		if !changed {
			continue
		}
		err := storage.Upsert(types.EntityDashboard, &cfg, []storageTY.Filter{{Key: types.KeyID, Value: cfg.ID}})
		if err != nil {
			logger.Error("error on assigning dashboard owner", zap.String("id", cfg.ID), zap.Error(err))
			return err
		}
	}
	if assigned > 0 || backfilled > 0 {
		logger.Info("assigned owners to existing dashboards",
			zap.Int("assigned", assigned),
			zap.Int("backfilled", backfilled),
			zap.String("owner", owner.Username),
		)
	}
	return nil
}

func dashboardHasNoOwner(cfg *dashboardTY.Config) bool {
	return cfg != nil && strings.TrimSpace(cfg.Owner) == "" && strings.TrimSpace(cfg.OwnerID) == ""
}

// fillDashboardOwner writes the missing half of an owner that is already set.
// A dashboard with neither owner nor owner id is left for chooseDashboardOwner.
func fillDashboardOwner(cfg *dashboardTY.Config, byID, byName map[string]userTY.User) bool {
	owner := strings.TrimSpace(cfg.Owner)
	ownerID := strings.TrimSpace(cfg.OwnerID)
	if ownerID == "" {
		user, ok := byName[owner]
		if !ok || strings.TrimSpace(user.ID) == "" {
			return false
		}
		cfg.Owner = user.Username
		cfg.OwnerID = user.ID
		return cfg.Owner != owner || cfg.OwnerID != ownerID
	}
	if owner == "" {
		user, ok := byID[ownerID]
		if !ok || strings.TrimSpace(user.Username) == "" {
			return false
		}
		cfg.Owner = user.Username
		return true
	}
	return false
}

// chooseDashboardOwner picks who receives dashboards that have no owner.
// A zero createdOn sorts after a real timestamp. A disabled admin is chosen
// ahead of an enabled user who does not have the admin policy.
func chooseDashboardOwner(users []userTY.User) (userTY.User, bool) {
	admins := make([]userTY.User, 0, len(users))
	for _, user := range users {
		if userHasAdminPolicy(user) && strings.TrimSpace(user.Username) != "" {
			admins = append(admins, user)
		}
	}
	pool := admins
	if len(pool) == 0 && len(users) == 1 && strings.TrimSpace(users[0].Username) != "" {
		pool = users
	}
	if len(pool) == 0 {
		return userTY.User{}, false
	}
	enabled := make([]userTY.User, 0, len(pool))
	for _, user := range pool {
		if user.Enabled {
			enabled = append(enabled, user)
		}
	}
	if len(enabled) > 0 {
		pool = enabled
	}
	sort.SliceStable(pool, func(i, j int) bool {
		return dashboardOwnerLess(pool[i], pool[j])
	})
	return pool[0], true
}

func userHasAdminPolicy(user userTY.User) bool {
	for _, policy := range user.Policies {
		if strings.TrimSpace(policy) == policyTY.PolicyAdmin {
			return true
		}
	}
	return false
}

func dashboardOwnerLess(a, b userTY.User) bool {
	aAdmin := strings.TrimSpace(a.Username) == "admin"
	bAdmin := strings.TrimSpace(b.Username) == "admin"
	if aAdmin != bAdmin {
		return aAdmin
	}
	aZero := a.CreatedOn.IsZero()
	bZero := b.CreatedOn.IsZero()
	if aZero != bZero {
		return !aZero
	}
	if !a.CreatedOn.Equal(b.CreatedOn) {
		return a.CreatedOn.Before(b.CreatedOn)
	}
	if a.Username != b.Username {
		return a.Username < b.Username
	}
	return a.ID < b.ID
}

func loadUsers(storage storageTY.Plugin) ([]userTY.User, error) {
	return loadPage[userTY.User](storage, types.EntityUser)
}

func loadDashboards(storage storageTY.Plugin) ([]dashboardTY.Config, error) {
	return loadPage[dashboardTY.Config](storage, types.EntityDashboard)
}

func loadPage[T any](storage storageTY.Plugin, entity string) ([]T, error) {
	all := make([]T, 0)
	offset := int64(0)
	for {
		pagination := &storageTY.Pagination{Limit: dashboardOwnerPage, Offset: offset}
		rows := make([]T, 0)
		result, err := storage.Find(entity, &rows, nil, pagination)
		if err != nil {
			return nil, err
		}
		data, ok := result.Data.(*[]T)
		if !ok || data == nil {
			return nil, errors.New("received invalid type")
		}
		all = append(all, (*data)...)
		offset += dashboardOwnerPage
		if result.Count < offset {
			break
		}
	}
	return all, nil
}
