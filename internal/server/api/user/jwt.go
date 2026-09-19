package user

import (
	"log"
	"net/http"
	"strings"

	"trezo-funk/internal/config"
	"trezo-funk/internal/server/service/internalkeymanager"
	"trezo-funk/internal/server/service/jwtmanager"
	"trezo-funk/internal/utils"
)

// requireUserJWT validates JWT authentication used by user endpoints such as upload and download.
// When authentication is disabled it returns success with an empty user ID.
func requireUserJWT(w http.ResponseWriter, r *http.Request, cfg *config.Config, jwtMgr *jwtmanager.JWTManager, endpointName string) (userID string, ok bool) {
	if cfg.Auth.DisableAuth {
		return "", true
	}

	if jwtMgr == nil {
		log.Printf("%s endpoint called but JWT manager is not configured", endpointName)
		utils.RespondError(w, http.StatusServiceUnavailable, "JWT authentication is not configured")
		return "", false
	}

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		log.Printf("%s endpoint called without Authorization header", endpointName)
		utils.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return "", false
	}

	if !strings.HasPrefix(authHeader, "Bearer ") {
		log.Printf("%s endpoint called with invalid Authorization header format", endpointName)
		utils.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return "", false
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")
	if !isJWTFormat(token) {
		log.Printf("%s endpoint called with non-JWT token (JWT required)", endpointName)
		utils.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return "", false
	}

	claims, err := jwtMgr.ValidateToken(token)
	if err != nil {
		log.Printf("%s endpoint called with invalid JWT token: %v", endpointName, err)
		utils.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return "", false
	}

	userID = claims.UserID
	if userID == "" {
		log.Printf("%s endpoint called with JWT containing empty user ID", endpointName)
		utils.RespondError(w, http.StatusUnauthorized, "invalid user ID in token")
		return "", false
	}

	return userID, true
}

func requireInternalKey(
	w http.ResponseWriter,
	r *http.Request,
	cfg *config.Config,
	ikm *internalkeymanager.InternalKeyManager,
	endpointName string,
) bool {
	if cfg.Auth.DisableAuth {
		return true
	}
	if ikm == nil {
		log.Printf("%s endpoint called but InternalKeyManager is not available", endpointName)
		utils.RespondError(w, http.StatusInternalServerError, "internal server error")
		return false
	}

	internalKey := r.Header.Get("INTERNAL_KEY")
	if internalKey == "" {
		authHeader := r.Header.Get("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") {
			potentialKey := strings.TrimPrefix(authHeader, "Bearer ")
			if !isJWTFormat(potentialKey) {
				internalKey = potentialKey
			}
		}
	}
	if internalKey == "" {
		log.Printf("%s endpoint called without INTERNAL_KEY", endpointName)
		utils.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return false
	}

	valid, err := ikm.ValidateKey(internalKey)
	if err != nil {
		log.Printf("Error validating internal key: %v", err)
		utils.RespondError(w, http.StatusInternalServerError, "internal server error")
		return false
	}
	if !valid {
		log.Printf("%s endpoint called with invalid internal key", endpointName)
		utils.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return false
	}
	return true
}
