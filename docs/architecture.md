# Architecture

SOUL uses a modular monolith. Modules share the single Go process and PostgreSQL database but retain separate domain responsibilities.

## Initial modules

- `character` — stable character identity
- `personality` — personality and communication style
- `emotion` — emotional state and events
- `life` — routines and life events
- `social` — friends and relationships
- `memory` — character, user, and conversation memory
- `news` — external real-news integration
- `adaptation` — bounded user adaptation
- `initiative` — proactive conversation settings
- `conversation` — orchestration of chat
- `professional` — later Digital Twin extension
- `ai` — provider and prompt abstractions

## Phase 0 boundaries

Only the application scaffold, configuration, infrastructure connections, HTTP server, and health endpoints exist now. Domain modules start in later phases.
