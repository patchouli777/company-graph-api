package controller

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"
	"tr-api/internal/lib/mw"
	"tr-api/internal/lib/sl"
	"tr-api/pkg/api"
)

var (
	ErrNotAllowed = errors.New("you are not allowed to perform this action")
	ErrIdentity   = errors.New("identity is not confirmed")
	ErrBadRequest = errors.New("bad request")
)

const (
	MsgInternal = "internal error"
	MsgRequest  = "invalid data in the request"
)

func WriteErrors(ctx context.Context, w http.ResponseWriter, status int, errs map[string]error) {
	log := ctx.Value(mw.LogContextKey{}).(*slog.Logger)

	errsStrs := make(map[string]string)
	for k, v := range errs {
		errsStrs[k] = v.Error()
	}

	resp := api.ErrorResponse{
		Success: false,
		Errors:  errsStrs,
	}

	w.WriteHeader(status)
	err := json.NewEncoder(w).Encode(resp)
	if err != nil {
		log.Error("sending response")
	}

	log.Error("error", slog.Any("errors", errs))
}

func WriteError(ctx context.Context, w http.ResponseWriter, er error, status int, msg string) {
	log := ctx.Value(mw.LogContextKey{}).(*slog.Logger)
	start := ctx.Value("request_start").(time.Time)

	errs := make(map[string]string)
	errs["msg"] = msg

	resp := api.ErrorResponse{
		Success: false,
		// TODO: handler-specific errors instead of msgs
		Errors: errs,
	}

	w.WriteHeader(status)
	err := json.NewEncoder(w).Encode(resp)
	if err != nil {
		log.Error("sending response")
	}

	log.Error("error",
		sl.Err(er),
		slog.Int("status_code", status),
		slog.String("done_in", time.Since(start).String()))

}

func WriteResponse(ctx context.Context, w http.ResponseWriter, status int, resp any) {
	log := ctx.Value(mw.LogContextKey{}).(*slog.Logger)
	start := ctx.Value("request_start").(time.Time)

	w.WriteHeader(status)

	if resp != nil {
		err := json.NewEncoder(w).Encode(resp)
		if err != nil {
			log.Error("sending response")
			return
		}
	}

	log.Info("success",
		slog.String("done_in", time.Since(start).String()))
}
