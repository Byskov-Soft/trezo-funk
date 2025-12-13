## 1. Implementation

- [x] 1.1 Create BounceManager service with singleton pattern in `internal/server/service/bouncemanager/`
- [x] 1.2 Integrate BounceManager into `internal/server/api/funk.go` (bounce check before execution, update after execution)
- [x] 1.3 Integrate BounceManager into `internal/server/api/auth.go` (bounce check before login/sign-up execution, update after execution)
- [x] 1.4 Integrate BounceManager into `internal/server/api/upload.go` (bounce check before handler execution, update after execution)
- [x] 1.5 Initialize BounceManager singleton in `internal/server/server.go`

