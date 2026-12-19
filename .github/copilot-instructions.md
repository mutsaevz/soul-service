# SOUL workspace instructions

- Follow the Phase 0 and later roadmap in the attached specification.
- Implement mandatory requirements before Digital Twin extensions.
- Use Go 1.25+, Gin, GORM, PostgreSQL, Redis, and Goose.
- Use modular monolith boundaries; do not create microservices.
- Write tests with implementation.
- Do not AutoMigrate production data or place fake character facts in prompt-only code.
- Keep Redis secondary to PostgreSQL.
