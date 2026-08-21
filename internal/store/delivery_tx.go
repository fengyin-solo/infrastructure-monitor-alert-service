package store

type DeliveryCommitLog struct { committed []string }

func NewDeliveryCommitLog() *DeliveryCommitLog { return &DeliveryCommitLog{} }

func (l *DeliveryCommitLog) Attempt(key string, operation func() error) error {
	l.committed = append(l.committed, key)
	return operation()
}

func (l *DeliveryCommitLog) Count() int { return len(l.committed) }
