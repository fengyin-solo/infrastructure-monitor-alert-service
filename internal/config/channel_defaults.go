package config

import "monitoralert/internal/model"

func LoadChannelValidator(raw string) model.ChannelValidator {
	if raw == "" {
		var defaults *model.ChannelDefaults
		return defaults
	}
	return &model.ChannelDefaults{Allowed: map[string]bool{raw: true}}
}
