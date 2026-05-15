package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Registry struct {
	registry        *prometheus.Registry
	requestsTotal   *prometheus.CounterVec
	requestDuration *prometheus.HistogramVec
	roomsCreated    prometheus.Counter
	bookingsCreated prometheus.Counter
}

func NewRegistry() *Registry {
	registry := prometheus.NewRegistry()
	requestsTotal := prometheus.NewCounterVec(
		prometheus.CounterOpts{Name: "http_requests_total", Help: "Total HTTP requests"},
		[]string{"method", "route", "status"},
	)
	requestDuration := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{Name: "http_request_duration_seconds", Help: "HTTP request duration", Buckets: prometheus.DefBuckets},
		[]string{"method", "route"},
	)
	roomsCreated := prometheus.NewCounter(prometheus.CounterOpts{Name: "rooms_created_total", Help: "Created rooms"})
	bookingsCreated := prometheus.NewCounter(prometheus.CounterOpts{Name: "bookings_created_total", Help: "Created bookings"})

	registry.MustRegister(requestsTotal, requestDuration, roomsCreated, bookingsCreated)
	return &Registry{
		registry:        registry,
		requestsTotal:   requestsTotal,
		requestDuration: requestDuration,
		roomsCreated:    roomsCreated,
		bookingsCreated: bookingsCreated,
	}
}

func (r *Registry) Handler() http.Handler {
	return promhttp.HandlerFor(r.registry, promhttp.HandlerOpts{})
}

func (r *Registry) ObserveRequest(method string, route string, status int, duration time.Duration) {
	r.requestsTotal.WithLabelValues(method, route, strconv.Itoa(status)).Inc()
	r.requestDuration.WithLabelValues(method, route).Observe(duration.Seconds())
}

func (r *Registry) IncRooms() {
	r.roomsCreated.Inc()
}

func (r *Registry) IncBookings() {
	r.bookingsCreated.Inc()
}
