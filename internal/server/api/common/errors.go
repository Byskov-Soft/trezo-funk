package common

import (
	"log"
	"net/http"

	"trezo-funk/internal/server/service/deleter"
	"trezo-funk/internal/server/service/deployer"
	"trezo-funk/internal/server/service/processmanager"
	"trezo-funk/internal/utils"
)

// HandleDeploymentError maps deployment service errors to HTTP responses.
func HandleDeploymentError(w http.ResponseWriter, err *deployer.DeploymentError) {
	var statusCode int
	switch err.Type {
	case deployer.ErrorTypeParse, deployer.ErrorTypeValidation:
		statusCode = http.StatusBadRequest
	case deployer.ErrorTypeDatabase:
		statusCode = http.StatusInternalServerError
		log.Printf("Deployment database error: %v", err)
	case deployer.ErrorTypeProcess:
		statusCode = http.StatusInternalServerError
		log.Printf("Deployment process error: %v", err)
	default:
		statusCode = http.StatusInternalServerError
		log.Printf("Unknown deployment error: %v", err)
	}

	utils.RespondError(w, statusCode, err.Message)
}

// HandleDeletionError maps deletion service errors to HTTP responses.
func HandleDeletionError(w http.ResponseWriter, err *deleter.DeletionError) {
	var statusCode int
	switch err.Type {
	case "Database":
		statusCode = http.StatusInternalServerError
		log.Printf("Deletion database error: %v", err)
	default:
		statusCode = http.StatusInternalServerError
		log.Printf("Unknown deletion error: %v", err)
	}

	utils.RespondError(w, statusCode, err.Message)
}

// HandleProcessManagementError maps process management errors to HTTP responses.
func HandleProcessManagementError(w http.ResponseWriter, err error) {
	if pmErr, ok := err.(*processmanager.ProcessManagementError); ok {
		var statusCode int
		switch pmErr.Type {
		case "NotFound":
			statusCode = http.StatusNotFound
		case "InvalidOperation":
			statusCode = http.StatusBadRequest
		case "Database", "Process":
			statusCode = http.StatusInternalServerError
			log.Printf("Process management error: %v", pmErr)
		default:
			statusCode = http.StatusInternalServerError
			log.Printf("Unknown process management error: %v", pmErr)
		}
		utils.RespondError(w, statusCode, pmErr.Message)
	} else {
		log.Printf("Unexpected process management error: %v", err)
		utils.RespondError(w, http.StatusInternalServerError, "internal server error")
	}
}

