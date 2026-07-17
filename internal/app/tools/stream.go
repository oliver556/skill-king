package tools

import (
	"context"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
	appruntime "github.com/oliver556/skill-king/internal/runtime"
)

type OperationStreamEventType string

const (
	OperationStreamStatus OperationStreamEventType = "status"
	OperationStreamOutput OperationStreamEventType = "output"
)

type OperationStreamEvent struct {
	Type       OperationStreamEventType   `json:"type"`
	Status     domain.ToolOperationStatus `json:"status,omitempty"`
	Stream     appruntime.OutputStream    `json:"stream,omitempty"`
	Data       string                     `json:"data,omitempty"`
	OccurredAt time.Time                  `json:"occurredAt"`
}

func (s *Service) SubscribeOperation(ctx context.Context, operationID string) (<-chan OperationStreamEvent, error) {
	if _, err := s.GetOperation(operationID); err != nil {
		return nil, err
	}
	stream := make(chan OperationStreamEvent, 128)
	s.streamMu.Lock()
	if s.streams[operationID] == nil {
		s.streams[operationID] = map[chan OperationStreamEvent]struct{}{}
	}
	s.streams[operationID][stream] = struct{}{}
	s.streamMu.Unlock()
	go func() {
		<-ctx.Done()
		s.streamMu.Lock()
		if subscribers := s.streams[operationID]; subscribers != nil {
			if _, ok := subscribers[stream]; ok {
				delete(subscribers, stream)
				close(stream)
			}
			if len(subscribers) == 0 {
				delete(s.streams, operationID)
			}
		}
		s.streamMu.Unlock()
	}()
	return stream, nil
}

func (s *Service) publishOperationEvent(operationID string, event OperationStreamEvent) {
	if event.OccurredAt.IsZero() {
		event.OccurredAt = s.now().UTC()
	}
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	for subscriber := range s.streams[operationID] {
		select {
		case subscriber <- event:
		default:
		}
	}
}
