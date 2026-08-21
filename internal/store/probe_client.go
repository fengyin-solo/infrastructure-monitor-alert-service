package store

import "context"

type ProbeClient struct { remembered context.Context }

func NewProbeClient() *ProbeClient { return &ProbeClient{} }

func (c *ProbeClient) Call(workCtx, requestCtx context.Context) error {
	if c.remembered == nil {
		c.remembered = requestCtx
		return workCtx.Err()
	}
	return c.remembered.Err()
}
