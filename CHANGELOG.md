# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## Unreleased

## [0.14.0] - 2026-12-14

### Fixed

- Fixed `Provider produced inconsistent result after apply` (`element ... has vanished`) when a new level, check group, or check on a `dx_scorecard` uses a map key that is not the snake-cased form of its `name`. New elements are now matched to their configured key by name.
- Fixed `Provider produced inconsistent result after apply` and perpetual diffs when the DX API returned a `dx_entity`'s aliases in a different order than configured.

### Changed

- Docs: `scorecard_level_key` and `scorecard_check_group_key` on `dx_scorecard` checks are now described as matching the map key of the level or check group, not the snake-cased form of its name.

## [0.13.0] - 2026-12-08

### Added

- Added the optional `max_retries` provider attribute (default `2`, maximum `10`) to control how many times a request rejected with `429 Too Many Requests` is retried. Set it to `0` to fail immediately.

### Fixed

- Requests that the DX Web API rejects with `429 Too Many Requests` are now retried after the `Retry-After` duration instead of failing the plan or apply. ([#74](https://github.com/get-dx/terraform-provider-dx/issues/74))
- `dx_entity` now removes an entity from state when it was deleted outside Terraform, instead of failing every plan with a 404.
- Fixed `Provider produced inconsistent result after apply` when adding a level, check group, or check to an existing `dx_scorecard`. New elements now plan their `id` as known after apply instead of null.

### Changed

- Internal: Bumped `terraform-plugin-framework` to v1.17.0.

## [0.12.0] - 2026-11-05

### Added

- Added `default_display_entity_type_identifier` and `default_display_grouping` to the `dx_scorecard` resource, to configure the scorecard's default results view. Omitting either attribute clears it on the next update, including a value set in the DX UI.
- Added the computed `public_id` attribute to the `dx_catalog_relation` resource, for use in `relation:<public_id>` values of `dx_scorecard.default_display_grouping`.

### Changed

- Internal: Switched from deprecated `/entities.*` and `/entityTypes.*` route paths to `/catalog.entities.*` and `/catalog.entityTypes.*`. No change in behavior.

## [0.11.5] - 2026-10-22

### Added

- Added the `dx_catalog_relation_edge` resource for managing an edge between two catalog entities for a relation definition.

## [0.11.4] - 2026-10-07

### Fixed

- Fixed `Provider produced inconsistent result after apply` when the DX API returned a `dx_scorecard`'s `entity_filter_type_identifiers` in a different order than configured.

## [0.11.3] - 2026-09-24

- Deprecated `evaluation_frequency_hours` on the `dx_scorecard` resource. DX removed this setting in March 2026 and now schedules scorecard evaluations automatically, so the API ignores any value sent to it. The attribute is now optional and no longer sent to the API; it will be removed in a future release.

- Fixed `Provider produced inconsistent result after apply` when `evaluation_frequency_hours` was set to any value other than `2` on a `dx_scorecard`.

- Documented that `checks`, `levels`, and `check_groups` map keys on a `dx_scorecard` must be the snake-cased form of their element's `name`.

## [0.11.2] - 2026-09-22

- Added support for File Matching Rule properties (Thank you to @shaun-mccormick-zocdoc!)
- Added support for `email`, `slack_channel`, and `msteams_channel` property types
- Fixed `openapi` properties by adding the required `enable_interactivity` field

## [0.11.1] - 2026-09-15

### Changed

- Fixed support for defining properties of type `select` (Thank you to @shaun-mccormick-zocdoc!)

## [0.11.0] - 2026-06-22

### Changed

- BREAKING: Each alias entry in the `dx_entity` resource now requires an `instance_identifier` field (e.g. a specific GitHub Enterprise Server deployment). If you have two or more connections to the same type of system, you will need this field to disambiguate the instance each alias comes from.

  To migrate, add `instance_identifier` to each alias entry:

  ```diff
  resource "dx_entity" "payment_service" {
    identifier     = "payment-service"

    # ...

    aliases = {
      github_repo = [
        {
          identifier          = "1234567890"
  +       instance_identifier = null
        }
      ]
      pagerduty_service = [
        {
          identifier          = "PD12345"
  +       instance_identifier = null
        }
      ]
    }
  }
  ```

## [0.10.0] - 2026-05-29

### Added

- A new `dx_relations` resource so you can manage relation definitions and sync them to DX.


## [0.9.1] - 2026-05-08

### Fixed

- `dx_scorecard` resource: Added support to clear a previously-set `entity_filter_sql` field.

## [0.9.0] - 2026-04-16

### Changed

- POTENTIALLY BREAKING: Fixed non-determinism in internal ordering logic for `dx_scorecard` resource state. (https://github.com/get-dx/terraform-provider-dx/pull/48 - thank you to @mavenraven!)
  - Now relies on matching based on level, check group, and check IDs rather than array positions
  - Existing users upgrading from the position-based ordering to ID-based matching may see one-time drift on their first plan if the old provider had already mismatched check-to-key mappings due to non-deterministic API ordering. After one apply cycle, state will be correct and stable going forward.
  - On scorecard _creation_, level and check group IDs are not yet available, so names are converted to snake case for comparison. Make sure each check has a `scorecard_level_key` or `scorecard_check_group_key` that matches the snake cased name of its level or check group, or inconsistent state warnings will display.

## [0.8.0] - 2026-01-29

### Added

- A new `dx_entities` data source to list all entities of a given type from the catalog.

---

## [0.7.0] - 2025-12-23

### Added

- A new `dx_entity` data source so you can easily synchronize data from DX into other applications.

---

## [0.6.0] - 2025-12-05

### Added

- A new `dx_entity` resource so you can define entities in terraform and synced to DX.

## [0.5.1] - 2025-12-01

### Docs

- Updated version in docs/README to latest.

## [0.5.0] - 2025-12-01

### Added

- Added support for managing entity types in DX with the `dx_entity_type` resource.

## [0.4.0] - 2025-10-09

### Changed

- BREAKING: Added validation that each check within a level or check group has a distinct `ordering` value. This protects against unexpected ordering changes in API responses, which can cause Terraform to incorrectly identify checks in the state. This is essentially a follow-up to the change in version 0.2.0.
- BREAKING: Added full model validation when _updating_ a scorecard, in addition to _creating_ a scorecard.
- Internal acceptance tests: sleep for 2 seconds before deleting a scorecard, to avoid a possible race condition with evaluating scorecard checks during the deletion.

### Docs

- `README.md`: Corrected provider name and version string
- `README.md`: Added section about compatibility with DX Web API
- `CONTRIBUTING.md`: Added instructions for updating the version string when applicable
- `CONTRIBUTING.md`: Correct instruction for generating docs

## [0.3.2] - 2025-06-18

### Changed

- Fixed a bug where `check.output_aggregation` would send `""` in requests even if it was `null` in the plan.

## [0.3.1] - 2025-06-13

### Added

- Added support for `output_custom_options` in a check.

## [0.3.0] - 2025-06-13

### Changed

- Added support for `tags` on a scorecard.

- BREAKING: Made several check fields optional and treat the empty string `""` as if it is `null` in API responses.

  Changed fields:

  - `check.description`
  - `check.filter_message`
  - `check.filter_sql`
  - `check.external_url`

  This is a (small) breaking change because values of `""` in _configuration files_ will be sent as requests, then the responses will be transformed into `null`, creating inconsistent state values. The fix is to either set these fields explicitly to `null` or remove them from the config file.

- Added more validation around level and check group keys within the checks map.
  - Depending on the scorecard's type, either `scorecard_level_key` or `scorecard_check_group_key` must be present
  - The value of the check's grouping key must match one of the defined groupings

## [0.2.2] - 2025-06-12

### Changed

- Fixed handling of associations when importing. When there is no previous key in state, we fallback to _generating_ one by converting the item's name to snake case.

## [0.2.1] - 2025-06-11

### Changed

- Updated TF examples to recommend the new version string `~> 0.2.0`

## [0.2.0] - 2025-06-11

### Changed

- BREAKING: Restructured the `dx_scorecard` resource so the following attributes are now maps instead of lists:

  - `levels`
  - `check_groups`
  - `checks`

  This allows the provider to keep track of the identity of these objects and pass their IDs to updates, so check history is preserved.

## [0.1.2] - 2025-06-10

### Changed

- Fixed handlings of points-based fields and output fields

## [0.1.1] - 2025-06-06

### Changed

- Updated plugin address to `registry.terraform.io/get-dx/dx` in code and example docs

## [0.1.0] - 2025-06-06

Initial published release.

### Added

- Provider
- `dx_scorecard` resource

[0.14.0]: https://github.com/get-dx/terraform-provider-dx/compare/v0.13.0...v0.14.0
[0.13.0]: https://github.com/get-dx/terraform-provider-dx/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/get-dx/terraform-provider-dx/compare/v0.11.5...v0.12.0
[0.11.5]: https://github.com/get-dx/terraform-provider-dx/compare/v0.11.4...v0.11.5
[0.11.4]: https://github.com/get-dx/terraform-provider-dx/compare/v0.11.3...v0.11.4
[0.11.3]: https://github.com/get-dx/terraform-provider-dx/compare/v0.11.2...v0.11.3
[0.11.2]: https://github.com/get-dx/terraform-provider-dx/compare/v0.11.1...v0.11.2
[0.11.1]: https://github.com/get-dx/terraform-provider-dx/compare/v0.11.0...v0.11.1
[0.11.0]: https://github.com/get-dx/terraform-provider-dx/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/get-dx/terraform-provider-dx/compare/v0.9.1...v0.10.0
[0.9.1]: https://github.com/get-dx/terraform-provider-dx/compare/v0.9.0...v0.9.1
[0.9.0]: https://github.com/get-dx/terraform-provider-dx/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/get-dx/terraform-provider-dx/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/get-dx/terraform-provider-dx/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/get-dx/terraform-provider-dx/compare/v0.5.1...v0.6.0
[0.5.1]: https://github.com/get-dx/terraform-provider-dx/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/get-dx/terraform-provider-dx/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/get-dx/terraform-provider-dx/compare/v0.3.2...v0.4.0
[0.3.2]: https://github.com/get-dx/terraform-provider-dx/compare/v0.3.1...v0.3.2
[0.3.1]: https://github.com/get-dx/terraform-provider-dx/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/get-dx/terraform-provider-dx/compare/v0.2.2...v0.3.0
[0.2.2]: https://github.com/get-dx/terraform-provider-dx/compare/v0.2.1...v0.2.2
[0.2.1]: https://github.com/get-dx/terraform-provider-dx/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/get-dx/terraform-provider-dx/compare/v0.1.2...v0.2.0
[0.1.2]: https://github.com/get-dx/terraform-provider-dx/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/get-dx/terraform-provider-dx/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/get-dx/terraform-provider-dx/releases/tag/v0.1.0
