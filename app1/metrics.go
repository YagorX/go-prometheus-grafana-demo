package main

import (
	"github.com/prometheus/client_golang/prometheus"
)

var (
	httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of processed HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	httpRequestDurationSeconds = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path", "status"},
	)

	httpInFlightRequests = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "http_in_flight_requests",
		Help: "Current number of in-flight HTTP requests",
	})

	regCounter = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "business_registration",
		Help: "Client registration events",
	})

	registrationTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "business_registration_total",
			Help: "Total registrations by plan",
		},
		[]string{"plan"},
	)

	loginAttemptsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "business_login_attempts_total",
			Help: "Total login attempts grouped by result",
		},
		[]string{"result"},
	)

	ordersTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "business_orders_total",
			Help: "Total purchase orders grouped by status",
		},
		[]string{"status"},
	)

	orderAmountRub = prometheus.NewHistogram(prometheus.HistogramOpts{
		Name:    "business_order_amount_rub",
		Help:    "Distribution of successful order amount in RUB",
		Buckets: []float64{100, 250, 500, 1000, 2500, 5000, 10000, 25000},
	})

	dependencyLatencySeconds = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "dependency_latency_seconds",
			Help:    "Latency of external dependencies in seconds",
			Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5},
		},
		[]string{"dependency"},
	)

	backgroundQueueSize = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "business_background_queue_size",
		Help: "Current size of simulated background queue",
	})
)

func init() {
	prometheus.MustRegister(
		httpRequestsTotal,
		httpRequestDurationSeconds,
		httpInFlightRequests,
		regCounter,
		registrationTotal,
		loginAttemptsTotal,
		ordersTotal,
		orderAmountRub,
		dependencyLatencySeconds,
		backgroundQueueSize,
	)
}
