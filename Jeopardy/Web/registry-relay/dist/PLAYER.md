# Registry Relay

Attack the single hosted TCP endpoint issued for this challenge. No credentials
are provided. The endpoint carries both the Java RMI registry and the exported
maintenance object.

This handout is the complete build context for the hosted service:

- `Dockerfile` defines the player-visible Java build and runtime.
- `challenge/Maintenance.java` defines the remote interface.
- `challenge/RelayServer.java` registers and implements the maintenance object.
- `challenge/EndpointSocketFactory.java` supplies the client transport used by
  the hosted endpoint.
- `challenge/entrypoint.sh` installs the runtime-injected proof and starts Java.

To run a local instance with a synthetic training value:

```sh
docker build -t registry-relay .
docker run --rm -p 1337:1337 \
  -e 'RSCTF_FLAG=RSCTF{local_training_value}' registry-relay
```

For a remote client, call `EndpointSocketFactory.routeThrough(host, port)`
before obtaining the registry and pass an `EndpointSocketFactory` instance to
`LocateRegistry.getRegistry`. The same factory embedded in the returned stub
keeps later calls on the issued endpoint.

The hosted service receives its real challenge value when the instance starts;
it is not present in this handout. The goal is to enumerate the registry and
recover the maintenance proof.
