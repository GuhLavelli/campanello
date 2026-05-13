package auth

import (
	"net/http"
	"strings"

	"github.com/GuhLavelli/campanello/internal/httpx"
)

func Middleware(secret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			raw, ok := strings.CutPrefix(header, "Bearer ")
			if !ok || strings.TrimSpace(raw) == "" {
				httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "token ausente")
				return
			}

			claims, err := ParseToken(secret, raw)
			if err != nil {
				httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "token inválido ou expirado")
				return
			}

			userID, err := claims.UserID()
			if err != nil {
				httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "claim sub inválida")
				return
			}

			ctx := withUser(r.Context(), AuthenticatedUser{ID: userID, Email: claims.Email})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
