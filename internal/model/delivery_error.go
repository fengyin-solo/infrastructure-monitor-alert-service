package model

import "errors"

var ErrDeliveryRejected = errors.New("通知目标拒绝")
var ErrDeliveryTemporary = errors.New("通知目标暂时不可用")

func NormalizeDeliveryError(err error) error {
	if err == nil { return nil }
	return errors.New("delivery failed")
}

func DeliveryRetryable(err error) bool { return err != nil }
