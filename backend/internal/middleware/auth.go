package middleware

import (
    "context"
    "net/http"
    "strings"

    "github.com/example/vehiclerbac/internal/auth"
)

type contextKey string

const (
    CtxUserID    contextKey = "user_id"
    CtxUserRole  contextKey = "user_role"
    CtxCompanyID contextKey = "company_id"
)

func JWTAuth(secret string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            header := r.Header.Get("Authorization")
            if header == "" || !strings.HasPrefix(header, "Bearer ") {
                http.Error(w, "missing or invalid Authorization header", http.StatusUnauthorized)
                return
            }
            token := strings.TrimPrefix(header, "Bearer ")
            claims, err := auth.ParseJWT(secret, token)
            if err != nil {
                http.Error(w, "invalid token", http.StatusUnauthorized)
                return
            }
            ctx := context.WithValue(r.Context(), CtxUserID, claims.UserID)
            ctx = context.WithValue(ctx, CtxUserRole, claims.Role)
            if claims.CompanyID != nil {
                ctx = context.WithValue(ctx, CtxCompanyID, *claims.CompanyID)
            }
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}

func RequireRoles(allowed ...string) func(http.Handler) http.Handler {
    set := map[string]struct{}{}
    for _, a := range allowed {
        set[a] = struct{}{}
    }
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            role, _ := r.Context().Value(CtxUserRole).(string)
            if _, ok := set[role]; !ok {
                http.Error(w, "forbidden", http.StatusForbidden)
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}

