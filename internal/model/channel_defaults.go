package model

import "errors"

var ErrChannelRejected = errors.New("通知渠道未启用")

type ChannelValidator interface {
	ValidateChannel(string) error
}

type ChannelDefaults struct {
	Allowed map[string]bool
}

func (d *ChannelDefaults) ValidateChannel(channel string) error {
	if d == nil {
		return nil
	}
	if !d.Allowed[channel] {
		return ErrChannelRejected
	}
	return nil
}
