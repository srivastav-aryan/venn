# ADR-004: Content-Addressable Storage (CAS) Design & Atomic Persistence

**Date:** 2026-11-19  
**Status:** Decided  
**Decided by:** Aryan

---

## Context

A build cache needs to store arbitrary build artifacts (binaries, stdout/stderr logs, intermediate objects). 
Traditional file storage keys objects by user-defined file paths (e.g., `/builds/app.o`), leading to naming collisions, overwrites, and race conditions during concurrent builds.

Additionally, partial writes (e.g., process crashes or disk exhaustion midway through uploading a 2GB artifact) can leave corrupted files in the cache.

## Decision

We decided to implement a local **Content-Addressable Storage (CAS)** with the following specifications:

1. **Content Identity (SHA-256 Digest):** Artifacts are stored under the cryptographic hash of their content (`<digest>`).
2. **Directory Sharding (`digest[:2]/digest`):** Objects are partitioned into subdirectories based on the first two hex characters (giving 256 buckets). This prevents directory inode saturation and avoids filesystem degradation when storing hundreds of thousands of objects (mirroring Git's `.git/objects` architecture).
3. **Write-to-Temp + Atomic Rename:** 
   - Files are written to a temporary file created via `os.CreateTemp` within the **exact same** target directory partition.
   - Upon completion, the temporary file is closed and moved into place using `os.Rename`.
   - In POSIX-compliant filesystems, `rename()` within the same filesystem is atomic. No concurrent process can ever observe a half-written or corrupted artifact.
   - A deferred `os.Remove(tempFile)` guarantees no orphaned temp files remain if writing fails prematurely.
4. **Streaming `io.ReadCloser` Interface:** The `Get()` operation returns an open stream (`io.ReadCloser`) rather than loading raw byte slices (`[]byte`) into memory, ensuring constant $O(1)$ memory usage regardless of artifact size.

## Consequences & Guarantees

* **Immutability:** Once written, an artifact cannot be modified. Any change to the bytes yields a completely different digest and destination.
* **Deduplication:** Identical outputs from separate builds are stored once, saving disk space.
* **Integrity:** Cache corruption can be detected simply by re-hashing the stored file.
* **Limitation:** Garbage collection (evicting old or unreferenced objects when disk is full) is not yet implemented and will be designed in a future phase.

---
