# Postgres is a disposable working set for culling; `selected/` is the record

The Culling Tool stores per-Photo state (capture time, similarity signature, picked, reviewed) in Postgres, but only for Photos currently in `incoming/`. Each Scan reconciles against the directory: new files are added, changed files get fresh state, and rows for vanished files are deleted. Picks are the copies in `selected/`, which is authoritative; Scan un-picks any Photo whose copy has been removed.

We chose this over keeping a permanent history because `incoming/` holds terabytes that the user clears after each batch, so history would only accumulate rows for files that no longer exist.

## Consequences

- Review progress for a Photo is lost once its original leaves `incoming/`; only its copy in `selected/` remains.
- Clusters and Bursts are never stored; they are recomputed from Photos, so thresholds can change without migrating state.
- A file at an existing path with a different size or mtime is a new Photo (camera counters wrap).
