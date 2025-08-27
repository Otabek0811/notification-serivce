package helper

import (
	"GolandProjects/notification/internal/entity"
	"GolandProjects/notification/pkg/logger"
	"database/sql"
	"net/http"
)

const (
	ErrorCodeInvalidURL    = "INVALID_URL"
	ErrorCodeInvalidJSON   = "INVALID_JSON"
	ErrorCodeInternal      = "INTERNAL"
	ErrorCodeUnauthorized  = "UNAUTHORIZED"
	ErrorCodeAlreadyExists = "ALREADY_EXISTS"
	ErrorCodeNotFound      = "NOT_FOUND"
	ErrorCodeInvalidCode   = "INVALID_CODE"
	ErrorCodeBadRequest    = "BAD_REQUEST"
	ErrorCodeForbidden     = "FORBIDDEN"
	ErrorCodeNotApproved   = "NOT_APPROVED"
)

func HandleDBError(log logger.Logger, err error, message string, req interface{}) (e entity.SocketResponse) {
	if err == sql.ErrNoRows {
		log.Error(message+", Not Found", err, req)
		return entity.SocketResponse{
			Error: entity.ErrorModel{
				Code:    ErrorCodeNotFound,
				Message: message,
			},
		}
	} else if err != nil {
		log.Error(message, err, req)
		return entity.SocketResponse{
			StatusCode: http.StatusInternalServerError,
			Error: entity.ErrorModel{
				Code:    ErrorCodeInternal,
				Message: message,
			},
		}

	}
	return
}
func HandleUnmarshallingError(log logger.Logger, err error, message string, req interface{}) entity.SocketResponse {
	log.Error(message+", Bad Request", err, req)
	return entity.SocketResponse{
		StatusCode: http.StatusBadRequest,
		Error: entity.ErrorModel{
			Code:    ErrorCodeBadRequest,
			Message: message,
		},
	}
}
func HandleBadRequest(action, message string, err error) (entity.SocketResponse, bool) {
	if err != nil {
		return entity.SocketResponse{
			StatusCode: http.StatusBadRequest,
			Error: entity.ErrorModel{
				Code:    ErrorCodeBadRequest,
				Message: message,
			},
			Action: action,
		}, true
	}

	return entity.SocketResponse{}, false
}

func HandleInternal(sessionID, message string, err error) (entity.SocketResponse, bool) {
	if err != nil {

		return entity.SocketResponse{
			StatusCode: http.StatusInternalServerError,
			Error: entity.ErrorModel{
				Code:    ErrorCodeInternal,
				Message: message,
			},
		}, true
	}

	return entity.SocketResponse{}, false
}
