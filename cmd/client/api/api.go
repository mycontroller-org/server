package api

const (
	API_LOGIN   = "/api/user/login"
	API_VERSION = "/api/version"
	API_STATUS  = "/api/status"

	API_GATEWAY_LIST    = "/api/gateway"
	API_GATEWAY_ENABLE  = "/api/gateway/enable"
	API_GATEWAY_DISABLE = "/api/gateway/disable"
	API_GATEWAY_RELOAD  = "/api/gateway/reload"
	API_GATEWAY_DELETE  = "/api/gateway"

	API_NODE_LIST   = "/api/node"
	API_NODE_DELETE = "/api/node"

	API_ACTION         = "/api/action"
	API_ACTION_NODE    = "/api/action/node"
	API_ACTION_GATEWAY = "/api/action/gateway"

	API_FIELD_LIST   = "/api/field"
	API_FIELD_DELETE = "/api/field"

	API_SOURCE_LIST   = "/api/source"
	API_SOURCE_DELETE = "/api/source"

	API_FIRMWARE_LIST   = "/api/firmware"
	API_FIRMWARE_DELETE = "/api/firmware"
	API_FIRMWARE_UPLOAD = "/api/firmware/upload"

	API_DATA_REPOSITORY_LIST   = "/api/datarepository"
	API_DATA_REPOSITORY_DELETE = "/api/datarepository"

	API_VIRTUAL_DEVICE_LIST    = "/api/virtualdevice"
	API_VIRTUAL_DEVICE_ENABLE  = "/api/virtualdevice/enable"
	API_VIRTUAL_DEVICE_DISABLE = "/api/virtualdevice/disable"
	API_VIRTUAL_DEVICE_DELETE  = "/api/virtualdevice"

	API_VIRTUAL_ASSISTANT_LIST    = "/api/virtualassistant"
	API_VIRTUAL_ASSISTANT_ENABLE  = "/api/virtualassistant/enable"
	API_VIRTUAL_ASSISTANT_DISABLE = "/api/virtualassistant/disable"
	API_VIRTUAL_ASSISTANT_RELOAD  = "/api/virtualassistant/reload"
	API_VIRTUAL_ASSISTANT_DELETE  = "/api/virtualassistant"

	API_TASK_LIST    = "/api/task"
	API_TASK_ENABLE  = "/api/task/enable"
	API_TASK_DISABLE = "/api/task/disable"
	API_TASK_DELETE  = "/api/task"

	API_SCHEDULE_LIST    = "/api/schedule"
	API_SCHEDULE_ENABLE  = "/api/schedule/enable"
	API_SCHEDULE_DISABLE = "/api/schedule/disable"
	API_SCHEDULE_DELETE  = "/api/schedule"

	API_HANDLER_LIST    = "/api/handler"
	API_HANDLER_ENABLE  = "/api/handler/enable"
	API_HANDLER_DISABLE = "/api/handler/disable"
	API_HANDLER_DELETE  = "/api/handler"

	API_FORWARD_PAYLOAD_LIST   = "/api/forwardpayload"
	API_FORWARD_PAYLOAD_DELETE = "/api/forwardpayload"

	API_BACKUP_LIST   = "/api/backup"
	API_BACKUP_DELETE = "/api/backup"

	API_SETTINGS        = "/api/settings"
	API_SETTINGS_SYSTEM = "/api/settings/system"

	API_USER_LIST    = "/api/user"
	API_USER_DELETE  = "/api/user"
	API_USER_PROFILE = "/api/user/profile"

	API_POLICY_LIST   = "/api/policy"
	API_POLICY_DELETE = "/api/policy"

	API_SERVICE_ACCOUNT_LIST       = "/api/serviceaccount"
	API_SERVICE_ACCOUNT_CREATE     = "/api/serviceaccount/create"
	API_SERVICE_ACCOUNT_UPDATE     = "/api/serviceaccount/update"
	API_SERVICE_ACCOUNT_REGENERATE = "/api/serviceaccount/regenerate"
	API_SERVICE_ACCOUNT_DELETE     = "/api/serviceaccount"
)
