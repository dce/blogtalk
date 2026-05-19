package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"blogtalk/internal/topics"
)

type Handler struct {
	store *topics.Store
}

func NewHandler(store *topics.Store) http.Handler {
	h := &Handler{store: store}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /topics", h.listTopics)
	mux.HandleFunc("POST /topics", h.createTopic)
	mux.HandleFunc("GET /topics/{id}", h.getTopic)
	mux.HandleFunc("POST /topics/{id}/responses", h.createResponse)
	return mux
}

func (h *Handler) listTopics(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.store.All())
}

func (h *Handler) createTopic(w http.ResponseWriter, r *http.Request) {
	title, ok := readPlainBody(w, r)
	if !ok {
		return
	}

	topic, err := h.store.Create(r.Context(), title)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, topic)
}

func (h *Handler) getTopic(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r)
	if !ok {
		return
	}

	topic, found := h.store.Get(id)
	if !found {
		writeError(w, http.StatusNotFound, "topic not found")
		return
	}
	writeJSON(w, http.StatusOK, topic)
}

func (h *Handler) createResponse(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r)
	if !ok {
		return
	}

	response, ok := readResponseBody(w, r)
	if !ok {
		return
	}

	topic, err := h.store.AddResponse(r.Context(), id, response)
	if errors.Is(err, topics.ErrNotFound) {
		writeError(w, http.StatusNotFound, "topic not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, topic)
}

func readID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "invalid topic id")
		return 0, false
	}
	return id, true
}

func readPlainBody(w http.ResponseWriter, r *http.Request) (string, bool) {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "could not read request body")
		return "", false
	}

	value := strings.TrimSpace(string(data))
	if value == "" {
		writeError(w, http.StatusBadRequest, "request body is required")
		return "", false
	}
	return value, true
}

func readResponseBody(w http.ResponseWriter, r *http.Request) (topics.Response, bool) {
	var response topics.Response
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&response); err != nil {
		writeError(w, http.StatusBadRequest, "request body must be JSON with name and response")
		return topics.Response{}, false
	}

	response.Name = strings.TrimSpace(response.Name)
	response.Response = strings.TrimSpace(response.Response)
	if response.Name == "" || response.Response == "" {
		writeError(w, http.StatusBadRequest, "name and response are required")
		return topics.Response{}, false
	}

	return response, true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
