package model

import "errors"

var ErrTargetDelivery = errors.New("通知目标发送失败")

type BatchTarget struct {
	Name string
	Fail bool
}
