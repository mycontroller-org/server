package upgrade

import (
	"context"

	entitiesAPI "github.com/mycontroller-org/server/v2/pkg/api/entities"
	storageTY "github.com/mycontroller-org/server/v2/plugin/database/storage/types"
	"go.uber.org/zap"
)

type upgradeFunction = func(ctx context.Context, logger *zap.Logger, storage storageTY.Plugin, api *entitiesAPI.API) error

// map all the upgrade paths
// version should start with next release version and maintain sequence of "-1", "-2", to support multiple upgrades
// with this version format also it is possible to upgrade between development version and production version
var upgrades = map[string]upgradeFunction{
	"2.0.0-1": upgrade_2_0_0__1, // 2.0.0 upgrade #1
	"2.1.1-1": upgrade_2_1_1__1, // 2.1.1 upgrade #2
	"2.2.0-1": upgrade_2_2_0__1, // 2.2.0: RBAC policies + admin for existing users
	"2.2.0-2": upgrade_2_2_0__2, // 2.2.0: rename service_token entity to service_account
	"2.3.0-1": upgrade_2_3_0__1, // 2.3.0: user/service-account disabled → enabled
	"2.3.0-2": upgrade_2_3_0__2, // 2.3.0: assign an owner to dashboards saved before ownership
}
