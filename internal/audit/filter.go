package audit

func (s *Service) Filter(topic string, limit int) ([]Record, error) {
	records, err := s.ByTopic(topic)
	if err != nil {
		return nil, err
	}
	if limit > 0 && len(records) > limit {
		records = records[:limit]
	}
	return records, nil
}
