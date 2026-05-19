package topics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sync"
)

var ErrNotFound = errors.New("topic not found")

type Topic struct {
	ID        int        `json:"id"`
	Title     string     `json:"title"`
	Responses []Response `json:"responses"`
}

type Response struct {
	Name     string `json:"name"`
	Response string `json:"response"`
}

type Persister interface {
	Save(ctx context.Context, topics []Topic) error
}

type Store struct {
	mu        sync.Mutex
	topics    []Topic
	nextID    int
	persister Persister
}

func NewStore(persister Persister) *Store {
	return &Store{
		nextID:    1,
		persister: persister,
	}
}

func (s *Store) All() []Topic {
	s.mu.Lock()
	defer s.mu.Unlock()

	return cloneTopics(s.topics)
}

func (s *Store) Get(id int) (Topic, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, topic := range s.topics {
		if topic.ID == id {
			return cloneTopic(topic), true
		}
	}
	return Topic{}, false
}

func (s *Store) Create(ctx context.Context, title string) (Topic, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	topic := Topic{
		ID:        s.nextID,
		Title:     title,
		Responses: []Response{},
	}
	next := append(cloneTopics(s.topics), topic)
	if err := s.saveLocked(ctx, next); err != nil {
		return Topic{}, err
	}

	s.topics = next
	s.nextID++
	return cloneTopic(topic), nil
}

func (s *Store) AddResponse(ctx context.Context, id int, response Response) (Topic, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	next := cloneTopics(s.topics)
	for i := range next {
		if next[i].ID == id {
			next[i].Responses = append(next[i].Responses, response)
			if err := s.saveLocked(ctx, next); err != nil {
				return Topic{}, err
			}

			s.topics = next
			return cloneTopic(next[i]), nil
		}
	}

	return Topic{}, ErrNotFound
}

func (s *Store) saveLocked(ctx context.Context, topics []Topic) error {
	if s.persister == nil {
		return nil
	}
	return s.persister.Save(ctx, topics)
}

func Marshal(topics []Topic) (string, error) {
	data, err := json.MarshalIndent(topics, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal topics: %w", err)
	}
	return string(data), nil
}

func cloneTopics(in []Topic) []Topic {
	return slices.Collect(func(yield func(Topic) bool) {
		for _, topic := range in {
			if !yield(cloneTopic(topic)) {
				return
			}
		}
	})
}

func cloneTopic(topic Topic) Topic {
	topic.Responses = slices.Clone(topic.Responses)
	return topic
}
