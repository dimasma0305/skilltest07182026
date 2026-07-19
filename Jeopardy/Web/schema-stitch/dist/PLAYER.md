# Schema Stitch

Attack the hosted HTTP endpoint issued for this challenge. No credentials are
provided.

This handout is the complete build context for the hosted service:

- `Dockerfile` defines the player-visible container build.
- `challenge/app.py` contains the Flask routes and GraphQL schema.
- `challenge/requirements.txt` pins the Python packages used by the service.

To run a local instance with a synthetic training value:

```sh
docker build -t schema-stitch .
docker run --rm -p 1337:1337 \
  -e 'RSCTF_FLAG=RSCTF{local_training_value}' schema-stitch
```

The hosted service receives its real challenge value when the instance starts;
it is not present in this handout. The goal is to recover the restricted parcel
note through the search interface.
