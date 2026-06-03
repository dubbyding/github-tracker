# Data Models

> Persistent data models for github-tracker. There are none yet.

## Current state

**No persistent data models exist.** The backend is a stateless health-check
scaffold: the only data shape is `health.Status` (`{status, version}`), which is
computed per request and never stored. There is no database, no ORM, and no
migrations in the repo today.

github-tracker's product intent (tracking GitHub repositories and their
activity) implies future entities — but none have been designed or implemented.
This file reserves the slot so the first model lands with full documentation.

## When you add a model, document here

For each new entity, capture:

- [ ] **Entity** — name and one-line purpose.
- [ ] **Fields** — name, type, nullability, default.
- [ ] **Relationships** — references to / from other entities (cardinality).
- [ ] **Constraints** — uniqueness, checks, foreign keys, required fields.
- [ ] **Indexes** — indexed columns and why (query patterns served).
- [ ] **Migrations** — how the schema is created/altered (tool, file location).
- [ ] **Lifecycle** — how rows are created, updated, soft/hard deleted, retained.

Also: choose and record the persistence layer (DB engine, driver/library) here
and in `services/backend.md` when the first model is introduced, and keep any
API shapes that expose model data in sync with `api-catalog.md`.
