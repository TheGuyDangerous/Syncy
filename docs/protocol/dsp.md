# DeltaSync Protocol (DSP) — design specification

> Status: **draft of the target design**. Not all of it is in the code.
>
> In the code today: device identity and trust, the framing, `FolderSummary`,
> `IndexUpdate` with the full file list in one or more parts, `BlockRequest`, `BlockData`, `Error`,
> the friend messages, and checking of parts and whole files.
>
> Not in the code yet: `Hello` and versions ([#101](https://github.com/TheGuyDangerous/Syncy/issues/101)), short digests and lists of
> only what changed, fetching several parts at once ([#111](https://github.com/TheGuyDangerous/Syncy/issues/111)), going on with a
> broken transfer ([#107](https://github.com/TheGuyDangerous/Syncy/issues/107)), asking again for a bad part. `Ping` and `Pong` are
> defined but not used. `Ack` only answers friend requests.

DSP is Syncy's application‑layer synchronization protocol. Its job is to let two
paired devices reconcile the state of a shared folder and exchange only the data
that is actually missing — efficiently, securely and resumably — even across
folders containing millions of files.

## Goals

- **Metadata before data.** Devices exchange compact indexes to determine
  exactly which blocks are needed *before* any file content moves.
- **Delta, not full copies.** Unchanged blocks are never retransmitted.
- **Resumable.** A transfer interrupted at any point continues from where it
  stopped, not from the beginning.
- **Verifiable.** Every block and every reconstructed file is integrity‑checked.
- **Secure.** All frames travel over an authenticated, encrypted channel; the
  protocol resists replay, tampering, traversal and malformed input.
- **Scalable.** Index exchange is incremental so large trees don't require
  re‑sending the whole index on every change.

## Transport

DSP runs over **QUIC** (TLS 1.3). QUIC gives us:

- Encrypted, authenticated streams out of the box.
- Stream multiplexing without head‑of‑line blocking, so metadata and many block
  transfers proceed concurrently over a single connection.
- Connection migration, which helps on mobile networks.

Each logical exchange uses its own QUIC stream:

- **Control stream** (bidirectional): handshake, index announcements, requests.
- **Data streams** (one per in‑flight block batch): raw block payloads.

## Device identity & handshake

- Every device owns a long‑lived **Ed25519** key pair. Its **device ID** is
  derived from the public key.
- The QUIC/TLS handshake authenticates both peers by these identities: the
  connection fails unless the remote cryptographically proves a device ID.
- **Trust is enforced at the application layer.** An identity‑verified but
  *untrusted* peer may open exactly one stream carrying a `FriendRequest` (or a
  `FriendResponse` answering a request we sent); any other message is answered
  with an `Error` frame and no folder metadata or data is ever served to it.
  Only devices marked trusted reach the reconciliation flow below.
- Pairing establishes mutual trust either out of band (exchanging device IDs)
  or in band via invite codes and the friend‑request exchange described in
  [remote sync](../remote-sync.md).

## Message framing

Every DSP message on the control stream is a length‑prefixed frame:

```
+--------+---------+-----------------+----------------------+
| type   | flags   | length (uint32) | payload (length B)   |
| 1 byte | 1 byte  | 4 bytes, BE     | ...                  |
+--------+---------+-----------------+----------------------+
```

The decoder enforces a maximum frame length and validates every field before
allocating or acting on it. Unknown message types are ignored (forward
compatibility); malformed frames terminate the stream.

An index is sent as several `IndexUpdate`s, the last one with `final` set. A part
without files only says that the other side is still scanning. A list that ends
without `final` is an error, never an empty folder. `unsent` names files that the
sender has but could not read. `waiting` names files that are still being written:
the other side keeps what it has. A request that cannot be answered gets an `Error`
frame with the code `not-offered` (the folder) or `failed` (this request); the
connection stays open. Each side gives up when nothing moves for a minute.

## Message types (initial set)

| Type            | Direction | Purpose |
| --------------- | --------- | ------- |
| `Hello`         | both      | Announce protocol version, device ID, capabilities. |
| `FolderSummary` | both      | Advertise a shared folder and a digest of its index. |
| `IndexUpdate`   | both      | Incremental list of changed files/blocks since a marker. |
| `BlockRequest`  | A → B     | Request a set of blocks by (file, offset, hash). |
| `BlockData`     | B → A     | Deliver a requested block's bytes (verified by hash). |
| `Ack`           | both      | Acknowledge applied updates / delivered blocks. |
| `Ping`/`Pong`   | both      | Liveness and latency measurement. |
| `Error`         | both      | Structured, non‑fatal error notification. |
| `FriendRequest` | A → B     | Ask an identity‑verified peer to establish mutual trust; carries the sender's ID, name and endpoints. |
| `FriendResponse`| B → A     | Answer a friend request; `accepted` plus the responder's name and endpoints. Between trusted peers either side sends it to share its current endpoints, and gets one back. |
| `FolderListRequest` | A → B | Ask a **trusted** peer which folders it shares. Empty payload. Untrusted peers are answered with `Error`. |
| `FolderListResponse`| B → A | The peer's shared folders as `{folders: [{id, label}]}`. A friend accepts one by configuring a local folder with the same `id`; the matching ids pair the folders for sync. |
| `FolderChanged` | A → B | Something in the folder `{folder_id}` is new. Sent to a **trusted** peer that is connected and may read the folder. The peer asks for the index with `between` set in `FolderSummary`; files that never rest are then left to the next round. With `now`, after Sync now, it asks like in a round. No answer. |

## Reconciliation flow

1. **Hello.** Peers exchange versions and capabilities.
2. **Summaries.** Each peer sends a `FolderSummary` per shared folder, including
   a digest that lets the other side detect whether its view is up to date.
3. **Index sync.** If digests differ, peers exchange `IndexUpdate`s carrying only
   the entries changed since the last acknowledged marker.
4. **Need computation.** Each peer locally computes which blocks it is missing by
   comparing block hash sets — content‑addressed, so identical blocks anywhere
   (dedup, moved files) are never re‑fetched.
5. **Requests.** Missing blocks are requested with `BlockRequest`, prioritized
   and pipelined; large files are fetched block‑by‑block in parallel.
6. **Delivery & verify.** `BlockData` payloads are verified against their
   expected SHA‑256 before being written to a temporary assembly file.
7. **Finalize.** When a file's blocks are complete, its whole‑file hash is
   verified and it is atomically renamed into place; the previous version is
   retained by the versioning subsystem.
8. **Ack.** Applied updates are acknowledged so the marker advances and future
   index syncs stay incremental.

## Resume & reliability

- Partially received files persist their completed‑block bitmap, so a
  reconnection resumes only the outstanding blocks.
- Any block failing verification is re‑requested; repeated failures back off and
  surface an error rather than corrupting the target.

## Security properties

- **Replay protection:** provided by QUIC with TLS 1.3. The protocol adds no
  numbers of its own.
- **Path safety:** every incoming path is normalized and confined to the shared
  folder root; `..` and absolute paths are rejected.
- **Integrity:** per‑block and per‑file SHA‑256 verification.
- **Confidentiality & authenticity:** provided by TLS 1.3 over QUIC between
  authenticated device identities. Devices connect directly, so this protects
  the data from end to end; there is no second layer.

## Open questions (tracked as the implementation matures)

- Exact index digest scheme (Merkle vs. running hash) for very large trees.
- Adaptive block size selection thresholds.
- Compression negotiation per file type.
