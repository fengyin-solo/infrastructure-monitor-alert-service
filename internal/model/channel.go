package model

import (
	"strings"
	"time"
)

const (
	ChannelTypeEmail   = "email"
	ChannelTypeWebhook = "webhook"
	ChannelTypeSMS     = "sms"
)

const (
	ChannelStatusEnabled  = "enabled"
	ChannelStatusDisabled = "disabled"
)

type Channel struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Address   string    `json:"address"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

func (c *Channel) Validate() error {
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" {
		return NewValidationError("name", "渠道名称不能为空")
	}
	if c.Type == "" {
		return NewValidationError("type", "渠道类型不能为空")
	}
	if c.Type != ChannelTypeEmail && c.Type != ChannelTypeWebhook && c.Type != ChannelTypeSMS {
		return NewValidationError("type", "渠道类型不合法，支持 email/webhook/sms")
	}
	if c.Address == "" {
		return NewValidationError("address", "地址/配置不能为空")
	}
	if c.Status == "" {
		c.Status = ChannelStatusEnabled
	}
	if c.Status != ChannelStatusEnabled && c.Status != ChannelStatusDisabled {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

type ChannelFilter struct {
	Type   string
	Status string
	Keyword string
}

func (f ChannelFilter) Match(c *Channel) bool {
	if f.Type != "" && c.Type != f.Type {
		return false
	}
	if f.Status != "" && c.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(c.Name), k) {
			return false
		}
	}
	return true
}
