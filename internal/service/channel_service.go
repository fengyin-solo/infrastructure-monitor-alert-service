package service

import (
	"sort"
	"time"

	"monitoralert/internal/model"
	"monitoralert/pkg/idgen"
)

func (s *Service) CreateChannel(input model.Channel) (*model.Channel, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	c := &model.Channel{
		ID:        idgen.Hex(),
		Name:      input.Name,
		Type:      input.Type,
		Address:   input.Address,
		Status:    input.Status,
		CreatedAt: time.Now(),
	}
	if err := s.store.CreateChannel(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) GetChannel(id string) (*model.Channel, error) {
	return s.store.GetChannel(id)
}

func (s *Service) ListChannels(filter model.ChannelFilter, page, size int) ([]*model.Channel, int, error) {
	all := s.store.ListChannels()
	matched := make([]*model.Channel, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Channel{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateChannel(id string, input model.Channel) (*model.Channel, error) {
	c, err := s.store.GetChannel(id)
	if err != nil {
		return nil, err
	}
	if input.Name != "" {
		c.Name = input.Name
	}
	if input.Type != "" {
		c.Type = input.Type
	}
	if input.Address != "" {
		c.Address = input.Address
	}
	if input.Status != "" {
		c.Status = input.Status
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateChannel(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) DeleteChannel(id string) error {
	return s.store.DeleteChannel(id)
}
