# Twin Tokens

Attack the hosted HTTP endpoint issued for this challenge. No credentials are
provided.

This handout is the complete build context for both sides of the serialization
bridge:

- `Dockerfile` defines the player-visible PHP and Java runtime.
- `challenge/index.php` contains the upload, transfer, queue, and result routes.
- `challenge/ArchiveJob.java` defines the serializable job contract and custom
  deserialization behavior.
- `challenge/Worker.java` is the Java queue consumer.
- `challenge/entrypoint.sh` installs the runtime-injected report and starts PHP.

To run a local instance with a synthetic training value:

```sh
docker build -t twin-tokens .
docker run --rm -p 1337:1337 \
  -e 'RSCTF_FLAG=RSCTF{local_training_value}' twin-tokens
```

The proof file is installed at `/tmp/quarantine/report.txt`. The hosted service
receives its real challenge value when the instance starts; it is not present
in this handout. The goal is to trace an unsafe transfer through both
serialization boundaries and recover that report.
