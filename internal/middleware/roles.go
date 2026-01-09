package middleware

import (
	"net/http"

	"starter-kit-restapi-gonethttp-sqlc/internal/database"
	"starter-kit-restapi-gonethttp-sqlc/pkg/response"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// RequireAdmin ensures the authenticated user has the 'admin' role.
func RequireAdmin(q *database.Queries) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userIDStr, ok := r.Context().Value(UserIDKey).(string)
			if !ok {
				response.Error(w, http.StatusUnauthorized, "Unauthorized")
				return
			}

			userID, err := uuid.Parse(userIDStr)
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "Invalid User ID")
				return
			}

			pgID := pgtype.UUID{Bytes: userID, Valid: true}
			role, err := q.GetUserRole(r.Context(), pgID)
			
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "User not found")
				return
			}

			if role != "admin" {
				response.Error(w, http.StatusForbidden, "Forbidden: Admins only")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}