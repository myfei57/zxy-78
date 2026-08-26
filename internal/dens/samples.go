package dens

import (
	"time"

	"dredgeship/internal/store"
)

type Sample struct {
	Reading float64
	AtNanos int64
}

func (s *Service) AddSample(reading float64) error {
	samples := s.Samples()
	samples = append(samples, Sample{Reading: reading, AtNanos: time.Now().UnixNano()})
	if len(samples) > 50 {
		samples = samples[len(samples)-50:]
	}
	return s.st.Put(store.KeyDensSamples, samples)
}

func (s *Service) Samples() []Sample {
	var samples []Sample
	if ok, err := s.st.Get(store.KeyDensSamples, &samples); err != nil || !ok {
		return []Sample{}
	}
	return samples
}

func (s *Service) SampleAverage() float64 {
	samples := s.Samples()
	if len(samples) == 0 {
		return 0
	}
	total := 0.0
	for _, sample := range samples {
		total += sample.Reading
	}
	return total / float64(len(samples))
}
