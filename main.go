package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Response struct {
	Error string `json:"error,omitempty"`
	Data  any    `json:"data,omitempty"`
}

func sendJSON(w http.ResponseWriter, resp Response, status int) {
	data, err := json.Marshal(resp)
	if err != nil {
		slog.Error("error mashaal", "error", err)
		sendJSON(w, Response{Error: "something went wrong"}, http.StatusInternalServerError)
		return
	}
	w.WriteHeader(status)
	if _, err := w.Write(data); err != nil {
		slog.Error("error write json", "error", err)
		return
	}
}

type User struct {
	Username string
	ID       int64 `json:"id,string"`
	Role     string
	Password string `json:"-"`
}

func main() {
	l := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	slog.SetDefault(l)
	slog.Info("start server")
	r := chi.NewMux()

	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	db := map[int64]User{
		1: {
			Username: "admin",
			ID:       1,
			Role:     "admin",
			Password: "admin",
		},
	}
	r.Group(func(r chi.Router) {
		r.Use(jsonMiddleware)
		r.Get("/users/{id:[0-9]+}", handleGetUsers(db))
		r.Post("/users", handlePostUser(db))

	})

	r.Get("/hours", func(w http.ResponseWriter, r *http.Request) {
		now := time.Now()
		fmt.Fprint(w, now)
	})
	r.Route("/api", func(r chi.Router) {
		r.Route("/v1", func(r chi.Router) {
			r.Get("/users", func(w http.ResponseWriter, r *http.Request) {

			})
		})
		r.Route("/v2", func(r chi.Router) {
			r.Get("/users", func(w http.ResponseWriter, r *http.Request) {

			})
		})

		r.With(middleware.RealIP).
			Get("/", func(w http.ResponseWriter, r *http.Request) {

			})
		r.Group(func(r chi.Router) {
			r.Use(middleware.BasicAuth("", map[string]string{
				"admin": "admin",
			}))
			r.Get("/healthcheck", func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, "ok")
			})
		})
	})

	if err := http.ListenAndServe(":8080", r); err != nil {
		panic(err)
	}
}

func jsonMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		next.ServeHTTP(w, r)
	})
}

func handleGetUsers(db map[int64]User) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, _ := strconv.ParseInt(idStr, 10, 64)

		user, ok := db[id]
		if !ok {
			sendJSON(w, Response{Error: "user not found"}, http.StatusNotFound)
			return
		}
		sendJSON(w, Response{Data: user}, http.StatusOK)
	}
}
func handlePostUser(db map[int64]User) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1000)
		data, err := io.ReadAll(r.Body)
		if err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				sendJSON(w, Response{Error: "request too large"}, http.StatusRequestEntityTooLarge)
				return
			}
			slog.Error("error read body", "error", err)
			sendJSON(w, Response{Error: "deu ruim"}, http.StatusInternalServerError)
			return
		}

		var user User
		if err := json.Unmarshal(data, &user); err != nil {
			sendJSON(w, Response{Error: "invalid request"}, http.StatusUnprocessableEntity)
			return
		}
		db[user.ID] = user

		w.WriteHeader(http.StatusCreated)

	}
}
