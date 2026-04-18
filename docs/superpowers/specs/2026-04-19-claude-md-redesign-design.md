# CLAUDE.md Redesign Spec

## Summary

Rewrite the existing CLAUDE.md from a copy-pasted technical doc into a structured AI development guide using the "concern-separation" approach.

## User Requirements

- **Language**: Mixed. Structure and instructions in English, business descriptions in Chinese.
- **Scope**: Full rewrite, not incremental additions.
- **Roadmap**: Include all 12 planned features with priority and phasing in CLAUDE.md.
- **Architecture**: Maintain current direction (MongoDB + JWT, migrate from localStorage).
- **Standards**: Strict. Explicit naming conventions, error handling patterns, commit message format, git workflow, lint requirements.
- **Testing**: Full coverage. Backend unit + integration tests, frontend component + E2E tests, with coverage targets.
- **Security**: Basic. API key management, input validation, CORS. JWT best practices defined for when Auth is implemented.

## Structure (Concern-Separation Approach)

Six sections, organized by concern rather than by module:

1. **Project Overview** — What it is, tech stack, directory structure
2. **Architecture & API** — Backend modules, API endpoints (with implementation status), frontend components, state management
3. **Development Standards** — Naming (Go + TS), error handling patterns (backend + frontend), git workflow, code quality gates
4. **Testing Strategy** — Frameworks, coverage targets, must-test items, execution commands for both backend and frontend
5. **Development Roadmap** — 4 phases (P0-P3), 12 features with dependency ordering
6. **Security & Environment** — Security rules, env setup, Docker, linting commands, skill routing

## Design Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Structure approach | Concern-separation over module-oriented | Rules don't repeat, AI reads once to get global context |
| Roadmap in CLAUDE.md | Yes, with phases and priorities | AI needs to know what's next and in what order |
| Test framework (frontend) | Vitest + RTL + Playwright | Matches Vite ecosystem, Playwright for E2E |
| Test framework (backend) | Go standard testing | No external dependency needed |
| Coverage targets | Service 80%, Handler 70% | Realistic for current codebase size |
| Security level | Basic | Sufficient for current stage, JWT rules pre-defined for Phase 1 |

## Phases in Roadmap

- **Phase 1 (P0)**: MongoDB, JWT Auth, user data persistence — foundation for everything else
- **Phase 2 (P1)**: ENS, CSV export, gas analytics — data enrichment features
- **Phase 3 (P2)**: Token approvals, contract decode, risk score — advanced analysis
- **Phase 4 (P3)**: Multi-chain, WebSocket, cloud deployment — scaling and infrastructure
