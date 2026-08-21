package store

import (
	"sync"

	"monitoralert/internal/model"
)

type MemoryStore struct {
	mu            sync.RWMutex
	metrics       map[string]*model.Metric
	samples       map[string]*model.Sample
	alertRules    map[string]*model.AlertRule
	alerts        map[string]*model.Alert
	channels      map[string]*model.Channel
	notifications map[string]*model.Notification
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		metrics:       make(map[string]*model.Metric),
		samples:       make(map[string]*model.Sample),
		alertRules:    make(map[string]*model.AlertRule),
		alerts:        make(map[string]*model.Alert),
		channels:      make(map[string]*model.Channel),
		notifications: make(map[string]*model.Notification),
	}
}

var _ Store = (*MemoryStore)(nil)
