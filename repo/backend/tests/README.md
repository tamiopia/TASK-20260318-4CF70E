# Backend tests

Current unit tests cover Phase 1-5 core logic:

- `internal/auth/service_test.go`
  - menu derivation from permissions (`BuildMenus`)
- `internal/recruitment/scoring_test.go`
  - deterministic matching score behavior
  - case-insensitive skill matching
  - score clamping boundaries
- `internal/recruitment/parser_test.go`
  - resume text extraction heuristics for email, phone, name, and skill detection

Run backend tests:

```bash
cd repo/backend
go test ./...
```

Run Phase 1-5 critical coverage gate:

```bash
sh ./scripts/coverage_gate_phase1_5.sh
```
