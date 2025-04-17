# cadence-anchor

Go utilities for building **hash-chained audit ledgers**—each append folds the prior head so tampering anywhere breaks the terminal digest.

Handy for demonstrating append-only transparency logs without pulling in a full blockchain stack.

## CLI

```bash
go run ./cmd/cadsum demo-seed ./testdata/events.txt
```

## Safety

Treat seeds like HSM artifactsâ€”rotate them when rebuilding demonstration environments.
