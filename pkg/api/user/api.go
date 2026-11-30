package user

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	policyAPI "github.com/mycontroller-org/server/v2/pkg/api/policy"
	svcAccountAPI "github.com/mycontroller-org/server/v2/pkg/api/service_account"
	types "github.com/mycontroller-org/server/v2/pkg/types"
	dashboardTY "github.com/mycontroller-org/server/v2/pkg/types/dashboard"
	policyTY "github.com/mycontroller-org/server/v2/pkg/types/policy"
	svcAccountTY "github.com/mycontroller-org/server/v2/pkg/types/service_account"
	userTY "github.com/mycontroller-org/server/v2/pkg/types/user"
	"github.com/mycontroller-org/server/v2/pkg/utils"
	"github.com/mycontroller-org/server/v2/pkg/utils/hashed"
	storageTY "github.com/mycontroller-org/server/v2/plugin/database/storage/types"
	"go.uber.org/zap"
)

var (
	// ErrUsernameExists is returned when another account already uses the username.
	ErrUsernameExists = errors.New("username already exists")
	// ErrInvalidUser is returned for a user payload that fails validation.
	ErrInvalidUser = errors.New("invalid request")
)

type UserAPI struct {
	ctx     context.Context
	logger  *zap.Logger
	storage storageTY.Plugin
}

func New(ctx context.Context, logger *zap.Logger, storage storageTY.Plugin) *UserAPI {
	return &UserAPI{
		ctx:     ctx,
		logger:  logger.Named("user_api"),
		storage: storage,
	}
}

// DefaultPolicies are attached to a new user created without any.
func DefaultPolicies() []string {
	return []string{policyTY.PolicyReadOnly}
}

func (u *UserAPI) notifyCache(user *userTY.User) {
	if user == nil {
		return
	}
	// keep access-control cache in sync
	policyAPI.New(u.ctx, u.logger, u.storage).NotifyUserUpdated(user)
}

// List by filter and pagination
func (u *UserAPI) List(filters []storageTY.Filter, pagination *storageTY.Pagination) (*storageTY.Result, error) {
	result := make([]userTY.User, 0)
	return u.storage.Find(types.EntityUser, &result, filters, pagination)
}

// Get returns a item
func (u *UserAPI) Get(filters []storageTY.Filter) (userTY.User, error) {
	result := userTY.User{}
	err := u.storage.FindOne(types.EntityUser, &result, filters)
	return result, err
}

// GetByID returns a item
func (u *UserAPI) GetByID(ID string) (userTY.User, error) {
	result := userTY.User{}
	filters := []storageTY.Filter{
		{Key: types.KeyID, Value: ID},
	}
	err := u.storage.FindOne(types.EntityUser, &result, filters)
	return result, err
}

// GetByUsername returns a item
func (u *UserAPI) GetByUsername(username string) (userTY.User, error) {
	result := userTY.User{}
	filters := []storageTY.Filter{
		{Key: types.KeyUsername, Value: username},
	}
	err := u.storage.FindOne(types.EntityUser, &result, filters)
	return result, err
}

// GetByEmail returns a item
func (u *UserAPI) GetByEmail(email string) (userTY.User, error) {
	result := userTY.User{}
	filters := []storageTY.Filter{
		{Key: types.KeyEmail, Value: email},
	}
	err := u.storage.FindOne(types.EntityUser, &result, filters)
	return result, err
}

