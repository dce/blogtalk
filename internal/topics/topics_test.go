package topics

import (
	"context"
	"errors"
	"testing"
)

func TestStoreCreatesSequentialTopicsAndPersists(t *testing.T) {
	persister := &MemoryPersister{}
	store := NewStore(persister)

	first, err := store.Create(context.Background(), "Post about AI")
	if err != nil {
		t.Fatalf("Create first topic: %v", err)
	}
	second, err := store.Create(context.Background(), "Post about Go")
	if err != nil {
		t.Fatalf("Create second topic: %v", err)
	}

	if first.ID != 1 || second.ID != 2 {
		t.Fatalf("topic IDs = %d, %d; want 1, 2", first.ID, second.ID)
	}
	if len(persister.Saved) != 2 {
		t.Fatalf("saved snapshots = %d; want 2", len(persister.Saved))
	}
	if got := persister.Saved[1][1].Title; got != "Post about Go" {
		t.Fatalf("persisted second title = %q", got)
	}
}

func TestStoreAppendsResponseAndPersists(t *testing.T) {
	persister := &MemoryPersister{}
	store := NewStore(persister)
	topic, err := store.Create(context.Background(), "Post about AI")
	if err != nil {
		t.Fatalf("Create topic: %v", err)
	}

	updated, err := store.AddResponse(context.Background(), topic.ID, Response{
		Name:     "Ada",
		Response: "Interesting post",
	})
	if err != nil {
		t.Fatalf("AddResponse: %v", err)
	}

	if len(updated.Responses) != 1 || updated.Responses[0].Name != "Ada" || updated.Responses[0].Response != "Interesting post" {
		t.Fatalf("responses = %#v", updated.Responses)
	}
	if got := persister.Saved[len(persister.Saved)-1][0].Responses[0].Response; got != "Interesting post" {
		t.Fatalf("persisted response = %q", got)
	}
}

func TestStoreDoesNotMutateWhenPersistenceFails(t *testing.T) {
	persistErr := errors.New("nope")
	store := NewStore(&MemoryPersister{Err: persistErr})

	_, err := store.Create(context.Background(), "Post about AI")
	if !errors.Is(err, persistErr) {
		t.Fatalf("Create err = %v; want %v", err, persistErr)
	}
	if got := store.All(); len(got) != 0 {
		t.Fatalf("topics after failed create = %#v; want none", got)
	}
}
