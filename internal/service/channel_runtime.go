package service

import "monitoralert/internal/model"

type ChannelRuntime struct {
	validator model.ChannelValidator
	seen map[string]bool
}

func NewChannelRuntime(validator model.ChannelValidator) *ChannelRuntime {
	runtime := &ChannelRuntime{}
	if validator != nil {
		runtime.validator = validator
	}
	return runtime
}

func (r *ChannelRuntime) Check(channel string) error {
	if r.validator != nil {
		if err := r.validator.ValidateChannel(channel); err != nil {
			return err
		}
	}
	r.seen[channel] = true
	return nil
}

func (r *ChannelRuntime) Seen(channel string) bool { return r.seen[channel] }
