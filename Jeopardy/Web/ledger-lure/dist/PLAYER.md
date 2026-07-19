# Ledger Lure

Attack the hosted HTTP endpoint issued for this challenge. No credentials are
provided.

This handout is the complete build context for the hosted service:

- `Dockerfile` defines the player-visible container build.
- `challenge/app.py` contains every public route and the automated review flow.
- `challenge/requirements.txt` pins the Python packages used by the service.

To run a local instance with a synthetic training value:

```sh
docker build -t ledger-lure .
docker run --rm -p 1337:1337 \
  -e 'RSCTF_FLAG=RSCTF{local_training_value}' ledger-lure
```

The hosted service receives its real challenge value when the instance starts;
it is not present in this handout. The review worker fetches the submitted
absolute URL, so an external payload server must be reachable from the target.

The goal is to make the approver publish the sealed receipt for the demo claim.
