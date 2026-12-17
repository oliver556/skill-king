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

const maxActiveStreamEvents = 128

func (s *Service) SubscribeOperation(ctx context.Context, operationID string) (<-chan OperationStreamEvent, error) {
	op, err := s.GetOperation(operationID)
	if err != nil {
		return nil, err
	}
	stream := make(chan OperationStreamEvent, 256)
	s.streamMu.Lock()
	if op.Status.Active() {
		for _, event := range s.activeStreams[operationID] {
			select {
			case stream <- event:
			default:
			}
		}
	}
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
	if event.Type == OperationStreamStatus && !event.Status.Active() {
		delete(s.activeStreams, operationID)
	} else {
		buf := append(s.activeStreams[operationID], event)
		if len(buf) > maxActiveStreamEvents {
			buf = buf[len(buf)-maxActiveStreamEvents:]
		}
		s.activeStreams[operationID] = buf
	}
	for subscriber := range s.streams[operationID] {
		select {
		case subscriber <- event:
		default:
		}
	}
}
