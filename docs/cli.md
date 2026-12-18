# MyController CLI (`myc`)

This document describes the **MyController command-line client**: how to build it, configure aliases, list and change resources, and apply gateways, nodes, sources, and fields from YAML or JSON files.

---

## 1. Overview

`myc` talks to a running MyController **server** over its HTTP API. It does not start the server.

| Command | Purpose |
| --- | --- |
| `alias` | Add, list, or remove named server connections |
| `server` | Show server information for an alias |
| `get` | List resources |
| `add` | Add a user or service account (`create` is an alias) |
| `update` | Update a user or service account |
| `apply` | Add, merge, or delete resources from a YAML or JSON file |
| `upload` | Upload a firmware binary to an existing firmware resource |
| `set` | Update a stored property, or set a live field value |
| `delete` | Delete resources by id |
| `enable` / `disable` | Enable or disable resources |
| `regenerate` | Replace a service account token. The previous token stops working |
| `reload` | Reload a gateway or virtual assistant |
| `reboot` | Reboot a node |
| `action` | Send a node or gateway action (reboot, reset, discover-nodes, …) |

### Build

```bash
make client
# binary: builds/myc
```

Or:

```bash
go build -trimpath -o builds/myc ./cmd/client
```

---

## 2. Configuration and aliases

`myc` stores named connections (aliases) in a YAML config file. Each alias is a server URL plus a logged-in user session. Use this to talk to more than one server, or as more than one user.

Config file location, in order: `--config`, then `$MYC_CONFIG`, then `$HOME/.mycontroller.yaml`.

There is **no default alias**. Every server command takes the alias as its first argument.

```yaml
aliases:
  <alias>:
    url: http://localhost:8080
    username: admin
    password: BASE64/...
    insecure: false
    expiresIn: 720h
```

The stored password field is the session token, encoded as `BASE64/...`.

### Global flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config` | `$MYC_CONFIG` or `$HOME/.mycontroller.yaml` | Client config file |
| `--version` | | Print full client version details (no alias required) |
| `-o`, `--output` | `console` | Output format: `console`, `wide`, `yaml`, `json` |
| `--hide-header` | `false` | Hide table headers on console output |
| `--pretty` | `false` | Pretty-print JSON |

---

## 3. Alias

```bash
# add an alias and log in (prompts for username and password)
myc alias set <alias> http://localhost:8080

# with credentials on the command line
myc alias set <alias> http://localhost:8080 -u admin -p password

# token
myc alias set <alias> http://localhost:8080 --token <token>

# TLS without certificate verification
myc alias set <alias> https://mc.example.com -u admin --insecure

myc alias list
myc alias remove <alias>
```

| Flag (`alias set`) | Default | Description |
| --- | --- | --- |
| `-u`, `--username` | | Login username |
| `-p`, `--password` | | Login password |
| `-t`, `--token` | | Service account token (skips username/password) |
| `--expires-in` | `720h` | Session lifetime |
| `--insecure` | `false` | Skip TLS certificate verification |

Every server command names the alias:

```bash
myc get node <alias>
myc apply <alias> -f resources.yaml
myc server info <alias>
```

Client version (no alias):

```bash
myc --version
```

Prints version, build date, git commit, Go version, platform, and arch.

Alias names start with a letter and may contain letters, numbers, `-`, and `_`. Command names such as `get` and `apply` are reserved.

---

## 4. Get

List resources from the server.

```bash
myc get gateway <alias>
myc get node <alias>
myc get source <alias> --limit 50 --sort-by name --sort-order desc
myc get field <alias> --filter "gateway id=mysensor" --filter "node id==1"
myc get gateway <alias> -o yaml
myc get node <alias> -o json --pretty
myc get field <alias> -o wide
myc get settings <alias>
myc get settings <alias> geoLocation
myc get settings <alias> geoLocation.latitude
myc get settings <alias> -o yaml
```

With no key path, `get settings` lists all keys and values. A map key lists all nested keys and values under it. A leaf key prints only that key and value.

### Persistent flags