// Save config into disk
func (u *UserAPI) Save(user *userTY.User) error {
	if user.ID == "" {
		user.ID = utils.RandUUID()
	}
	if user.Policies == nil {
		user.Policies = []string{}
	}
	filters := []storageTY.Filter{
		{Key: types.KeyID, Value: user.ID},
	}
	user.ModifiedOn = time.Now()
	existing, lookupErr := u.GetByID(user.ID)
	existingOn := time.Time{}
	isNew := false
	if lookupErr == nil {
		existingOn = existing.CreatedOn
	} else if errors.Is(lookupErr, storageTY.ErrNoDocuments) {
		isNew = true
		lookupErr = nil
	}
	if err := utils.StampCreatedOnLookup(&user.CreatedOn, existingOn, lookupErr, isNew); err != nil {
		return err
	}
	// usernames identify the account at login and when picking a service account
	// owner, so two accounts must never share one
	if user.Username != "" {
		other, err := u.GetByUsername(user.Username)
		if err == nil && other.ID != "" && other.ID != user.ID {
			return fmt.Errorf("%w: %s", ErrUsernameExists, user.Username)
		}
		if err != nil && !errors.Is(err, storageTY.ErrNoDocuments) {
			return err
		}
	}
	// Move dashboards before the user row so a reused username cannot observe
	// the new account first. A retry matches those rows by user id.
	if !isNew {
		oldName := strings.TrimSpace(existing.Username)
		newName := strings.TrimSpace(user.Username)
		if oldName != "" && newName != "" && oldName != newName {
			if err := u.syncDashboardUser(user.ID, oldName, newName, false); err != nil {
				return err
			}
		}
	}

	if err := u.storage.Upsert(types.EntityUser, user, filters); err != nil {
		return err
	}
	u.notifyCache(user)
	return nil
}

// Delete removes users together with their service accounts. A token whose
// owner is gone can never authenticate, so keeping it only leaves clutter (and a
// credential that would come back to life if the user id were ever reused).
func (u *UserAPI) Delete(IDs []string) (int64, error) {
	users := make([]userTY.User, 0, len(IDs))
	for _, id := range IDs {
		user, err := u.GetByID(id)
		if errors.Is(err, storageTY.ErrNoDocuments) {
			continue
		}
		if err != nil {
			return 0, err
		}
		users = append(users, user)
	}
	// Record the user id on dashboards they own before the account is gone.
	// A later account that reuses the username then does not inherit them.
	// If this fails the account is still there and can be deleted again.
	for _, user := range users {
		if err := u.syncDashboardUser(user.ID, user.Username, "", true); err != nil {
			return 0, err
		}
	}
	filters := []storageTY.Filter{{Key: types.KeyID, Operator: storageTY.OperatorIn, Value: IDs}}
	n, err := u.storage.Delete(types.EntityUser, filters)
	if err != nil {
		return n, err
	}
	if err := u.deleteServiceAccounts(IDs); err != nil {
		return n, err
	}
	pac := policyAPI.New(u.ctx, u.logger, u.storage)
	for _, id := range IDs {
		pac.NotifyUserDeleted(id)
	}
	return n, nil
}

func (u *UserAPI) deleteServiceAccounts(userIDs []string) error {
	sa := svcAccountAPI.New(u.ctx, u.logger, u.storage)
	result, err := sa.List([]storageTY.Filter{{Key: types.KeyUserID, Operator: storageTY.OperatorIn, Value: userIDs}},
		&storageTY.Pagination{Limit: -1})
	if err != nil {
		return err
	}
	accounts, ok := result.Data.(*[]svcAccountTY.ServiceAccount)
	if !ok || len(*accounts) == 0 {
		return nil
	}
	ids := make([]string, 0, len(*accounts))
	for _, account := range *accounts {
		ids = append(ids, account.ID)
	}
	_, err = sa.Delete(ids)
	return err
}

// Create creates a new user with plain password and optional policies.
func (u *UserAPI) Create(user *userTY.User, plainPassword string) error {
	if user.Username == "" {
		return fmt.Errorf("%w: username can not be empty", ErrInvalidUser)
	}
	if plainPassword == "" {
		return fmt.Errorf("%w: password can not be empty", ErrInvalidUser)
	}
	hashedPassword, err := hashed.GenerateHash(plainPassword)
	if err != nil {
		return err
	}
	user.Password = hashedPassword
	if len(user.Policies) == 0 {
		user.Policies = DefaultPolicies()
	}
	user.ID = ""
	return u.Save(user)
}

