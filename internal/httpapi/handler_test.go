package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"blogtalk/internal/topics"
)

func TestTopicsEndpoints(t *testing.T) {
	persister := &topics.MemoryPersister{}
	handler := NewHandler(topics.NewStore(persister))

	create := httptest.NewRecorder()
	handler.ServeHTTP(create, httptest.NewRequest(http.MethodPost, "/topics", strings.NewReader("Post about AI")))
	if create.Code != http.StatusCreated {
		t.Fatalf("POST /topics status = %d, body = %s", create.Code, create.Body.String())
	}

	var topic topics.Topic
	if err := json.NewDecoder(create.Body).Decode(&topic); err != nil {
		t.Fatalf("decode created topic: %v", err)
	}
	if topic.ID != 1 || topic.Title != "Post about AI" || len(topic.Responses) != 0 {
		t.Fatalf("created topic = %#v", topic)
	}

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/topics/1/responses", strings.NewReader(`{"name":"Ada","response":"First response"}`)))
	if response.Code != http.StatusCreated {
		t.Fatalf("POST /topics/1/responses status = %d, body = %s", response.Code, response.Body.String())
	}

	getOne := httptest.NewRecorder()
	handler.ServeHTTP(getOne, httptest.NewRequest(http.MethodGet, "/topics/1", nil))
	if getOne.Code != http.StatusOK {
		t.Fatalf("GET /topics/1 status = %d, body = %s", getOne.Code, getOne.Body.String())
	}
	if err := json.NewDecoder(getOne.Body).Decode(&topic); err != nil {
		t.Fatalf("decode topic: %v", err)
	}
	if len(topic.Responses) != 1 || topic.Responses[0].Name != "Ada" || topic.Responses[0].Response != "First response" {
		t.Fatalf("topic responses = %#v", topic.Responses)
	}

	list := httptest.NewRecorder()
	handler.ServeHTTP(list, httptest.NewRequest(http.MethodGet, "/topics", nil))
	if list.Code != http.StatusOK {
		t.Fatalf("GET /topics status = %d, body = %s", list.Code, list.Body.String())
	}
	var all []topics.Topic
	if err := json.NewDecoder(list.Body).Decode(&all); err != nil {
		t.Fatalf("decode topic list: %v", err)
	}
	if len(all) != 1 || all[0].ID != 1 {
		t.Fatalf("topics = %#v", all)
	}

	if len(persister.Saved) != 2 {
		t.Fatalf("persisted snapshots = %d; want 2", len(persister.Saved))
	}
}

func TestCreateResponseRequiresJSONBody(t *testing.T) {
	handler := NewHandler(topics.NewStore(nil))

	create := httptest.NewRecorder()
	handler.ServeHTTP(create, httptest.NewRequest(http.MethodPost, "/topics", strings.NewReader("Post about AI")))
	if create.Code != http.StatusCreated {
		t.Fatalf("POST /topics status = %d, body = %s", create.Code, create.Body.String())
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/topics/1/responses", strings.NewReader(`{"name":"Ada"}`)))

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
}

func TestTopicNotFound(t *testing.T) {
	handler := NewHandler(topics.NewStore(nil))

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/topics/99", nil))

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
}