| Flag | Default | Description |
| --- | --- | --- |
| `--limit` | `10` | Maximum rows |
| `--sort-by` | `id` | Sort key (header title or value path) |
| `--sort-order` | `asc` | `asc` or `desc` |
| `--filter` | | Repeatable `key=value` filter |

### Filter operators

The first matching operator in the filter string is used:

| Syntax | Operator |
| --- | --- |
| `==` | equal |
| `!=` | not equal |
| `>=` | greater than or equal |
| `<=` | less than or equal |
| `>` | greater than |
| `<` | less than |
| `=` | regex (case insensitive) |

The key is matched against the table header title (spaces ignored, case insensitive). If the header has a value path, that path is used (for example `gateway id` → `gatewayId`).

### Resources

| Command | Aliases |
| --- | --- |
| `get gateway` | `gw`, `gateways` |
| `get node` | `nodes` |
| `get source` | `sources` |
| `get field` | `fields` |
| `get firmware` | `firmwares`, `fw` |
| `get data-repository` | `data-repositories`, `data-repo` |
| `get virtual-device` | `virtual-devices`, `vd` |
| `get virtual-assistant` | `virtual-assistants`, `va` |
| `get task` | `tasks` |
| `get schedule` | `schedules` |
| `get handler` | `handlers` |
| `get user` | `users` |
| `get policy` | `policies` |
| `get service-account` | `service-accounts`, `sa` |
| `get forward-payload` | `forward-payloads` |
| `get backup` | `backups` |

```bash
myc get user <alias>
myc get user <alias> alice
myc get user <alias> alice policies
myc get policy <alias>
myc get policy <alias> admin
myc get service-account <alias>
myc get service-account <alias> ci-bot
myc get sa <alias> ci-bot --user alice
```

`get user <alias> <username-or-id> policies` lists the policies attached to that user.

`get service-account` lists accounts the caller can see. The secret token is never stored. It is shown when the account is created and when you regenerate it. If the same name exists for more than one user, pass `--user`.

### Add a user

```bash
myc add user <alias> alice --password secret
myc add user <alias> alice --email alice@example.com --full-name Alice --policy readonly
myc add user <alias> alice
```

If `--password` is omitted, myc prompts. Repeat `--policy` to attach policies. `--enabled` defaults to true; pass `--enabled=false` to create a disabled user. Add fails if the username already exists.

### Add a service account

```bash
myc add service-account <alias> ci-bot
myc add sa <alias> mobile --user alice --description "phone login"
myc add sa <alias> ci-bot --action get --action list --resource "node:*" --resource "field:*"
myc add sa <alias> limited --effect Deny --action "*" --resource settings
myc add sa <alias> temp --expires-on 2027-12-31
```

`create` is an alias of `add`. Omit `--user` to create the account for the logged-in user. `--enabled` and `--never-expire` default to true; pass `--enabled=false` to create a disabled account. `--expires-on` (YYYY-MM-DD) turns never-expire off. `--action` and `--resource` must be used together (repeatable) and form one statement; `--effect` is Allow or Deny (default Allow). Omit both for the same access as the owning user.

The token is printed once. Save it; it cannot be retrieved later. If the name already exists for that user, add fails. Use `myc apply` to merge or replace. Add exits `1` on error.

### Update a user

```bash
myc update user <alias> alice --email alice@example.com --full-name Alice
myc update user <alias> alice --policy readonly --policy admin
myc update user <alias> alice --password newsecret
myc update user <alias> alice --username alice2
myc update user <alias> alice --clear-policies
```

Only flags you pass are changed. `--policy` replaces the attached list. `--clear-policies` removes all policies. Password is not prompted; pass `--password` to change it.

### Update a service account

```bash
myc update sa <alias> ci-bot --description "CI"
myc update sa <alias> ci-bot --user alice --name ci-bot-2
myc update sa <alias> ci-bot --never-expire
myc update sa <alias> ci-bot --expires-on 2027-12-31
myc update sa <alias> ci-bot --action get --resource "node:*"
myc update sa <alias> ci-bot --clear-statements
```

