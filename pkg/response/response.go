package response

import (
	"encoding/json"
	"net/http"
)

type Response struct {
	Status  string      `json:"status"`            // "success" or "error"
	Code    int         `json:"code"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`   // For debugging or specific error codes
}

// JSON sends a JSON response with a specific status code
func JSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

// Success sends a formatted success response
func Success(w http.ResponseWriter, code int, data interface{}) {
	JSON(w, code, Response{
		Status: "success",
		Code:   code,
		Data:   data,
	})
}

// Error sends a formatted error response
func Error(w http.ResponseWriter, code int, message string) {
	JSON(w, code, Response{
		Status:  "error",
		Code:    code,
		Message: message,
	})
}