// SaveAdmin updates user including enabled flag and policies (admin path).
func (u *UserAPI) SaveAdmin(update *userTY.UserAdminUpdate) error {
	if update.ID == "" {
		return fmt.Errorf("%w: user id can not be empty", ErrInvalidUser)
	}
	user, err := u.GetByID(update.ID)
	if err != nil {
		return err
	}
	if update.Username != "" {
		user.Username = update.Username
	}
	if update.Email != "" {
		user.Email = update.Email
	}
	user.FullName = update.FullName
	if update.Enabled != nil {
		user.Enabled = *update.Enabled
	}
	if update.Policies != nil {
		user.Policies = update.Policies
	}
	if update.Labels != nil {
		user.Labels = update.Labels
	}
	if strings.TrimSpace(update.Password) != "" {
		hashedPassword, err := hashed.GenerateHash(update.Password)
		if err != nil {
			return err
		}
		user.Password = hashedPassword
	}
	return u.Save(&user)
}

// UpdateProfile updates the user profile
func (u *UserAPI) UpdateProfile(userData *userTY.UserProfileUpdate) error {
	if userData.ID == "" {
		return fmt.Errorf("%w: user id can not be empty", ErrInvalidUser)
	}
	user, err := u.GetByID(userData.ID)
	if err != nil {
		return err
	}

	if userData.CurrentPassword == "" || !hashed.IsValidPassword(user.Password, userData.CurrentPassword) {
		return fmt.Errorf("%w: invalid current password", ErrInvalidUser)
	}

	newPassword := strings.TrimSpace(userData.NewPassword)
	hashedPassword := user.Password

	if newPassword != "" {
		if newPassword != userData.ConfirmPassword {
			return fmt.Errorf("%w: new password and confirm password are not matching", ErrInvalidUser)
		}
		hashedNewPassword, err := hashed.GenerateHash(newPassword)
		if err != nil {
			return err
		}
		hashedPassword = hashedNewPassword
	}

	user.Password = hashedPassword

	if userData.Username != "" {
		user.Username = userData.Username
	}
	if userData.Email != "" {
		user.Email = userData.Email
	}

	user.FullName = userData.FullName
	user.Labels = userData.Labels
	// profile update does not change Enabled or Policies

	return u.Save(&user)
}

func (u *UserAPI) Import(data interface{}) error {
	input, ok := data.(userTY.User)
	if !ok {
		return fmt.Errorf("invalid type:%T", data)
	}
	if input.ID == "" {
		input.ID = utils.RandUUID()
	}
	if input.Policies == nil {
		input.Policies = []string{}
	}

	existing, lookupErr := u.GetByID(input.ID)
	if lookupErr != nil && !errors.Is(lookupErr, storageTY.ErrNoDocuments) {
		return lookupErr
	}
	if lookupErr == nil {
		oldName := strings.TrimSpace(existing.Username)
		newName := strings.TrimSpace(input.Username)
		if oldName != "" && newName != "" && oldName != newName {
			if err := u.syncDashboardUser(input.ID, oldName, newName, false); err != nil {
				return err
			}
		}
	}

	filters := []storageTY.Filter{
		{Key: types.KeyID, Value: input.ID},
	}
	if err := u.storage.Upsert(types.EntityUser, &input, filters); err != nil {
		return err
	}
	u.notifyCache(&input)
	return nil
}

func (u *UserAPI) GetEntityInterface() interface{} {
	return userTY.User{}
}

// syncDashboardUser rewrites dashboard ownership after a username change, or
// detaches a user who is about to be deleted (drop).
func (u *UserAPI) syncDashboardUser(userID, oldName, newName string, drop bool) error {
	dashboards := make([]dashboardTY.Config, 0)
	if _, err := u.storage.Find(types.EntityDashboard, &dashboards, nil, &storageTY.Pagination{Limit: -1}); err != nil {
		return err
	}
	for i := range dashboards {
		cfg := dashboards[i]
		var changed bool
		if drop {
			changed = dashboardTY.DropUser(&cfg, userID, oldName)
		} else {
			changed = dashboardTY.RenameUser(&cfg, userID, oldName, newName)
		}
		if !changed {
			continue
		}
		filters := []storageTY.Filter{{Key: types.KeyID, Value: cfg.ID}}
		if err := u.storage.Upsert(types.EntityDashboard, &cfg, filters); err != nil {
			return err
		}
	}
	return nil
}
