package stat

import (
	"demo1/pkg/event"
	"fmt"
)

type StatServiceDeps struct {
	*event.EventBus
	*StatRepository
}

type StatService struct {
	*event.EventBus
	*StatRepository
}

func NewStatService(deps *StatServiceDeps) *StatService {
	return &StatService{deps.EventBus, deps.StatRepository}
}

func (s *StatService) AddClick() {
	for msg := range s.EventBus.Subscribe() {
		if msg.Type == event.LinkVisitedEvent {
			data, ok := msg.Data.(uint)
			if !ok {
				fmt.Println("incorrect LinkVisitedEvent Data: ", msg)
				continue
			}
			fmt.Println(data)
			s.StatRepository.AddClick(data)
		}
	}
}