The owner and token are not changed. If the name is used by more than one user, pass `--user`. `--action`/`--resource` replace statements; `--clear-statements` removes them. Update exits `1` on error. To destroy the token and print a new one, use `myc regenerate`.

### Regenerate a service account token

```bash
myc regenerate service-account <alias> ci-bot
myc regenerate sa <alias> ci-bot --user alice
```

This replaces the token. The previous secret stops working, including sessions already opened with it. The new token is printed once. Save it; it cannot be retrieved later. If the name is used by more than one user, pass `--user`.

---

## 5. Apply

`myc apply` creates, merges, or deletes **gateways**, **nodes**, **sources**, **fields**, **firmware**, **data repositories**, **users**, **policies**, and **service accounts** from a YAML or JSON file.

Firmware **binaries** are not part of apply. Create the firmware resource with apply, then upload the file with `myc upload firmware`.

```bash
myc apply <alias> -f resources.yaml
myc apply <alias> -f resources.yaml --dry-run
myc apply <alias> -f resources.yaml --replace
myc apply <alias> -f nodes.yaml -f sources.yaml
myc apply <alias> -f - --dry-run < resources.json
```

| Flag | Description |
| --- | --- |
| `-f`, `--filename` | YAML or JSON file. Repeat for multiple files. `-` reads stdin. Required. |
| `--dry-run` | Check the server and print the table without writing changes |
| `--replace` | If an `add` target already exists, delete it and recreate it with the **same id** |

The command prints one table and exits `1` if any row failed. There is no extra summary line after the table.

```text
RESOURCE                           ACTION  STATUS
gateway: mysensor                  add     ok
node: mysensor.1                   add     ok
source: mysensor.1.dht             add     replaced
field: mysensor.1.dht.temperature  add     failed: already exists
```

### 5.1 Action and status

**ACTION** is the operation from the file (`add`, `merge`, `delete`), not the internal recreate step.

| STATUS | Meaning |
| --- | --- |
| `ok` | add, merge, or delete succeeded |
| `replaced` | the resource already existed and was deleted then recreated with the same id |
| `failed: …` | the operation did not run, with a short reason |
| `not available` | delete target was not found; remaining resources still run |
| `dry-run` | `--dry-run` and the operation would have succeeded |

`--replace` or `replace: true` in the file only affects **add**. It does not change ACTION to `replace`.

### 5.2 File shapes

The file may be:

- a single object
- a YAML stream of documents separated by `---`
- a YAML or JSON array of objects
- an object with a shared header and an `items` list

JSON is detected when the file starts with `{` or `[`.

### 5.3 Single resource

```yaml
kind: gateway
operation: add
id: mysensor
description: MySensors USB gateway
enabled: true
```

```yaml
kind: node
operation: add
gatewayId: mysensor
nodeId: "1"
name: Living Room
labels:
  location: living-room
```

```yaml
kind: source
operation: merge
gatewayId: mysensor
nodeId: "1"
sourceId: dht
name: DHT Sensor
```

```yaml
kind: field
operation: delete
gatewayId: mysensor
nodeId: "1"
sourceId: dht
fieldId: temperature
```

`kind` aliases: `gateway` / `gw` / `gateways`, `node` / `nodes`, `source` / `sources`, `field` / `fields`, `user` / `users`, `policy` / `policies`, `service-account` / `service-accounts` / `sa`.

`operation` aliases: `add` / `create`, `update`, `delete` / `remove`.

### 5.4 Items list

`kind`, `operation`, and `replace` on the document apply to every item. Other keys on the document are defaults merged into each item (item keys win).

```yaml
kind: field
operation: add
replace: true
gatewayId: mysensor
nodeId: "1"
sourceId: dht
items:
  - fieldId: temperature
    name: Temperature
    metricType: gauge
    unit: °C
  - fieldId: humidity
    name: Humidity
    metricType: gauge
    unit: "%"
```

If an item includes `fieldId`, it is applied as a **field** even when the document `kind` is `source` or `node`.

```yaml
kind: source
operation: add
replace: true
items:
  - gatewayId: mysensor
    nodeId: "1"
    sourceId: dht
    fieldId: temperature
    name: Temperature
    metricType: gauge
    unit: °C
```

