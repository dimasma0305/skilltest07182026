# Socket Split

Attack the hosted HTTP and WebSocket endpoint issued for this challenge. No
credentials are provided.

This handout is the complete build context for the hosted service:

- `Dockerfile` defines the player-visible Go build and distroless runtime.
- `challenge/main.go` contains account creation, the catalog, WebSocket command
  handling, reservation settlement, cancellation, and proof delivery.
- `challenge/go.mod` and `challenge/go.sum` pin the Go module dependencies.

To run a local instance with a synthetic training value:

```sh
docker build -t socket-split .
docker run --rm -p 1337:1337 \
  -e 'RSCTF_FLAG=RSCTF{local_training_value}' socket-split
```

Create an isolated training account through the public service, then send
commands to the WebSocket endpoint using that account token. The hosted service
receives its real challenge value when the instance starts; it is not present
in this handout.
