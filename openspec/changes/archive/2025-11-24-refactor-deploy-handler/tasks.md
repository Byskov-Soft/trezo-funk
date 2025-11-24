## 1. Implementation

- [x] 1.1 Create deployment service component structure (`internal/server/deployer/deployer.go` or similar)
- [x] 1.2 Implement multipart form parsing logic in service (extract from handler)
- [x] 1.3 Implement request validation logic in service (extract from handler)
- [x] 1.4 Implement database upsert logic in service (extract from handler)
- [x] 1.5 Implement domain result objects in service (structured data for handler)
- [x] 1.6 Refactor `Deploy` handler to use deployment service component
- [x] 1.7 Update handler to focus on HTTP concerns only (request/response)
- [x] 1.8 Ensure error handling is properly delegated from service to handler

## 2. Validation

- [x] 2.1 Verify all existing deployment scenarios work identically
- [x] 2.2 Manually test refactored endpoint to ensure no regressions
- [x] 2.3 Test all error scenarios (validation, database, file parsing)
- [x] 2.4 Validate OpenSpec proposal with `openspec validate refactor-deploy-handler --strict`
