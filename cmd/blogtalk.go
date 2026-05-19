package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"blogtalk/internal/gist"
	"blogtalk/internal/httpapi"
	"blogtalk/internal/topics"

	"github.com/joho/godotenv"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("load .env: %w", err)
	}

	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		return fmt.Errorf("GITHUB_TOKEN is required; create a GitHub token with gist scope and export it before starting blogtalk")
	}

	addr := envString("BLOGTALK_ADDR", ":8080")
	public, err := envBool("GIST_PUBLIC", false)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client := gist.NewClient(gist.Config{
		Token:      token,
		APIURL:     envString("GITHUB_API_URL", "https://api.github.com"),
		HTTPClient: http.DefaultClient,
	})

	filename := fmt.Sprintf("blogtalk-%s.json", time.Now().UTC().Format("20060102T150405Z"))
	created, err := client.Create(ctx, filename, "[]", public)
	if err != nil {
		return fmt.Errorf("create gist: %w", err)
	}

	fmt.Printf("Blogtalk gist: %s\n", created.HTMLURL)

	store := topics.NewStore(client.FilePersister(created.ID, filename))
	server := &http.Server{
		Addr:    addr,
		Handler: httpapi.NewHandler(store),
	}

	fmt.Printf("Listening on %s\n", addr)
	return server.ListenAndServe()
}

func envString(name, fallback string) string {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	return value
}

func envBool(name string, fallback bool) (bool, error) {
	value := os.Getenv(name)
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s must be a boolean", name)
	}
	return parsed, nil
}
