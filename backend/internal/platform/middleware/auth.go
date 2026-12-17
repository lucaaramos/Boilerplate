package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"

	"github.com/lucaaramos/boilerplate/backend/internal/platform/response"
)

type accessClaims struct {
	TokenType string `json:"type"`
	jwt.RegisteredClaims
}

// AuthJWT validates the Bearer access token in the Authorization header
// and injects the authenticated user_id into the request context.
func AuthJWT(accessSecret string) func(http.Handler) http.Handler {
	secret := []byte(accessSecret)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
			if authHeader == "" {
				response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "missing authorization header")
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
				response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid authorization header format")
				return
			}

			tokenStr := strings.TrimSpace(parts[1])
			claims := &accessClaims{}

			token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, errors.New("unexpected signing method")
				}
				return secret, nil
			})
			if err != nil || !token.Valid || claims.TokenType != "access" || claims.Subject == "" {
				response.Error(w, http.StatusUnauthorized, "INVALID_TOKEN", "invalid or expired access token")
				return
			}

			ctx := WithUserID(r.Context(), claims.Subject)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
