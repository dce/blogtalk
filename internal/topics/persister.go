package topics

import "context"

type MemoryPersister struct {
	Saved [][]Topic
	Err   error
}

func (p *MemoryPersister) Save(_ context.Context, topics []Topic) error {
	if p.Err != nil {
		return p.Err
	}
	p.Saved = append(p.Saved, cloneTopics(topics))
	return nil
}
