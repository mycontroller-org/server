# Access control

MyController decides every API call from three records: the **user**, the **policies** attached to that user, and, when the call uses a token, the **service account**.

A policy is a list of **statements**. Each statement says **Allow** or **Deny**, names one or more **actions** (`get`, `list`, `update`, …), and names one or more **resources** (`node:plant-room.1`, `dashboard`, `*`).

This document has two parts.

- [Part 1](#part-1-guide) is the everyday guide.
- [Part 2](#part-2-reference) is the full rule set: evaluation, every action, every resource, device paths, metrics, users, policies, and service accounts.

---

# Part 1: Guide

## The three records

```mermaid
flowchart LR
  req[Request] --> usr[User policies]
  req --> sa[Service account]
  usr --> out[Allow or deny]
  sa --> out
```

| Record | What it holds | What it decides |
| --- | --- | --- |
| User | Username, enabled flag, and a list of policy ids | The ceiling. Nothing can do more than this user. |
| Policy | Statements | What that user may do. Several policies are added together. |
| Service account | A token owned by one user, plus optional statements | A narrower door for scripts. It cannot rise above the user. |

A person signs in with a username and password. A script signs in with a service-account token. The script still acts as the owning user, then the account's own statements can cut that access down.

## How a call is decided

```mermaid
flowchart LR
  a{User enabled with a policy?} -->|no| deny[Deny]
  a -->|yes| b{A policy allows it?}
  b -->|no| deny
  b -->|yes| c{A policy denies it?}
  c -->|yes| deny
  c -->|no| d{Token present?}
  d -->|no| ok[Allow]
  d -->|yes| e{Token allows it?}
  e -->|no| deny
  e -->|yes| ok
```

Rules that matter every day:

- No policy on the user means no access.
- A disabled user cannot sign in, and existing sessions stop.
- **Deny wins** over Allow, in every attached policy, no matter the order.
- Several policies are combined. Access is the sum of their statements, then any Deny removes what it names.
- A service account with **no statements** can do everything its user can do.
- A service account **with statements** must allow the call itself. Those statements do not add rights the user lacks.

## Built-in policies

Three policies exist on every server. They are rewritten from code at startup. You cannot edit or delete them.

| Policy id | Use it for |
| --- | --- |
| `admin` | Full access. Users, policies, settings, backups, and everything else. |
| `readwrite` | Day-to-day work: devices, tasks, dashboards, metrics, service accounts. No user, policy, settings, or backup administration. Can read the console settings page. |
| `readonly` | The same areas as `readwrite`, but only `get` and `list`. |

A new user created without a policy list receives `readonly`.

## Attaching policies

The user stores **policy ids**, not the statements themselves.

One policy:

```yaml
username: ada
enabled: true
policies:
  - readonly
```

Several policies. Ada can read everything `readonly` allows, and she can also work on one gateway because `plant-room` allows it. A Deny in either policy still blocks that target.

```yaml
username: ada
enabled: true
policies:
  - readonly
  - plant-room
```

`plant-room` is a policy you create:

```yaml
id: plant-room
description: Operate one gateway
statements:
  - effect: Allow
    actions:
      - get
      - list
      - update
      - action
    resources:
      - gateway:plant-room
```

`gateway:plant-room` is one gateway id. That Allow also covers the nodes, sources, fields, and metrics under that gateway, for the actions listed (`get`, `list`, `update`, `action`). It does not cover a different gateway.

## Names you will write

A resource is `kind` or `kind:name`.

| You want | Write |
| --- | --- |
| Every gateway | `gateway` or `gateway:*` |
| One gateway | `gateway:plant-room` |
| One node | `node:plant-room.sensor-01` |
| Every node under a gateway | `node:plant-room.*` |
| One field | `field:plant-room.sensor-01.climate.temperature` |
| Everything | `*` |

Dots separate the device path: `gatewayId.nodeId.sourceId.fieldId`.

`gateway:plant-room.1` is a gateway whose id is the text `plant-room.1`. It is not node `1` of gateway `plant-room`. The node is `node:plant-room.1`.

## A small operator policy

This user may read and operate two nodes, and open dashboards. Metrics under those nodes are included because `get` is allowed. Sources and fields under those nodes are included too.

```yaml
id: two-nodes
statements:
  - effect: Allow
    actions:
      - get
      - list
    resources:
      - node:plant-room.sensor-01
      - node:plant-room.sensor-02
      - dashboard
      - quickid
      - status
  - effect: Allow
    actions:
      - action
    resources:
      - node:plant-room.sensor-01
      - node:plant-room.sensor-02
```

To keep the device reads and hide charts, add a block:

```yaml
  - effect: Deny
    actions:
      - get
      - list
    resources:
      - metric
```

`metric` blocks every series. `metric:plant-room.sensor-01.*` blocks one node. Device `get` stays allowed.

## Dashboards are two checks

The policy must allow `dashboard`. The dashboard must also belong to the user, or be shared with them.

- The owner can view, edit, and delete.
- A share with write can view and edit, not delete, and cannot change the owner or the share list.
- A share without write can view.
- An administrator does not see another person's dashboard unless it is shared.

Widgets still need `get` on the fields they draw. Sharing a dashboard does not share the devices.

## Service accounts

Create an account for the user who should own the script. The raw token is returned once, on create and on regenerate.

Leave `statements` empty when the script should do whatever that user can do.

To give a script less, put statements on the account. This account can read one node and nothing else, even if the user is an administrator. The user ceiling is applied first, so a token cannot grant a device the user cannot already touch.

```yaml
userId: ada-id
name: chart-bot
enabled: true
neverExpire: true
statements:
  - effect: Allow
    actions:
      - get
    resources:
      - node:plant-room.1
```

To keep the user's full access and only block metrics, the account must still **allow** the rest. A document that contains only a Deny allows nothing.

```yaml
statements:
  - effect: Allow
    actions:
      - "*"
    resources:
      - "*"
  - effect: Deny
    actions:
      - get
      - list
    resources:
      - metric
```

The `Allow *` does not make the script an administrator. The user's policies are checked first and cut it back.

One user can own many accounts. Each account has its own token and its own statements. The user's policies are the shared ceiling. Turning the user off stops every account.

You see your own service accounts. Seeing or creating accounts for someone else requires permission to administer users, and you must already hold everything that person holds. That stops a user manager from minting a token for an administrator and taking over the server.

## What people usually mix up

| Easy to assume | What actually happens |
| --- | --- |
| `gateway:plant-room.1` is node 1 | It is a gateway id. The node is `node:plant-room.1`. |
| Allowing a node does not include its sensors | `get` on the node includes its sources, fields, and metrics. |
| `get` never includes charts | `get` on the device includes its metrics. `Deny` on `metric` hides them. |
| The first matching policy wins | All attached policies are combined. Any Deny wins. |
| A token with only a Deny keeps the rest | A token with statements must also Allow what it may do. Empty statements mean "same as the user". |
| `admin` sees every dashboard | Only dashboards you own or that are shared with you. |
| A policy title is the dashboard name | Dashboard resources use the dashboard **id**. |

---

# Part 2: Reference

This part describes the behavior of `pkg/api/policy`, the user and service-account routes, and dashboard ownership. It is the rule the server enforces.

## 1. Words

| Word | Meaning |
| --- | --- |
| User | A person. Fields that matter here: `id`, `username`, `enabled`, `policies` (policy ids). |
| Policy | A named document (`id`, `description`, `statements`, `system`). Attached to users by id. |
| Statement | One Allow or Deny of some actions on some resources. |
| Effect | `Allow` or `Deny`. Empty is stored as `Allow`. Anything else is rejected on save. |
| Action | A verb: `get`, `list`, `create`, `update`, `delete`, `enable`, `disable`, `reload`, `action`, or `*`. Compared without case. |
| Resource | `*`, `kind`, `kind:*`, or `kind:name`. Names are case sensitive. |
| Subject | The caller: user id, and the service-account token id when the call used a token. |
| Service account | A token owned by exactly one user. Optional `statements` narrow that user. |
| Kind-wide | `kind` or `kind:*`. Every object of that kind, not one named object. |
| Business name | The path policies use. A node is `gatewayId.nodeId`, not the storage UUID. |

A statement matches only when **one of its actions** matches and **one of its resources** matches. Actions and resources inside one statement are combined as "any of these actions, on any of these resources".

```yaml
statements:
  - effect: Allow          # Allow or Deny. Blank becomes Allow.
    actions:               # at least one
      - get
      - list
    resources:             # at least one
      - node:plant-room.1
```

`NormalizeStatements` rejects a statement with no actions, no resources, or an effect other than allow or deny. `allow` and `deny` are accepted in any case and stored as `Allow` and `Deny`. A blank effect is `Allow`. A value such as `Denied` is rejected. The same check runs when a policy or a service account is saved.

Labels, description, and timestamps are not used in the decision.

## 2. Evaluation

For a normal API check (`Allowed`):

1. The user id must resolve, `enabled` must be true, and `policies` must be non-empty. Otherwise the call is denied (`user is disabled`, `user not found`, or `access denied`).
2. If the caller presented a service account, it must exist, its `userId` must be this user, `enabled` must be true, and it must not be expired.
3. Load every statement from every policy id on the user. Unknown policy ids are skipped for this check.
4. If any matching statement is **Deny**, the call is denied.
5. Otherwise if any matching statement is **Allow**, the user ceiling allows it.
6. Otherwise the call is denied.
7. If step 2 found a service account and its `statements` list is **non-empty**, run steps 4–6 again on those statements. Both the user ceiling and the account must allow the call.

Statement order does not matter. Policy order does not matter. One Deny in any attached policy overrides an Allow in another.

There is no "policy priority" field.

### 2.1 One policy and many policies

The user field is a list of ids:

```yaml
policies:
  - readonly
  - two-nodes
```

The engine concatenates the statements. The picture below is the whole decision for that user. `two-nodes` can add an Allow that `readonly` does not have. `two-nodes` can also Deny something `readonly` would have allowed, and that Deny wins.

```mermaid
flowchart LR
  ro[readonly] --> bag[All statements]
  tn[two-nodes] --> bag
  bag --> d{Deny matches?}
  d -->|yes| no[Deny]
  d -->|no| y{Allow matches?}
  y -->|yes| ok[Allow]
  y -->|no| no
```

A user with an empty `policies` list is denied before any statement is read. Several users can list the same policy id. Editing that policy changes every one of them. Service accounts do not store policy ids. They store statements on the account.

Attaching `admin` and `readonly` together is the same as `admin`, except a Deny inside a second policy still removes what it names. `admin` is `Allow` on `*` and does not contain a Deny.

### 2.2 Kind-wide checks

`AllowedKindWide` is stricter. It is used when the server cannot name the target yet (create with a generated id) and when changing another user's `policies` or `enabled` flag.

The **user** must hold `*`, `kind`, or `kind:*` for that action. A grant on `gateway:plant-room` is enough to update **that** gateway. It is not enough to create an object whose id the server invents, and it is not enough to edit someone else's policy list.

A service account with no statements follows the user. A service account with statements is checked as well. That second check treats a kind-only resource as matched by any pattern of the same kind, so a token that only names `node:plant-room.sensor-01` still passes a kind-wide `node` check. Do not rely on a named token statement to stop creates of new objects. Omit `create` and `update` from the token when the script must not write.

## 3. Actions

| Action | Typical call |
| --- | --- |
| `get` | `GET /api/{kind}/{id}`, one metric query, quick id, status detail |
| `list` | `GET /api/{kind}` |
| `create` | `POST /api/{kind}/create` |
| `update` | `POST /api/{kind}` (save), `POST /api/{kind}/update`, `PUT`, `PATCH`, firmware upload, service-account regenerate |
| `delete` | `DELETE /api/{kind}` |
| `enable` | `POST /api/{kind}/enable` |
| `disable` | `POST /api/{kind}/disable` |
| `reload` | `POST /api/{kind}/reload` |
| `action` | Run a device or resource action (`POST /api/action`, sleeping-queue clear, backup run) |
| `*` | Every action |

`POST` on a collection is `update`, not `create`. Handlers save by id. `create` is the `/create` route.

Matching is exact after trimming space and folding case. `Get` matches `get`. `get` does not match `list`. `*` matches every action, including `action`.

An Allow of `get` does not include `update` or `action`. The device-tree cascade copies the **same** actions downward. `get` on a node includes `get` on its fields and metrics. It does not include `action` on those fields. Put `action` on its own statement when the user may run commands.

## 4. Resources

### 4.1 Shape

| Pattern | Matches |
| --- | --- |
| `*` | Every kind and every name |
| `gateway` | Every gateway (kind-wide) |
| `gateway:*` | Every gateway. Same as `gateway` for a real object. Also satisfies a kind-wide check. |
| `gateway:plant-room` | That gateway id, exactly |
| `node:plant-room.*` | The name `plant-room` and any name that continues `plant-room.` |
| `node:plant-room*` | String prefix. Also matches `plant-room-extra` and `plant-room10`. Prefer `.*` on device paths. |

`.*` is segment-safe: `plant-room.1.*` matches `plant-room.1` and `plant-room.1.s.temp`. It does not match `plant-room.10` or `plant-room.2`.

A trailing `*` without the dot is a raw string prefix. Use it only when you mean that.

`*` as a resource is not the same string as `gateway:*`. `gateway:*` does not allow tasks. `*` allows tasks.

Same-kind Allow uses exact or wildcard matching. It does not treat `node:plant-room` as a prefix of `node:plant-room.1` unless the pattern contains `*`. Cross-kind cascade, described next, is what walks down the device tree.

### 4.2 Kinds

Id-keyed kinds use the storage id as the policy name. Device-tree kinds use the dotted business name. A UUID in a URL is resolved to the business name before the check, for get, update, and delete of one object.

| Kind | API prefix | Name in a policy | In the device tree |
| --- | --- | --- | --- |
| `gateway` | `/api/gateway` | gateway id | Yes. One segment. Parent of node, source, field, metric. |
| `node` | `/api/node` | `gatewayId.nodeId` | Yes |
| `source` | `/api/source` | `gatewayId.nodeId.sourceId` | Yes |
| `field` | `/api/field` | `gatewayId.nodeId.sourceId.fieldId` | Yes |
| `metric` | `/api/metric` | Same path shape as field, or a shorter prefix | Child of the device path. Not a parent of other kinds. |
| `task` | `/api/task` | task id | No |
| `schedule` | `/api/schedule` | schedule id | No |
| `handler` | `/api/handler` | handler id | No |
| `dashboard` | `/api/dashboard` | dashboard id | No. Ownership applies as well. See [section 8](#8-dashboards). |
| `firmware` | `/api/firmware` | firmware id | No |
| `forwardpayload` | `/api/forwardpayload` | id | No. Storage name `forward_payload` is accepted and normalized. |
| `datarepository` | `/api/datarepository` | id | No. `data_repository` is normalized. |
| `virtualdevice` | `/api/virtualdevice` | id | No |
| `virtualassistant` | `/api/virtualassistant` | id | No |
| `serviceaccount` | `/api/serviceaccount` | service account id | No. `service_account` is normalized. |
| `settings` | `/api/settings/...` | settings document key | No |
| `backup` | `/api/backup`, `/api/restore` | kind only | No |
| `user` | `/api/user` | user id | No |
| `policy` | `/api/policy` | policy id | No |
| `action` | `/api/action` | kind only, when the call names no target | No. The verb `action` is different. See [section 7](#7-running-an-action). |
| `status` | `/api/server/status` | kind only | No |
| `quickid` | `/api/quickid` | kind only | No. Each id is then checked as its real resource. |
| `*` | every API | every name | Every kind |

`/api/status` (server liveness) is public and is not the `status` resource. `/api/server/status` is `get` on `status`.

## 5. Device tree

```mermaid
flowchart LR
  gw[gateway] --> nd[node] --> src[source] --> fld[field]
  gw --> met[metric]
  nd --> met
  src --> met
  fld --> met
```

Allow and Deny both walk **down** this tree, and only for a name that is a real parent of its kind.

| Kind | Segments in a real name | Example that cascades | Example that does not |
| --- | --- | --- | --- |
| `gateway` | 1 | `gateway:plant-room` | `gateway:plant-room.1` (two segments: an exact gateway id, not a path) |
| `node` | 2 | `node:plant-room.sensor-01` | a node name with a different number of segments |
| `source` | 3 | `source:plant-room.sensor-01.climate` | |
| `field` | 4 | `field:plant-room.sensor-01.climate.temperature` | |

Kind-wide names (`gateway`, `node:*`, `*`) do cascade.

A wildcard cascades when the fixed prefix does not run past that kind's segment. `node:plant-room.*` covers sources, fields, and metrics under that gateway. `gateway:plant-room.1.*` does not cascade onto nodes, because the prefix `plant-room.1` is already longer than a gateway id.

What `Allow get, list` on `node:plant-room.1` includes:

- `get` and `list` of that node
- `get` and `list` of sources `plant-room.1.<source>`
- `get` and `list` of fields under that node
- `get` of metrics under that node

What it does not include:

- `action`, `update`, or `delete` on those objects
- node `plant-room.2`, or `plant-room.10`
- gateway `plant-room` itself

`Allow get` on `gateway:plant-room` includes every node, source, field, and metric whose path starts with `plant-room.`.

`Deny` on `node:plant-room.1` hides that node and its sources, fields, and metrics, even when another statement allows `node:plant-room.*` or `*`. Sibling `plant-room.2` stays allowed.

`Deny` on `gateway:secret` hides that gateway and everything under it.

`Deny` on `metric` hides every series and does not hide field configuration or the current field value.

### 5.1 `gateway:plant-room.1` and `node:plant-room.1`

These strings are different resources.

| Resource | Meaning |
| --- | --- |
| `gateway:plant-room` | Gateway id `plant-room`. Children are `plant-room.<node>`, `plant-room.<node>.<source>`, and so on. |
| `node:plant-room.1` | Node id `1` on gateway `plant-room`. Children are sources, fields, and metrics under that node. |
| `gateway:plant-room.1` | Gateway id exactly `plant-room.1`. It does not select node `1`, and it does not open that node's children. |

The server does not look up whether a gateway id exists when it reads the policy. It counts segments. A gateway grant cascades only when the name is a single segment, or a wildcard whose prefix is still a single segment (`plant-room.*`).

Same-kind Allow is exact. `Allow` on `gateway:plant-room` does not allow a gateway whose id is `plant-room.1`.

Same-kind Deny is a path prefix. `Deny` on `gateway:plant-room` denies gateway id `plant-room.1` as well. That name is also a real one-segment parent, so the same Deny hides node `plant-room.1` and the sources, fields, and metrics under gateway `plant-room`.

`Deny` on `gateway:plant-room.1` is not a one-segment parent. It hides gateway id `plant-room.1` only. It does not hide node `plant-room.1`.

### 5.2 Reaching a list, and which rows come back

Two different questions:

1. May this caller call `GET /api/node` at all?
2. Which rows may the response contain?

A named Allow such as `node:plant-room.1` is enough for question 1 for `node`, and, because of the cascade, for `source` and `field`. Metric queries that name a path under that node are allowed too. A metric query that names no field still needs kind-wide `metric`. The response is then filtered.

- Allow patterns are OR.
- Each Deny is AND NOT.
- The caller's own filter is AND.
- If the Allow set and the Deny set cancel out, the query returns no rows. It does not return every row except the Deny.
- Kind-wide Allow (`node`, `node:*`, `*`) returns every row of that kind, minus Denies.
- A named Deny does not by itself return 403 for the list call. It removes rows. A kind-wide Deny (`node`, `node:*`, `*`) rejects the list.

Hierarchical filters assign dot segments to `gatewayId`, `nodeId`, `sourceId`, and `fieldId` in that order. `node:plant-room.1` lists as gateway id `plant-room` and node id `1`.

Id-keyed lists filter the `id` column. `task:night-*` is not valid. The supported wildcards are a trailing `.*` or a trailing `*`.

### 5.3 Writes name their target in the body

`POST /api/gateway`, `POST /api/gateway/enable`, and `DELETE /api/gateway` do not put the id in the path. The middleware allows the call only when the caller may **reach** that kind, then reads the body:

| Body | Check |
| --- | --- |
| `{"id":"plant-room", ...}` | the same action on `gateway:plant-room` |
| `{"gatewayId":"plant-room","nodeId":"1", ...}` | `node:plant-room.1` (and the longer path for source and field) |
| `["id-1","id-2"]` | every id. One failure fails the call. |
| no id (server-generated id) | kind-wide grant required |
| JSON that is not an object or an id list | kind-wide grant required |
| body over 4 MiB | rejected |

Device-tree ids that do not contain a dot are treated as storage UUIDs and resolved to the business name. Id-keyed kinds use the id as written.

Changing a user's `policies` or `enabled` field in that body requires kind-wide `update` on `user`, in addition to the rules in [section 9](#9-users).

## 6. Metrics

`/api/metric` is action `get` on `metric:<path>`.

The path is the device path of the series. The console usually sends `tags.id` equal to the field's storage UUID. The server loads that field and checks `metric:gatewayId.nodeId.sourceId.fieldId`. A quick id in the query is resolved the same way (`field`, `source`, `node`, or `gateway`).

Because metric sits under the device tree, these grants already allow the series under that path:

- `get` on `gateway:plant-room`
- `get` on `node:plant-room.sensor-01`
- `get` on `source:plant-room.sensor-01.climate`
- `get` on `field:plant-room.sensor-01.climate.temperature`
- kind-wide `get` on `gateway`, `node`, `source`, `field`, `metric`, or `*`

You do not need a separate `metric:` line for those series. Add one when you want metrics **without** granting the device, or when you want a narrower metric path than the device grant.

A query that names no field, no quick id, and no hierarchy tags requires kind-wide `metric` (`metric`, `metric:*`, or `*`). One bad series in a batch fails that query.

Block series without blocking the device:

```yaml
- effect: Deny
  actions:
    - get
    - list
  resources:
    - metric
```

`metric:plant-room.sensor-01.*` blocks one node. A Deny on the node also blocks its metrics, because Deny cascades. Use the `metric` Deny when the device must stay readable.

`readwrite` and `readonly` include kind-wide `metric`, so those users can read every series their other grants do not Deny.

## 7. Running an action

The verb `action` and the resource kind `action` are different.

| Call | Check |
| --- | --- |
| `GET /api/action/node?id=<uuid>&id=<uuid>` | `action` on every `node:gatewayId.nodeId`. Any miss fails the call. |
| `GET /api/action/gateway?id=<id>` | `action` on every `gateway:<id>` |
| `GET /api/action?resource=field:gw.n.s.f` | `action` on that field (or node, source, gateway, task, …) |
| `POST /api/action` with `[{resource: <quick id>}, …]` | `action` on every quick id in the body |
| call with no target | `action` on the resource kind `action` |

A policy that only says `action` (the kind) does **not** permit acting on an arbitrary field. Each target is checked. Cascade still applies: `action` on `node:plant-room.1` permits `action` on fields under that node.

`GET /api/gateway-sleeping-queue/clear?gatewayId=plant-room` is `action` on `gateway:plant-room`. The same path with `nodeId=sensor-01` is `action` on `node:plant-room.sensor-01`. Without `clear`, the verb is `get`. The queue is not a separate resource kind. A missing `gatewayId` is denied.

Backup `run` is `action` on `backup`. Other backup and restore routes are `list`, `delete`, or `get` on `backup`.

## 8. Dashboards

Two gates, both required.

**Policy.** `get`, `list`, `update`, or `delete` on `dashboard` or `dashboard:<id>`, like any other id-keyed kind.

**Ownership.** Applied after the policy filter, on list, get, update, and delete.

| Caller | View | Edit content | Change owner or shares | Delete |
| --- | --- | --- | --- | --- |
| Owner (`ownerId`) | yes | yes | yes | yes |
| Share with `write: true` | yes | yes | no | no |
| Share with `write: false` | yes | no | no | no |
| Anyone else, including `admin` | no | no | no | no |

A dashboard with no owner is hidden. Sharing uses username at edit time and stores that user's id, so a rename does not move the dashboard onto a different account. You cannot share with the owner. At most 32 shares. The owner is set to the caller on create and cannot be reassigned.

Write on a share does not add an action the viewer's policy denies. A `readonly` user stays read-only even when Write is ticked. `favorite` and `disabled` are fields on the dashboard, so everyone who can see it sees the same values.

A share does not grant device, metric, or quick-id rights. Those still come from the viewer's policies. `GET /api/quickid` returns the ids they may read and leaves out the rest, so one forbidden field does not hide the other widgets.

The console share box asks for a username. It does not list accounts. Deleting a user removes their share rows. Dashboards they owned stay stored under that account id and are visible to nobody, so a new account with the same username does not inherit them.

Upgrade `2.3.0-2` assigns every dashboard that has no owner to one admin. If several accounts have the `admin` policy, the username `admin` is used when it is one of them. Otherwise the earliest created admin is used. An enabled admin is preferred. A disabled admin is used only when every admin is disabled. If the installation has a single user and that user does not have `admin`, that user receives the dashboards. If several users exist and none has `admin`, startup stops. A dashboard that already has an owner keeps that owner. A username with no owner id is filled in when that user still exists.

Mobile dashboards (`type: mobile`) use the same policy and owner rules. `GET /api/dashboard` returns them to an owner or a share. The web console list hides them. The mobile app lists them.

## 9. Users

```yaml
id: user-id
username: ada
enabled: true
policies:
  - readonly
  - two-nodes
```

| Fact | Rule |
| --- | --- |
| Password | Stored hashed. Omitted from JSON responses. |
| `enabled: false` | Login fails and existing JWTs are rejected. |
| No policies | Every authorized API call is denied. |
| New user, policies omitted | Server assigns `readonly`. |
| Upgrade to 2.2.0 | Users who had no policies received `admin` once, so existing installs did not lock out. |
| `GET` or `POST /api/user/profile` | Always allowed for the signed-in user. No policy check. Exact path only. |
| Disable yourself | Rejected. |
| Delete yourself | Rejected. |
| Edit your own profile fields | Allowed by the profile route. |
| Change `policies` or `enabled` on any user, including yourself | Kind-wide `update` on `user`. |
| Create a user | Kind-wide `update` on `user`, a password, and [grant rights](#10-who-may-hand-out-access) for every policy you attach. |
| Edit another user | You must already hold every Allow that user holds. Otherwise you could reset an administrator's password. |
| Add a policy to a user | You must be allowed to grant that policy. Policies already on the account are not checked again, so you can leave your own policies in place or remove them. |
| Unknown policy id | Attaching it is rejected. A missing id must not become a later surprise. |
| Delete a user | Same "hold everything they hold" test. Stale policy ids on the target are skipped so a deleted policy cannot trap the account. Their dashboard share rows are removed. Dashboards they owned stay stored and are visible to nobody. |

`AuthorizeManageUser` allows acting on yourself without comparing policies. The profile route does not go through that check.

Service accounts owned by another user are covered by the same rule. See [section 11](#11-service-accounts).

## 10. Who may hand out access

Granting is stricter than using.

Using asks "may I do this to this object?". Granting asks "do I already hold every Allow I am about to give someone else?".

Checked when:

- creating or editing a policy's statements (`update` on `policy` is still required to reach the route)
- attaching a policy id to a user
- a service account writes either of those, in which case the account's statements must cover the grant too

| You hold | You may hand out |
| --- | --- |
| `Allow *` on `*` | Any Allow |
| `Allow get, list` on `node:plant-room.*` | `get` and/or `list` on that node pattern, or a narrower name under it (`node:plant-room.1`, and children the cascade covers) |
| `Allow get` on `node:plant-room.1` only | Not kind-wide `node`. A single object is not the whole kind. |
| A Deny that overlaps the Allow you want to give | You may not give that Allow |
| Any Deny statement inside the document you are writing | Yes. A Deny does not add access. |

You cannot attach `admin` unless you already hold everything `admin` holds, which means you hold `*` yourself.

Detaching a policy does not require grant rights for the removed id. Deleting a policy that is still attached to any user is rejected (`policy in use`). Remove it from those users first. Built-in policies cannot be deleted.

### 10.1 Built-in policies

Created and updated by `EnsureBuiltInPolicies` at startup. `system: true`. API edits and the `system` flag on a custom policy are rejected. If the code definition is unchanged, timestamps are left alone. If the code definition changes, statements are replaced and `createdOn` is kept.

**`admin`**

```yaml
effect: Allow
actions: ["*"]
resources: ["*"]
```

**`readwrite`**

Actions: `get`, `list`, `create`, `update`, `delete`, `enable`, `disable`, `reload`, `action`.

Resources: `gateway`, `node`, `source`, `field`, `task`, `schedule`, `handler`, `dashboard`, `firmware`, `forwardpayload`, `datarepository`, `virtualdevice`, `virtualassistant`, `serviceaccount`, `metric`, `action`, `status`, `quickid`.

Plus `get` on `settings:system_settings` only.

Not included: `user`, `policy`, `backup`, and the other settings keys. So `readwrite` cannot create users, edit policies, run backups, read backup locations, or reset the JWT secret.

**`readonly`**

Same resources as `readwrite`, including `settings:system_settings`. Actions are only `get` and `list`. No `action`, so a readonly user cannot run device commands or clear a sleeping queue.

Kind-wide `gateway`, `node`, `source`, and `field` already cascade to metrics. The explicit `metric` entry still matters for a metric query that names no field, and it makes the grant obvious.

## 11. Service accounts

```yaml
id: account-id
userId: ada-id          # required, immutable after create
name: chart-bot
enabled: true
neverExpire: true
expiresOn: "2026-12-31" # ignored when neverExpire is true
statements: []          # empty: same rights as ada
```

```mermaid
flowchart LR
  tok[Token] --> who{Owner, enabled, unexpired?}
  who -->|no| deny[Deny]
  who -->|yes| usr{User allows?}
  usr -->|no| deny
  usr -->|yes| stmt{Account statements}
  stmt -->|none or allow| ok[Allow]
  stmt -->|deny or no allow| deny
```

| Field | Rule |
| --- | --- |
| `userId` | Always set. The account acts as that user. It cannot be moved to another user. |
| `statements` | Same shape as policy statements. Empty means "do not narrow". Non-empty is a second full evaluation, not a filter applied on top of an implicit Allow. |
| `enabled` | `false` rejects the token (`service account is disabled`). Omitted on create is stored as `true`. |
| `neverExpire` | Skips the date check. |
| `expiresOn` | Expired when the timestamp is before now. If `neverExpire` is false and the date is missing, the account is expired. |
| Token | `id` plus a secret, presented as `id_secret`. The secret is returned on create and regenerate only. The stored record does not keep the raw secret. |
| Regenerate | `POST /api/serviceaccount/regenerate` with `{"id":"..."}`. Requires `update` on that account. The old token id stops working. Sessions that carried it stop. |
| Update | Saving the account does not rotate the token. |

### 11.1 What a non-empty statement list means

The account can do something only when **both** are true:

1. The user's policies allow it.
2. The account's own statements allow it, and none of them Deny it.

Consequence: a list that contains only

```yaml
- effect: Deny
  actions: ["*"]
  resources: ["metric"]
```

allows **nothing**. There is no Allow, so step 2 fails for every call.

To keep the user ceiling and remove metrics:

```yaml
statements:
  - effect: Allow
    actions: ["*"]
    resources: ["*"]
  - effect: Deny
    actions: [get, list]
    resources: [metric]
```

`Allow *` on the account does not exceed the user. If the user is `readonly`, the script still cannot `update`.

An Allow on the account for `gateway:other` does nothing if the user has no grant for `other`.

List results use the intersection of the two scopes. If the overlap is empty, the list is authorized to be called only when the kind check passed, and the query is forced to return no rows.

Changing another user's `policies` or `enabled` flag still requires the user to hold kind-wide `update` on `user`. A named statement on the token does not block a kind-wide check for that kind. See [section 2.2](#22-kind-wide-checks).

A user may own many service accounts. Disabling the user rejects every token. Disabling one account, or letting it expire, rejects only that token. Regenerating replaces the token id, so sessions that used the old id stop. Login with the raw token issues a JWT that carries the user id and the service account id. Later API calls are checked as that pair.

### 11.2 Who can see and manage accounts

| Caller | List and manage |
| --- | --- |
| Any user with `get`/`list`/`update` on `serviceaccount` | Their own accounts (`userId` equals the caller) |
| Kind-wide `update` on `user`, and the caller holds every Allow the owner holds | Accounts of that other user too |

Creating an account for another user is the same test as editing that user. The new token would carry the owner's rights, so a weaker user must not be able to mint it.

The route still requires the matching `serviceaccount` action (`list`, `get`, `update`, `delete`, `enable`, `disable`). Kind-wide `user` update does not skip that.

`readwrite` includes kind-wide `serviceaccount`, so those users manage **their own** accounts and cannot pull an administrator's token. They do not have kind-wide `user`.

## 12. Settings and backup

Settings routes are named documents, not one blob.

| Call | Action | Resource |
| --- | --- | --- |
| `GET /api/settings/system` | `get` | `settings:system_settings` |
| `GET /api/settings/backuplocations` | `get` | `settings:system_backup_locations` |
| `GET /api/settings/system/jwtsecret/reset` | `update` | `settings:system_dynamic_secrets` |
| `POST /api/settings` | `update` | `settings`, then the body names the document |

`system_settings` is language, units, and similar console data. `readonly` and `readwrite` may read it.

`system_backup_locations` can hold credentials. `system_dynamic_secrets` resets the JWT secret and signs everyone out. Neither is in `readonly` or `readwrite`. Grant them only on a policy that should administer the server. Other stored keys (`system_jobs`, `version`, `telemetry`) use `settings:<key>` when a route names them. A kind-wide `settings` grant covers every key.

Backup and restore are the kind `backup`:

| Call | Action |
| --- | --- |
| list / get backup routes | `list` or `get` |
| delete | `delete` |
| run | `action` |

## 13. Quick id

`GET /api/quickid?id=field:gw.n.s.f&id=node:gw.n` checks `get` on each underlying resource. It does not also require the `quickid` kind when at least one id is present. A policy that only says `quickid` does not allow those ids. Ids the caller cannot read are removed from the query. The call fails only when every id is denied. An empty id list requires `get` on `quickid`.

Supported types map to `gateway`, `node`, `source`, `field`, `task`, `schedule`, `handler`, `firmware`, `datarepository`, and `forwardpayload`. An unknown `kind:rest` string is checked as that kind and name. A malformed id fails the request.

Device-tree cascade applies. `get` on `node:gw.n` allows a quick id for a field under that node.

## 14. Requests that are not policy-checked

Unauthenticated:

- `OPTIONS` on any path
- `GET /api/status`
- `POST /api/user/login`
- `POST /api/user/registration` (present, not used by the product)
- `POST /api/oauth/login`, `/api/oauth/token`
- `POST /api/plugin/gateway`
- the insecure shared-files prefix

Authenticated, then not checked against a resource:

- `/api/user/profile` for the signed-in user, including a service-account token of that user. The profile payload cannot change `policies` or `enabled`.
- `/api/version`
- `/api/ws` (the socket itself). Do not treat a socket as permission to read a device. Device reads still go through `/api/...` checks.
- `/api/oauth/token-alexa` is skipped by the policy mapper. It still requires whatever authentication the route applies.

Everything else under `/api/` is mapped to an action and a resource.

## 15. HTTP mapping notes

| Path pattern | Action |
| --- | --- |
| `GET /api/{kind}` | `list` |
| `GET /api/{kind}/{id}` | `get` |
| `POST /api/{kind}` | `update` |
| `POST /api/{kind}/create` | `create` |
| `POST /api/{kind}/update` | `update` |
| `DELETE /api/{kind}` | `delete` |
| `POST /api/{kind}/enable` | `enable` |
| `POST /api/{kind}/disable` | `disable` |
| `POST /api/{kind}/reload` | `reload` |
| `POST /api/firmware/upload/{id}` | `update` on `firmware:{id}` |
| `POST /api/serviceaccount/regenerate` | `update` |

`/api/metric`, `/api/quickid`, `/api/action`, `/api/gateway-sleeping-queue`, `/api/settings/...`, and `/api/backup` use the special mappings above rather than this table.

After the path check, collection writes go through the body check in [section 5.3](#53-writes-name-their-target-in-the-body).

## 16. Worked policies

### 16.1 Read two nodes, operate them, hide metrics

```yaml
id: two-nodes
description: Two nodes, no charts
statements:
  - effect: Allow
    actions: [get, list]
    resources:
      - node:plant-room.sensor-01
      - node:plant-room.sensor-02
      - dashboard
      - quickid
      - status
  - effect: Allow
    actions: [action]
    resources:
      - node:plant-room.sensor-01
      - node:plant-room.sensor-02
  - effect: Deny
    actions: [get, list]
    resources:
      - metric
```

Attach it alone, or next to another policy. If you also attach `readonly`, that policy's kind-wide `metric` Allow is cancelled by this Deny.

The user still cannot see gateway `plant-room` in the gateway list. Add `gateway:plant-room` if the console should open that gateway. Do not write `gateway:plant-room.sensor-01` for this purpose. That string is a gateway id, not the node.

### 16.2 Whole gateway, except one node

```yaml
id: plant-room-except-1
statements:
  - effect: Allow
    actions: [get, list, action]
    resources:
      - gateway:plant-room
  - effect: Deny
    actions: ["*"]
    resources:
      - node:plant-room.1
```

Node 1, its sources, fields, and metrics are denied. Other nodes under `plant-room` stay allowed, including their metrics.

### 16.3 Charts for one field, no other devices

```yaml
id: temp-chart-only
statements:
  - effect: Allow
    actions: [get]
    resources:
      - metric:plant-room.sensor-01.climate.temperature
      - quickid
```

This does not grant `get` on the field resource. A widget that only calls `/api/metric` works. A widget that loads the field record needs `field:plant-room.sensor-01.climate.temperature` as well.

### 16.4 Two policies on one user

```yaml
# user
policies:
  - readonly
  - plant-room-ops
```

```yaml
id: plant-room-ops
statements:
  - effect: Allow
    actions: [update, action, enable, disable]
    resources:
      - gateway:plant-room
```

`readonly` supplies `get` and `list` everywhere it covers, including metrics. `plant-room-ops` adds writes and commands under that one gateway only. Together they do not grant `update` on any other gateway, and they do not grant `user` or `policy`.

### 16.5 Script limited to one node

User `ada` has `policies: [admin]`. The script must not inherit that.

```yaml
userId: ada-id
name: node-1-reader
enabled: true
neverExpire: true
statements:
  - effect: Allow
    actions: [get, list]
    resources:
      - node:plant-room.1
```

The script can read that node, its sources, fields, and metrics. It cannot read node 2, cannot run `action`, and cannot call user or policy APIs. An empty `statements` list would have made it an administrator.

### 16.6 Identity administrator

Can manage users and policies, and cannot operate devices. Grant checks still apply: this person can attach only policies they hold. With the statements below they do **not** hold device rights, so they cannot attach `admin` or `readwrite`. Give this policy to someone who already holds those rights, or add the device Allows here, if they should be able to hand them out.

```yaml
id: identity-admin
statements:
  - effect: Allow
    actions: [get, list, update, delete, enable, disable]
    resources:
      - user
      - policy
      - serviceaccount
```

They still cannot delete `admin`, `readwrite`, or `readonly`, and they cannot delete a policy that is attached to a user.

## 17. Errors

| Condition | Result |
| --- | --- |
| No credentials | 401 |
| User disabled, token disabled, token expired, token for another user | 401 |
| Policy says no | 403 `access denied` |
| Malformed quick id or action target | 403. The middleware reports every authorization failure as Forbidden. |
| Policy statement effect typo, or empty actions/resources | save rejected |
| Edit or delete of `admin`, `readwrite`, `readonly` | rejected, system policy |
| Delete a policy still listed on a user | rejected, policy in use |
| Attach a policy id that does not exist | rejected |
| Hand out an Allow you do not hold | 403 |
| Edit a user who holds rights you do not hold | 403 |
| Dashboard you do not own and that is not shared | 403 |
| Shared dashboard, write false, caller tries to save | 403 read only |
| Disable or delete the calling user | 400 |

Policy changes are cached when the policy or user is saved. A request after a successful save sees the new statements. Built-in policies are refreshed at process start when their code definition changed.
