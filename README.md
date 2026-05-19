# Blogtalk

Blogtalk is a small Go API for collecting discussion topics and responses around blogging. On startup, the app creates a GitHub Gist named `blogtalk-{timestamp}.json`, initializes it with `[]`, prints the Gist URL, and stores topic data there as JSON.

Base URL for the hosted API:

```text
https://oversteadfast-andrew-homelessly.ngrok-free.dev/
```

## Configuration

Create a `.env` file for local development:

```sh
GITHUB_TOKEN=github_pat_...
BLOGTALK_ADDR=:8080
GIST_PUBLIC=false
```

Environment variables:

- `GITHUB_TOKEN`: Required. GitHub token with `gist` scope.
- `BLOGTALK_ADDR`: Optional. Server bind address. Defaults to `:8080`.
- `GIST_PUBLIC`: Optional. Whether to create a public gist. Defaults to `false`.
- `GITHUB_API_URL`: Optional. GitHub API base URL. Defaults to `https://api.github.com`.

## Run Locally

```sh
make build
./bin/blogtalk
```

## API

### Create Topic

Creates a topic. The request body is plain text and becomes the topic title.

```sh
curl -X POST \
  https://oversteadfast-andrew-homelessly.ngrok-free.dev/topics \
  --data 'Post about AI'
```

Response:

```json
{
  "id": 1,
  "title": "Post about AI",
  "responses": []
}
```

### List Topics

Returns all topics.

```sh
curl https://oversteadfast-andrew-homelessly.ngrok-free.dev/topics
```

Response:

```json
[
  {
    "id": 1,
    "title": "Post about AI",
    "responses": []
  }
]
```

### Get Topic

Returns one topic by numeric ID.

```sh
curl https://oversteadfast-andrew-homelessly.ngrok-free.dev/topics/1
```

Response:

```json
{
  "id": 1,
  "title": "Post about AI",
  "responses": []
}
```

### Add Response

Adds a named response to a topic. The request body must be JSON.

```sh
curl -X POST \
  https://oversteadfast-andrew-homelessly.ngrok-free.dev/topics/1/responses \
  -H 'Content-Type: application/json' \
  --data '{"name":"Ada","response":"First response"}'
```

Response:

```json
{
  "id": 1,
  "title": "Post about AI",
  "responses": [
    {
      "name": "Ada",
      "response": "First response"
    }
  ]
}
```

## Development

```sh
make fmt
make test
make build
```

CI runs `make fmt-check`, `make test`, and `make build`.
