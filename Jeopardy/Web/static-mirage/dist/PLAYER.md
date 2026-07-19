# Static Mirage

Attack the hosted HTTP endpoint issued for this challenge. No credentials are
provided.

This handout is the complete build context for the hosted service:

- `Dockerfile` defines the player-visible Chromium and Python runtime.
- `challenge/app.py` contains the Flask routes, cache logic, and reviewer flow.
- `challenge/requirements.txt` pins the Python packages used by the service.
- `challenge/entrypoint.sh` starts the reviewer driver and application.

To run a local instance with a synthetic training value:

```sh
docker build -t static-mirage .
docker run --rm -p 1337:1337 \
  -e 'RSCTF_FLAG=RSCTF{local_training_value}' static-mirage
```

The hosted service receives its real challenge value when the instance starts;
it is not present in this handout. The goal is to turn the cache and reviewer
identity mismatch into proof of impact.
