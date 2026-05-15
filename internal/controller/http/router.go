package httpapi

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	appmetrics "github.com/papaloopalous/trpo/pkg/metrics"
)

type Dependencies struct {
	Service   bookingUsecase
	Logger    *slog.Logger
	Metrics   *appmetrics.Registry
	StaticDir string
	OpenAPI   string
}

func NewRouter(deps Dependencies) http.Handler {
	router := chi.NewRouter()
	if deps.Logger != nil {
		router.Use(RequestLogger(deps.Logger))
		router.Use(Recoverer(deps.Logger))
	}
	if deps.Metrics != nil {
		router.Use(RequestMetrics(deps.Metrics))
		router.Handle("/metrics", deps.Metrics.Handler())
	}

	handler := NewHandler(deps.Service)
	router.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	router.Route("/api/rooms", func(r chi.Router) {
		r.Get("/", handler.ListRooms)
		r.Post("/", handler.CreateRoom)
	})
	router.Route("/api/bookings", func(r chi.Router) {
		r.Get("/", handler.ListBookings)
		r.Post("/", handler.CreateBooking)
		r.Get("/{id}", handler.GetBooking)
		r.Patch("/{id}/cancel", handler.CancelBooking)
		r.Delete("/{id}", handler.DeleteBooking)
	})
	router.Get("/openapi.yml", openAPIHandler(deps.OpenAPI))
	router.Get("/swagger", swaggerHandler)
	router.Get("/swagger/", swaggerHandler)
	if deps.StaticDir != "" {
		router.Handle("/*", http.FileServer(http.Dir(deps.StaticDir)))
	}
	return router
}

func openAPIHandler(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := os.ReadFile(path)
		if err != nil {
			writeError(w, http.StatusNotFound, "openapi file not found")
			return
		}
		w.Header().Set("Content-Type", "application/yaml")
		_, _ = w.Write(body)
	}
}

func swaggerHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(`<!doctype html>
<html lang="ru">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Swagger</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    SwaggerUIBundle({url: "/openapi.yml", dom_id: "#swagger-ui"});
  </script>
</body>
</html>`))
}
