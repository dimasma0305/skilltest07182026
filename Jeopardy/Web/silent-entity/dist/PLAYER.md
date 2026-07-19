# Silent Entity

Attack the hosted HTTP endpoint issued for this challenge. No credentials are
provided.

This handout is the complete build context for the hosted service:

- `Dockerfile` defines the player-visible container build.
- `challenge/app.py` contains the Flask routes, XML parser settings, and network
  resolver.
- `challenge/requirements.txt` pins the Python packages used by the service.
- `challenge/entrypoint.sh` writes the runtime-injected value to `/flag.b64` and
  starts the application.

To run a local instance with a synthetic training value:

```sh
docker build -t silent-entity .
docker run --rm -p 1337:1337 \
  -e 'RSCTF_FLAG=RSCTF{local_training_value}' silent-entity
```

The hosted service receives its real challenge value when the instance starts;
it is not present in this handout. Any callback listener used for testing must
be reachable from the target. The goal is to recover the sealed manifest value
through the parser's side channel.
