# 0004: Persist through the Collector's storage extension

Status: accepted

## Context and problem statement

The vocabulary must survive restarts.

## Considered options

- Embedded Pebble: fast, pure Go, supports range scans. Adds a large dependency and its own
  directory, locking and lifecycle.
- The Collector storage extension API, normally `file_storage` (bbolt): already in the
  contrib distribution, configured by the user, replaceable. Offers get, set, delete and
  batch; iteration is an optional interface.

## Decision outcome

The storage extension, with the vocabulary held in memory and changes written in batches.
Keep it behind the repository interface so Pebble remains possible if Step 0 shows a
vocabulary too large for memory.

### Consequences

- Less code to own and a familiar setup for Collector users.
- Memory bounds the vocabulary size.
- Loading at startup needs iteration or a stored index of keys.
