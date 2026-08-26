package state

import "dredgeship/internal/event"

func (s *Service) Counters() map[string]int {
	topics := []string{
		event.TopicLowered,
		event.TopicLifted,
		event.TopicLineStarted,
		event.TopicPumpStarted,
		event.TopicPumpStopped,
		event.TopicPumpPersisted,
		event.TopicJetOpened,
		event.TopicGateOpened,
		event.TopicSeaOpened,
		event.TopicOverflowClosed,
		event.TopicLineDone,
		event.TopicBaselineSet,
		event.TopicCurveSet,
		event.TopicMapRebuilt,
		event.TopicDischargeLock,
		event.TopicDischargeFree,
		event.TopicAlarmCleared,
		event.TopicSnapshot,
	}
	out := map[string]int{}
	for _, topic := range topics {
		out[topic] = s.bus.Count(topic)
	}
	return out
}
