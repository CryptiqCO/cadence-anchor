# cadence-anchor

Go utilities for building **hash-chained audit ledgers**â€”each append folds the prior head so tampering anywhere breaks the terminal digest.

Handy for demonstrating append-only transparency logs without pulling in a full blockchain client stacks.

## CLI

```bash
go run ./cmd/cadsum demo-seed ./testdata/events.txt
```

## Safety

Treat seeds like HSM artifactsÃ¢â‚¬â€rotate them when rebuilding demonstration environments.


Persist transcripts alongside terminal heads when handing evidence to reviewers.
