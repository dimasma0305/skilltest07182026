# Patch Notes

Attack the hosted HTTP endpoint issued for this challenge. No credentials are
provided.

This handout is the complete build context for the hosted service:

- `Dockerfile` defines the player-visible multi-stage .NET build.
- `challenge/Program.cs` contains the web routes, inventory records, and dynamic
  query path.
- `challenge/PatchNotes.csproj` pins the target framework and NuGet dependency.

To run a local instance with a synthetic training value:

```sh
docker build -t patch-notes .
docker run --rm -p 1337:1337 \
  -e 'RSCTF_FLAG=RSCTF{local_training_value}' patch-notes
```

The hosted service receives its real challenge value when the instance starts;
it is not present in this handout. The goal is to recover the hidden audit
record from the inventory API.