That item is a field, not a source.

### 5.5 Identity and required fields

| Kind | Identity | Required for add/update | Required for delete |
| --- | --- | --- | --- |
| gateway | `id` | `id` | `id` |
| firmware | `id` | `id` | `id` |
| data-repository | `id` | `id` | `id` |
| user | `username` or `id` | `username` and `password` on add | `id` or `username` |
| policy | `id` | `id` (generated on add if omitted) | `id` |
| service-account | `name` or `id` | `name`; optional `username` or `userId` (defaults to the logged-in user) | `id` or `name` |
| node | `gatewayId` + `nodeId` | `gatewayId`, `nodeId` | `id` or `gatewayId`+`nodeId` |
| source | `gatewayId` + `nodeId` + `sourceId` | those three | `id` or those three |
| field | `gatewayId` + `nodeId` + `sourceId` + `fieldId` | those four | `id` or those four |

Lookup uses `id` when it is set, otherwise the natural keys.

Gateway, firmware, and data-repository HTTP APIs require an `id` on save; supply it in the file. For a new node or source without `id`, the client generates a UUID. A new field, user, or service account may omit `id`; the server assigns one.

Apply of firmware writes **metadata only** (`id`, `description`, `labels`). The binary stays empty until `myc upload firmware`. Updating firmware metadata keeps the existing file. Replacing a firmware deletes the old file; upload again after replace.

Adding or replacing a service account prints the secret token after the table. Save it immediately; it cannot be retrieved later. Replace issues a **new** token and keeps the same storage id. Merge updates name, description, expiry, and limits without rotating the token. `myc regenerate service-account` rotates the token without replacing the account.

Omit `username` / `userId` to create the account for the logged-in user. Set `username` or `userId` to create it for another user (requires user-admin rights).

### 5.6 Operations

**add**

- Resource missing: create it. Status `ok`.
- Resource present: fail with `failed: already exists`, unless `--replace` or `replace: true`.
- With replace: delete the existing resource and create the new one using the **deleted resource’s id**, so references keep working. Status `replaced`.

**merge** (`update` is accepted as an alias)

- Resource present: deep-merge the file onto the live resource and save. The existing storage id is always kept. Status `ok`.
- Resource missing: `failed: not found`.

Merge rules:

- Keys not in the file stay as they are.
- Nested maps (`labels`, `others`, `provider`, `data`, and any other object) are merged key by key.
- Arrays of objects are merged by a key on each item, tried in this order: `id`, `key`, `fieldId`, `field`, `name`, `type`, `sourceId`. Matching items are deep-merged; new items are appended; items only on the server stay.
- Arrays of scalars (strings, numbers) are replaced by the file value.

**delete**

- Resource present: delete it. Status `ok`.
- Resource missing: `not available`. This is not a failure; later resources still run.

### 5.7 Parent checks

Add, merge, and replace require the parent to exist:

| Resource | Parent |
| --- | --- |
| gateway | none |
| firmware | none |
| data-repository | none |
| node | gateway (`gatewayId`) |
| source | node (`gatewayId` + `nodeId`) |
| field | source (`gatewayId` + `nodeId` + `sourceId`) |

A parent added (or replaced/merged) **earlier in the same apply** counts as present. A parent deleted earlier in the same apply counts as missing. If a parent write fails during apply, later children in the same file are not saved.

```yaml
kind: gateway
operation: add
id: mysensor
enabled: true
---
kind: node
operation: add
gatewayId: mysensor
nodeId: "1"
name: Living Room
```

If the gateway is missing and is not added earlier in the file:

```text
RESOURCE          ACTION  STATUS
node: mysensor.1  add     failed: parent gateway mysensor is not present
```

Delete does not require a parent.

### 5.8 Resource fields

Any field on the server type can be set in the file. Common ones:

**Gateway** (`kind: gateway`)

