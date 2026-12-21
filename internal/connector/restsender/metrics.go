package restsender

import "github.com/prometheus/client_golang/prometheus"

func newRequestsCounter(registry prometheus.Registerer) (*prometheus.CounterVec, error) {
	counter := prometheus.NewCounterVec(prometheus.CounterOpts{Name: "bff_addin_requests_total", Help: "Completed addin requests by operation and result."}, []string{"operation", "result"})
	return counter, registry.Register(counter)
}
