# Changelog

Notable changes to MyController are listed here. Use this file as the source for GitHub release notes.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
Version numbers follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

---

## [Unreleased]

Draft for **2.3.0** (`versions.txt`). Compared to [v2.2.0](https://github.com/mycontroller-org/server/releases/tag/v2.2.0).

### Added

- MQTT gateway clients accept `keepAlive`, `pingTimeout`, `writeTimeout`, and `connectTimeout` on `provider.protocol` (duration strings such as `60s`). Blank or invalid values use `60s`, `20s`, `10s`, and `30s`. Keepalive is whole seconds, at least `1s`, and at most `65535s`. When the keepalive is above `10s`, the ping timeout stays at least one 5s check under half the keepalive, and a zero write or connect timeout uses the default, so a slow path does not drop the connection. The MQTT handler client reads the same four fields. The gateway form groups these four fields under **MQTT Timeouts**, after the broker and topic fields.
- Dashboards belong to the user who creates them. Dashboard settings has **Share with**: type a username (no user list) and tick **Write** if that person may change the dashboard. Without Write they can view it only. A shared user still only sees widgets whose fields and devices their own policy allows; other resources on that dashboard are left out.
- Release archives for **macOS** (`darwin/amd64` Intel and `darwin/arm64` Apple Silicon).
- **Created on** timestamp on all stored resources (gateway, node, source, field, firmware, dashboard, data repository, forward payload, schedule, task, handler, virtual device, virtual assistant, user, settings). New records get the current time. Existing records stay at the zero time (shown as empty / never). Policy and service account already had this field.
- **Service account enable**: edit form, list, details, and bulk list actions (Enable / Disable), using the same `enabled` field as other resources. Accounts that are not enabled cannot log in or keep a session.
- CLI: `myc disable service-account` / `myc enable sa` (optional `--user`).
- **Regenerate token** on a service account (details view, and `myc regenerate service-account`). The previous token stops working, including sessions already opened with it. The new token is shown once.
- Topology: hierarchical **quick id** with copy (`gw1`, `gw1.node1`, `gw1.node1.source1`, `gw1.node1.source1.field1`) on the sidebar and resource details. CLI `myc get` already printed this column.
- Topology: **Download** (SVG of the current graph, as shown on screen).
- Topology: multi-select **gateway** and **node** filters (empty = all). Child-nodes applies to every selected node.
- Topology: **Alt-drag** moves a resource and its children together (left or right Alt, press or release at any time during the drag).
- Locale key `topology` in every language file.

### Changed

- Actions builds with Go 1.27.4. Container images use Alpine 3.25. The web console uses Yarn 4.19.0. Go modules and web console packages are updated. `go.mod` stays on Go 1.26.2.
- A gateway allow or deny cascades to nodes only when the gateway id is one segment. `gateway:plant-room.sensor-01` is that gateway id. It is not node `sensor-01` of gateway `plant-room`. Use `node:plant-room.sensor-01` for the node. `docs/access-control.md` is rewritten as a short guide plus a full reference for users, policies, and service accounts.
- Indic console locales (Hindi, Kannada, Malayalam, Tamil, Telugu): IoT resource names (gateway, node, source, field, firmware, data repository, resource, virtual device, virtual assistant, payload, forward payload, quick ID, protocol, label, library, variable, chart interpolation) are native-script loanwords (Tamil கேட்வே, லேபிள், வேரியபிள், லினியர்), not Latin English and not calques such as நுழைவாயில். Product names and protocol abbreviations stay Latin. Relative timestamps (Last seen, Created on, No change since) follow the selected language (`Intl.RelativeTimeFormat`; under ~45 seconds still shows “a few seconds ago”).
- Console colour scheme is PatternFly **light**, **dark**, or **system** (follows the OS). Custom themes from the data repository (`labels.gui_theme`) are removed. The choice is stored in the browser (`localStorage` `mc-theme`). The header has a compact joined theme control and a locale dropdown (`🇬🇧 EN-UK`). Dark mode uses PatternFly tokens for labels, forms, topology, and widgets. Dashboard tiles no longer use a grey fill.
- Release workflow builds host binaries (Go 1.27.4 in Actions) and copies only those binaries into Alpine 3.25 images on the same runner (no artifact upload/download). Images are pushed to GHCR, Quay, and Docker Hub as a single multi-arch `:${VERSION}` tag (no per-arch tags). `main` republishes the `development` pre-release by deleting and recreating it.
- Policy **Import** uses `storage.Upsert` so `createdOn` / `modifiedOn` come from the backup file (same as other resources). Built-in policies are still skipped.
- Built-in policies (admin / readwrite / readonly) are no longer rewritten on every start. `ModifiedOn` stays unless the code definition changed. Existing rows without `CreatedOn` are backfilled from `ModifiedOn` once.
- `make setup-release` now requires both versions: `make setup-release VERSION=x.y.z NEXT_VERSION=x.y.z`. The PR writes `NEXT_VERSION` into `versions.txt`.
- Topology Force layout: dragging one node no longer bounces the others. Layout waits for a real surface size and fits after the simulation settles. Force no longer crashes when a node is mid-attach (`getParent` on a source with no parent).
- Topology node/gateway filters use a checkbox select with ticks; the closed field shows selected names, not “All … + count”.
- Topology sidebar: long field values truncate with a tooltip; timestamps stay visible. Divider above labels and the chart matches the other rules in the panel. Esc closes the sidebar; click outside does not.
- Sleeping queue tab skips `/api/gateway-sleeping-queue` when the gateway is disabled or the node has `sleep_queue_disabled` (avoids the 2s timeout).
- Successful **login** clears notification drawer and toasters. Failed `/user/login` is not added as an interceptor alert. Page refresh does not wipe other alerts.
- The web console dashboard list skips phone screens (`type: mobile`). Those screens stay on the server for the mobile app. Desktop dashboards, including ones with no type, are unchanged.
- A dashboard is listed only for its owner and for users named under Share with. Renaming a user keeps the dashboards they own and the shares that name them. Deleting a user removes their share rows; dashboards they owned stay stored and are visible to nobody. `GET /api/quickid` returns the resources the caller may read and omits the ones they may not, instead of failing the whole request.

### Fixed

- Console URL fields accept a hostname with no public suffix, such as `tcp://mosquitto:1883`. MQTT broker, Ethernet server, ESPHome, Philips Hue, generic HTTP, and webhook URLs share this check.
- In-memory filters match integer and float fields. Task conditions on a numeric property no longer fail closed.
- 24-hour charts include the day on each point (`2nd 14:30`), so the latest reading is not drawn on yesterday's same clock time. Field metrics, dashboard charts, and spark lines share this format.
- Dashboard utilization table with mixed resources honors the global **Hide Status Column** and **Hide Value Column** settings. A resource that turns off **Use Global** can still show its own columns.
- Source `Save` looks up `createdOn` by storage id, so renaming gateway/node/source id does not reset the timestamp.
- Settings live `update()` path preserves `createdOn`.
- Select multi-select used by Task / Schedule / User / Policy forms still uses typeahead chips; checkbox style is only for Topology filters.

### Upgrade notes

- No data migration is required for `createdOn`. Existing resources keep a zero timestamp.
- User and service account `disabled` becomes `enabled` (upgrade `2.3.0-1`). Existing accounts stay usable.
- Dashboards saved with no owner are assigned to an admin user (upgrade `2.3.0-2`). If several users have the admin policy, the user named `admin` is chosen, otherwise the earliest created admin. Other users no longer see those dashboards until that owner shares them. A dashboard that already names an owner keeps that owner; a missing owner id is filled in when the user still exists.

---

## [2.2.0] - 2026-09-17

See the [v2.2.0 GitHub release](https://github.com/mycontroller-org/server/releases/tag/v2.2.0) for the full notes (access control, CLI aliases, in-tree web console, topology, locales, MySensors FOTA, HTTPS persist).