| Field | Description |
| --- | --- |
| `id` | Gateway id (required) |
| `description` | Text |
| `enabled` | `true` / `false` |
| `reconnectDelay` | Duration string, for example `15s` |
| `queueFailedMessage` | `true` / `false` |
| `provider` | Provider map (`type`, `protocol`, …). An MQTT protocol accepts `keepAlive`, `pingTimeout`, `writeTimeout`, and `connectTimeout` (duration strings). Blank values use `60s`, `20s`, `10s`, and `30s`. `keepAlive` is capped at `65535s`. |
| `messageLogger` | Logger map |
| `labels` | String map |
| `others` | Free-form map |

**Node**

| Field | Description |
| --- | --- |
| `id` | Storage id (optional on add) |
| `gatewayId`, `nodeId` | Natural keys |
| `name` | Display name |
| `labels`, `others` | Maps |
| `state` | Status object |

**Source**

| Field | Description |
| --- | --- |
| `id` | Storage id (optional on add) |
| `gatewayId`, `nodeId`, `sourceId` | Natural keys |
| `name` | Display name |
| `labels`, `others` | Maps |

**Firmware** (`kind: firmware`)

| Field | Description |
| --- | --- |
| `id` | Firmware id (required) |
| `description` | Text |
| `labels` | String map (for example `platform`, `ms_flash_slot`) |

Do not put a binary path in apply. Use `myc upload firmware`.

**Data repository** (`kind: data-repository`)

Aliases: `datarepository`, `data-repo`, `data-repositories`.

| Field | Description |
| --- | --- |
| `id` | Repository id (required) |
| `description` | Text |
| `readOnly` | `true` / `false` |
| `labels` | String map |
| `data` | Free-form map (scripts and policy values) |

**Field**

| Field | Description |
| --- | --- |
| `id` | Storage id (optional on add) |
| `gatewayId`, `nodeId`, `sourceId`, `fieldId` | Natural keys |
| `name` | Display name |
| `metricType` | For example `gauge` |
| `unit` | For example `°C` |
| `formatter` | Payload formatter (`onReceive`) |
| `labels`, `others` | Maps |

Numeric ids in YAML (for example `nodeId: 1`) are accepted and stored as strings.

### 5.9 Full example

```yaml
kind: gateway
operation: add
id: mysensor
description: MySensors USB gateway
enabled: true
---
kind: node
operation: add
gatewayId: mysensor
nodeId: "1"
name: Living Room
labels:
  location: living-room
---
kind: source
operation: add
gatewayId: mysensor
nodeId: "1"
sourceId: dht
name: DHT Sensor
---
kind: field
operation: add
gatewayId: mysensor
nodeId: "1"
sourceId: dht
fieldId: temperature
name: Temperature
metricType: gauge
unit: °C
---
kind: field
operation: add
replace: true
gatewayId: mysensor
nodeId: "1"
sourceId: dht
items:
  - fieldId: humidity
    name: Humidity
    metricType: gauge
    unit: "%"
```

```yaml
kind: user
operation: add
username: alice
password: secret
email: alice@example.com
fullName: Alice
enabled: true
policies:
  - readonly
---
kind: policy
operation: add
id: sensors-read
description: read sensors
statements:
  - effect: Allow
    actions: ["get", "list"]
    resources: ["node:*", "source:*", "field:*"]
---
kind: service-account
operation: add
name: ci-bot
username: alice
description: CI automation
enabled: true
neverExpire: true
statements:
  - effect: Allow
    actions: ["get", "list"]
    resources: ["node:*", "source:*", "field:*"]
---
kind: firmware
operation: add
id: stm32-app-slot-a
description: STM32 slot A image
labels:
  ms_flash_slot: A
---
kind: data-repository
operation: add
id: ota_stm32_ab
description: STM32 A/B OTA policy
data:
  disabled: false
```

Verify first:

```bash
myc apply <alias> -f resources.yaml --dry-run
```

Then apply. Use `--replace` when you want existing `add` targets recreated instead of failing.

---

## 6. Upload firmware

Upload a binary to an **existing** firmware resource. Apply the firmware metadata first.

