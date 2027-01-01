package events

// Subscribe is subscribe for tests outside the package: take returns the undelivered topics.
func (h *EventHub) Subscribe(userID uint) (take func() []string, err error) {
	s, _, err := h.subscribe(userID)
	if err != nil {
		return nil, err
	}
	return s.take, nil
}
