package audit

type Summary struct {
	Total  int
	Topics map[string]int
}

func (s *Service) Count(topic string) (int, error) {
	records, err := s.ByTopic(topic)
	if err != nil {
		return 0, err
	}
	return len(records), nil
}

func (s *Service) Summary() (Summary, error) {
	records, err := s.Query(0)
	if err != nil {
		return Summary{}, err
	}
	topics := map[string]int{}
	for _, rec := range records {
		topics[rec.Topic]++
	}
	return Summary{Total: len(records), Topics: topics}, nil
}