```bash
myc apply <alias> -f firmware.yaml
myc upload firmware <alias> stm32-app-slot-a ./app-slot-a.signed.bin
myc upload fw <alias> stm32-app-slot-a ./app-slot-a.signed.bin
```

| Argument | Description |
| --- | --- |
| `<id>` | Firmware resource id |
| `<file>` | Path to the binary on disk |

On success the client prints the stored file details:

```text
uploaded
  firmware        stm32-app-slot-a
  name            firmware.signed.bin
  internal name   stm32-app-slot-a.bin
  size            67.83 KiB
  checksum        sha256:b1f3c09e4acbbf8ca40e6197bad871757c950cac4329b63aff8b171fdbdb3fe6
  modified        a minute ago
```

The server updates `file.name`, `file.size`, `file.checksum` (sha256), and `file.modifiedOn`.

If the firmware id is not present:

```text
firmware stm32-app-slot-a is not present
```

---

## 7. Set

`set <kind>` updates a **stored property** on a resource (scripts, description, labels, and other fields). Live sensor/actuator values use a separate command: `set value field`.

### Nested property (scripts and other text)

```bash
myc set <kind> <alias> <id> <key-path> <value>
myc set <kind> <alias> <id> <key-path> --file script.js
myc set <kind> <alias> <id> --path <key-path> --file script.js
```

| Kind | Aliases | Id |
| --- | --- | --- |
| `gateway` | `gw`, `gateways` | gateway id |
| `node` | `nodes` | storage id or `gatewayId.nodeId` |
| `source` | `sources` | storage id or `gatewayId.nodeId.sourceId` |
| `field` | `fields` | storage id or `gatewayId.nodeId.sourceId.fieldId` |
| `firmware` | `firmwares`, `fw` | firmware id |
| `data-repository` | `data-repo`, `data-repositories` | repository id |

The key path uses dots and matches JSON field names:

| Example | What it updates |
| --- | --- |
| `formatter.onReceive` | Field receive script |
| `data.onConfig` | Data-repository script |
| `data.onBlock` | Data-repository script |
| `description` | Description text |
| `labels.ms_flash_slot` | A single label |

`--file` always stores the file contents as raw text (useful for JavaScript). Without `--file`, the last argument is the value. Inline values that are valid JSON (`true`, `false`, numbers, objects, arrays) are stored as that type; other inline text is stored as a string.

```bash
myc set field <alias> mysensor.1.dht.temperature formatter.onReceive --file on_receive.js
myc set field <alias> mysensor.1.dht.temperature formatter.onReceive "return value;"
myc set data-repository <alias> ota_stm32_ab data.onConfig --file onConfig.js
myc set data-repo <alias> --path data.onBlock --file onBlock.js
myc set gateway <alias> mysensor description "USB gateway"
myc set node <alias> mysensor.1 others.note --file note.txt
myc set firmware <alias> stm32-app-slot-a labels.ms_flash_slot A
```

Several ids can be given; they all receive the same path and value:

```bash
myc set field <alias> id-1 id-2 formatter.onReceive --file on_receive.js
```

### System settings

Paths are relative to the settings spec. Nested maps are merged; keys not in the update stay as they are.

```bash
myc get settings <alias>
myc set settings <alias> language en
myc set settings <alias> geoLocation.autoUpdate true
myc set settings <alias> geoLocation.latitude 12.97
myc set settings <alias> login.message --file message.txt
myc set settings <alias> --file settings.yaml
```

`--file` without a key path merges a YAML/JSON object into the spec:

```yaml
language: en
geoLocation:
  autoUpdate: true
  locationName: Berlin
```

### Live field value

Use `set value field`. This sends an action; it does not change stored metadata.

```bash
myc set value field <alias> gw1.1.1.V_CUSTOM 23.5
myc set value field <alias> mysensor.1.dht.temperature 21.0
```

Do not use `myc set field` for this. `set field` always updates a stored key path (`formatter.onReceive`, `name`, `unit`, …).

---

## 8. Delete, enable, disable, reload, reboot, action

