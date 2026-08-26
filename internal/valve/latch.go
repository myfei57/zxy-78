package valve

import (
	"dredgeship/internal/event"
)

type DischargeLock interface {
	LockDischarge() error
	ReleaseLatch() error
}

func (s *Service) SetAlarm(lock DischargeLock) error {
	s.mu.Lock()
	s.alarm = true
	s.mu.Unlock()
	return lock.LockDischarge()
}

func (s *Service) AlarmClear(hp DischargeLock) error {
	s.mu.Lock()
	s.alarm = false
	s.mu.Unlock()
	if err := hp.ReleaseLatch(); err != nil {
		return err
	}
	return s.bus.Publish(event.TopicAlarmCleared, true)
}
