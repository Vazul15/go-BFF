package restsender

import "context"

type ISender interface {
	Send(context.Context, Request, any) error
}

var _ ISender = (*Sender)(nil)