`delete`, `enable`, `disable`, and `reload` take the **alias** first, then **storage ids** (the `id` column from `get`). User and service-account delete also accept name. You cannot disable or delete the user you are logged in as. Node `reboot` and `action node` take the alias, then **quick ids** (`gatewayId.nodeId`).

### Delete

```bash
myc delete gateway <alias> <id> [<id>...]
myc delete node <alias> <id>
myc delete source <alias> <id>
myc delete field <alias> <id>
myc delete user <alias> alice
myc delete service-account <alias> ci-bot
myc delete sa <alias> ci-bot --user alice
```

| Resource | Aliases |
| --- | --- |
| `gateway` | `gw`, `gateways` |
| `node` | `nodes` |
| `source` | `sources` |
| `field` | `fields` |
| `firmware` | `firmwares`, `fw` |
| `data-repository` | `data-repositories`, `data-repo` |
| `virtual-device` | `virtual-devices`, `vd` |
| `virtual-assistant` | `virtual-assistants`, `va` |
| `task` | `tasks` |
| `schedule` | `schedules` |
| `handler` | `handlers` |
| `forward-payload` | `forward-payloads` |
| `backup` | `backups` |
| `user` | `users` |
| `policy` | `policies` |
| `service-account` | `service-accounts`, `sa` |

### Enable / disable

```bash
myc enable gateway <alias> <id>
myc disable task <alias> <id>
myc enable user <alias> alice
myc disable user <alias> alice bob
myc disable service-account <alias> ci-bot
myc enable sa <alias> ci-bot --user alice
```

Supported: `gateway`, `virtual-device`, `virtual-assistant`, `task`, `schedule`, `handler`, `user`, `service-account`. User enable/disable accept username or id. A disabled user cannot log in. You cannot disable the user you are logged in as. A disabled service account cannot authenticate.

### Reload

```bash
myc reload gateway <alias> mysensor gw2
myc reload virtual-assistant <alias> <id> [<id>...]
```

Supported: `gateway`, `virtual-assistant`.

### Reboot

```bash
myc reboot node <alias> mysensor.1 mysensor.2
```

Sends a reboot action to each node. Same as `myc action node <alias> reboot …`.

### Action

Node ids are quick ids: `gatewayId.nodeId`. Gateway ids are the gateway id. Separate multiple ids with spaces.

```bash
myc action node <alias> <action> <gateway.node> [<gateway.node>...]
myc action gateway <alias> discover-nodes <id> [<id>...]
```

| Target | Actions |
| --- | --- |
| `node` | `reboot`, `reset`, `firmware-update`, `heartbeat`, `refresh-node-info` |
| `gateway` | `discover-nodes` |

```bash
myc action node <alias> reboot mysensor.1 mysensor.2
myc action node <alias> reset mysensor.1
myc action node <alias> firmware-update mysensor.1
myc action node <alias> heartbeat mysensor.1
myc action node <alias> refresh-node-info mysensor.1
myc action gateway <alias> discover-nodes mysensor gw2
```

To reload gateways, use `myc reload gateway <alias> <id> [<id>...]`. There is no gateway restart or reboot action.

---

## 9. Quick ids

Several commands and the UI refer to resources by **quick id**:

| Kind | Format | Example |
| --- | --- | --- |
| gateway | `{gatewayId}` | `mysensor` |
| node | `{gatewayId}.{nodeId}` | `mysensor.1` |
| source | `{gatewayId}.{nodeId}.{sourceId}` | `mysensor.1.dht` |
| field | `{gatewayId}.{nodeId}.{sourceId}.{fieldId}` | `mysensor.1.dht.temperature` |

`get` shows a `quick id` column in `-o wide`. `apply` prints the same shape after the kind in the RESOURCE column (`node: mysensor.1`).

`delete`, `enable`, `disable`, and `reload` use the storage **id** (UUID or configured gateway id). `reboot node` and `action node` use the node quick id (`gatewayId.nodeId`).

---

## 10. Exit status

| Situation | Exit code |
| --- | --- |
| All apply rows succeeded, or delete-not-available only | `0` |
| Any apply row `failed` | `1` |
| Missing file, parse error, or other command error | `1` |
