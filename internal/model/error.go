package model

import (
	"errors"
	"fmt"
)

type UpstreamStatus struct {
	Code int
}

func (status *UpstreamStatus) Error() string { return fmt.Sprintf("upstream HTTP %d", status.Code) }

var (
	ErrNilURL     = errors.New("URL must not be empty")
	ErrMissingDep = errors.New("missing dependency")
)
