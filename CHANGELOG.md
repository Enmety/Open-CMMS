# Changelog

All notable changes to Open-CMMS are documented in this file.

## [1.4.1] — 2026-12-27

### Fixed

- **Universal Import Center column mapping** — a bare `name` CSV/JSON column is no longer always mapped to `display_name`. People/payroll still map `name` → `display_name`; vendors, parts, locations, assets, PM, meters, and categories map `name` → `name`. This stopped vendors/parts being created with blank names and locations being rejected as “missing location name” when the file used a `name` column.
- **Vendor import validation** — rows without a vendor name are warned and skipped instead of creating a blank-named vendor when only email/contact fields are present.

## [1.4.0] — 2026-03-27

### Added

- **Universal Import Center** — 1-button multi-file bulk import for CSV, TSV, pipe/semicolon-delimited, JSON, YAML, XML, XLSX, vCard (2.1/3.0/4.0), and LDIF, plus automatic sorting of SOPs, manuals, pictures, and floorplans/CAD into `Imports/` subfolders.
- **Smart schema auto-mapper** with synonym packs for Hippo CMMS, Fiix, UpKeep, Limble, MaintainX, IBM Maximo, SAP PM, QuickBooks, Gusto, BambooHR, ADP, Workday, Microsoft 365 / Entra ID, Google Workspace, and Active Directory CSV/LDIF.
- **Encoding & date resilience** — UTF-8 (BOM), UTF-16LE/BE, Windows-1252 / ISO-8859-1; ISO 8601, US/EU dates, Excel serials, Unix timestamps; ISO 14224 / ISO 55000 field support.
- **Dry-run preview** with idempotent upsert and downloadable starter templates per category.
- **Master Directory / HR Sync** — 1-button hire/fire sync from Active Directory/LDAP, Microsoft Graph, Slack, Notion, UniFi Access, SCIM 2.0, or payroll/HR files; safe deactivate (never hard-delete); last-admin protection.
- **SCIM 2.0** provisioning endpoints (`/scim/v2/Users`) for Okta, Entra ID, JumpCloud, Gusto, Rippling, OneLogin, BambooHR.
- **Software versioning** — root `VERSION` file, `AppVersion` (ldflags-overridable), `GET /api/version`, sidebar version badge.

### Changed

- Imports layout expanded to People, Vendors, Payroll, Assets, Parts, Locations, SOPs, Manuals, Pictures, and Floorplans subfolders.
- User model gains directory/HR fields (`external_source`, `external_id`, `email`, `display_name`, `department`, `job_title`, `employee_id`, `phone`, `manager`, `employment_status`) via additive SQLite migration v7.
