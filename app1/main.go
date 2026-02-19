package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.statusCode = code
	r.ResponseWriter.WriteHeader(code)
}

func instrument(path string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		httpInFlightRequests.Inc()
		defer httpInFlightRequests.Dec()

		recorder := &statusRecorder{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}
		next(recorder, r)

		status := strconv.Itoa(recorder.statusCode)
		httpRequestsTotal.WithLabelValues(r.Method, path, status).Inc()
		httpRequestDurationSeconds.WithLabelValues(r.Method, path, status).
			Observe(time.Since(start).Seconds())
	}
}

func parseIntParam(raw string, fallback int) int {
	if raw == "" {
		return fallback
	}

	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}

func parseFloatParam(raw string, fallback float64) float64 {
	if raw == "" {
		return fallback
	}

	value, err := strconv.ParseFloat(raw, 64)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func simulateDependency(name string, minMs, maxMs int) {
	if minMs > maxMs {
		minMs, maxMs = maxMs, minMs
	}
	delayMs := minMs + rand.Intn(maxMs-minMs+1)

	start := time.Now()
	time.Sleep(time.Duration(delayMs) * time.Millisecond)
	dependencyLatencySeconds.WithLabelValues(name).
		Observe(time.Since(start).Seconds())
}

func rootHandler(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("available endpoints: /health, /register, /login, /purchase, /work"))
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	plan := r.URL.Query().Get("plan")
	if plan == "" {
		plan = "free"
	}

	simulateDependency("postgres", 20, 120)
	if rand.Intn(100) < 8 {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("registration temporary unavailable"))
		return
	}

	regCounter.Inc()
	registrationTotal.WithLabelValues(plan).Inc()

	w.WriteHeader(http.StatusCreated)
	_, _ = w.Write([]byte("user registered"))
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	simulateDependency("redis", 5, 40)
	simulateDependency("postgres", 15, 80)

	if r.URL.Query().Get("fail") == "1" || rand.Intn(100) < 15 {
		loginAttemptsTotal.WithLabelValues("fail").Inc()
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte("login failed"))
		return
	}

	loginAttemptsTotal.WithLabelValues("success").Inc()
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("login success"))
}

func purchaseHandler(w http.ResponseWriter, r *http.Request) {
	amount := parseFloatParam(r.URL.Query().Get("amount"), 1500+rand.Float64()*4000)

	simulateDependency("payment_gateway", 80, 350)
	if rand.Intn(100) < 12 {
		ordersTotal.WithLabelValues("failed").Inc()
		w.WriteHeader(http.StatusPaymentRequired)
		_, _ = w.Write([]byte("payment failed"))
		return
	}

	ordersTotal.WithLabelValues("success").Inc()
	orderAmountRub.Observe(amount)
	backgroundQueueSize.Set(float64(5 + rand.Intn(100)))

	w.WriteHeader(http.StatusAccepted)
	_, _ = w.Write([]byte(fmt.Sprintf("order accepted for %.2f RUB", amount)))
}

func workHandler(w http.ResponseWriter, r *http.Request) {
	ms := parseIntParam(r.URL.Query().Get("ms"), 100+rand.Intn(700))
	if ms < 0 {
		ms = 0
	}

	time.Sleep(time.Duration(ms) * time.Millisecond)
	backgroundQueueSize.Set(float64(rand.Intn(150)))

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(fmt.Sprintf("work completed in %d ms", ms)))
}

func main() {
	rand.Seed(time.Now().UnixNano())

	go func() {
		if err := http.ListenAndServe(":9091", promhttp.Handler()); err != nil {
			log.Panicf("error while serving metrics: %s", err)
		}
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("/", instrument("/", rootHandler))
	mux.HandleFunc("/health", instrument("/health", healthHandler))
	mux.HandleFunc("/register", instrument("/register", registerHandler))
	mux.HandleFunc("/login", instrument("/login", loginHandler))
	mux.HandleFunc("/purchase", instrument("/purchase", purchaseHandler))
	mux.HandleFunc("/work", instrument("/work", workHandler))

	if err := http.ListenAndServe(":9092", mux); err != nil {
		log.Panicf("error while serving: %s", err)
	}
}
