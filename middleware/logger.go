package middleware

import (
    "context"
    "log"
    "net/http"
)

// Logger is a simple HTTP middleware that logs the request method and URL once.
func Logger(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Log only once per request
        log.Printf("%s %s", r.Method, r.URL.Path)
        // Use a context that cancels when the request is done
        ctx, cancel := context.WithCancel(r.Context())
        defer cancel()
        r = r.WithContext(ctx)
        next.ServeHTTP(w, r)
    })
}
