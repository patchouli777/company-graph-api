package mw

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/google/uuid"
)

type LogContextKey struct{}
type RequestIDContextKey struct{}

func ReqIdFromContext(ctx context.Context) (string, bool) {
	id := ctx.Value(RequestIDContextKey{})
	idStr, ok := id.(string)
	return idStr, ok
}

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("tc-Request-ID")
		if id == "" {
			id = uuid.New().String()
			r.Header.Set("tc-Request-ID", id)
		}

		ctx := context.WithValue(r.Context(), RequestIDContextKey{}, id)
		r = r.WithContext(ctx)

		next.ServeHTTP(w, r)
	})
}

func Logging(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			start := time.Now()
			ctx := req.Context()
			id, _ := ReqIdFromContext(ctx)

			reqLog := log.With(slog.String("method", req.Method),
				slog.String("uri", req.RequestURI),
				slog.String("request_id", id))

			ctx = context.WithValue(ctx, LogContextKey{}, reqLog)
			ctx = context.WithValue(ctx, "request_start", start)

			next.ServeHTTP(w, req.WithContext(ctx))
		})
	}
}

func JSONResponse(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-type", "application/json")

		next.ServeHTTP(w, req)
	})
}

// func Timer(next http.Handler) http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
// 		start := time.Now()
// 		ctx := req.Context()

// 		next.ServeHTTP(w, req)

// 		end := time.Now()
// 	})
// }

func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if req.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, req)
	})
}

func PanicRecovery(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rcv := recover(); rcv != nil {
					log.Error("recover after panic: %v\n. stack trace:\n%s", rcv, debug.Stack())
					fmt.Println("----------------------------")
					debug.PrintStack()
					fmt.Println("----------------------------")
					w.Header().Set("Connection", "close")
					http.Error(w, "Internal Server Error", http.StatusInternalServerError)
					// w.WriteHeader(http.StatusInternalServerError)
					// json.NewEncoder(w).Encode(handler.ErrorResponse{Success: false, Errors: map[string]string{"unknown": "internal error"}})
					return
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
