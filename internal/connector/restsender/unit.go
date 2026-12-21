package restsender

import (
	"bff/pkg/restclient"
	"fmt"

	"bff/internal/model"
	"github.com/prometheus/client_golang/prometheus"
)

type Sender struct {
	client   restclient.Doer
	requests *prometheus.CounterVec
}

var _ ISender = (*Sender)(nil)

func New(client restclient.Doer, registry prometheus.Registerer) (*Sender, error) {
	if client == nil || registry == nil {
		return nil, fmt.Errorf("%w: missing client or metrics registry", model.ErrMissingDep)
	}
	requests, err := newRequestsCounter(registry)
	if err != nil {
		return nil, err
	}
	return &Sender{client: client, requests: requests}, nil
}

func MustNew(client restclient.Doer, registry prometheus.Registerer) *Sender {
	sender, err := New(client, registry)
	if err != nil {
		panic(err)
	}
	return sender
}
