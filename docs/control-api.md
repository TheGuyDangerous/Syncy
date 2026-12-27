# Control API

The apps talk to the engine over HTTP and JSON on `127.0.0.1:22068` (`-api` changes the address). Every request needs the token from the file `api-token` in the data folder:

```
Authorization: Bearer <token>
```

Errors come back as `{"error": "reason"}` with a fitting status code.

## Routes

| Route | What it does |
| --- | --- |
| `GET /status` | What the engine is doing, see below. |
| `GET /events` | The same as a live stream, see below. |
| `POST /sync`, `POST /folders/{id}/sync` | Sync all folders or one folder now, see below. |
| `GET /folders`, `POST /folders`, `DELETE /folders/{id}` | List, add and remove folders. Removing keeps the files. |
| `PATCH /folders/{id}` | Change `label`, `direction` or `paused`. What is not sent stays as it is. Answers with the folder. |
| `POST /folders/{id}/confirm` | Say that the folder in this place is the right one, after it was emptied or replaced on purpose. See below. |
| `GET /folders/{id}/versions` | Files that have kept versions, see below. |
| `GET /folders/{id}/versions?path=` | Kept versions of a file, the one saved last comes first. |
| `POST /folders/{id}/versions/restore` | Bring a version back, see below. |
| `GET /devices`, `POST /devices`, `DELETE /devices/{id}` | List, add and remove devices. |
| `GET /invite`, `POST /friends` | Own invite code, and adding a friend by code. |
| `GET /friends/{id}/folders` | Folders that a friend offers. |
| `GET /friend-requests`, `POST /friend-requests/{id}/accept`, `POST /friend-requests/{id}/reject` | Requests that wait for an answer. |
| `GET /settings/discovery`, `PUT /settings/discovery` | Look for devices on the local network and over the internet. |
| `GET /conflicts` | Conflict copies in all folders. |
| `GET /history`, `GET /logs` | What happened, and the engine's log, see below. |
| `GET /ai`, `PUT /ai`, `POST /ai/test`, `POST /ai/explain-conflict`, `POST /ai/analyze-logs` | The AI assistant. |

The path of a new folder has to be absolute and lead to a folder that exists and can be read. It cannot be a link, lie inside another synced folder or contain one. The error says which of these is wrong.

## The mark of a folder

Syncy puts a small file `.syncy-folder` into each folder it syncs, and remembers what is in it. The file is never sent. If it is missing or another one is there, for example because the drive is away and only its empty folder is left, nothing is sent or taken, and `last_error` in `GET /status` says so. When the right folder is back, sync goes on by itself.

`POST /folders/{id}/confirm` marks the folder that is there now. It forgets what was agreed with other devices, so this device keeps both versions of a file that differs. The other devices take the files of the folder as new edits and keep their own as earlier versions.

A folder from an older version gets its mark at the first start. If it is empty then, it has to be confirmed, because its drive could be away. A folder that cannot be written, but has files, goes on without a mark.

## GET /status

```json
{
  "device_id": "6SIVO2...",
  "folders": 1,
  "devices": 1,
  "sync_port": { "open": true, "address": ":22067" },
  "syncs": [
    {
      "folder_id": "docs",
      "device_id": "4NGPJN...",
      "state": "syncing",
      "last_success": "2026-12-26T12:34:34Z",
      "files_left": 55,
      "bytes_left": 150000530,
      "bytes_per_second": 41250000
    }
  ],
  "peers": [
    { "device_id": "4NGPJN...", "last_seen": "2026-12-26T12:34:30Z" }
  ]
}
```

`sync_port` tells whether other devices can connect. If another program holds the port, `open` is `false`, `error` has the reason, and nothing syncs until the engine is started again.

`syncs` has one entry for each folder and trusted device. A folder without any trusted device has one entry without `device_id`. It is about fetching: what this device takes from the other one. A folder that is paused or Send only fetches nothing, so it stays `idle`.

| State | Meaning |
| --- | --- |
| `idle` | No round since the engine started or the folder was changed, or the other device does not offer the folder. In the second case `last_error` says so. |
| `syncing` | A round is running. |
| `up_to_date` | The last round ended without an error. |
| `waiting` | The last round ended without an error, but some files are still being written on one of the two devices. Everything else is up to date. |
| `failed` | The last round stopped or left files out, or the folder cannot be read. `last_error` has the reason. |

A device with version 0.0.12 or older does not say that it does not offer a folder. It sends no file list, and the folder shows as `failed` with that reason.

- `last_success` is the end of the last good round. It is missing if there was none since the engine started or the folder was changed.
- `last_error` stays until a round succeeds. If files were left out, it has their number and the name and reason of the first one. All others arrive.
- `files_waiting` is the number of files that are still being written, and `waiting_for` the name of the first one. Both are missing if there are none. They are from the last round that ended without an error.
- `bytes_left` counts what has to come over the network. Parts that this device already has are not in it.
- `bytes_per_second` is the average of the running round.

`peers` has one entry for each trusted device: when a connection last worked, and in `last_error` why the last try to connect failed. A device that is switched off is not a failed sync.

`unwatched` lists the folders that the system cannot watch, with the reason: `[{"folder_id": "photos", "reason": "more files and folders than the system can watch"}]`. They sync by comparison, every 30 seconds. It is missing if there are none.

## Earlier versions

`GET /folders/{id}/versions` without a path answers with one entry for each file, sorted by path. `missing` says that the file is not in the folder now.

```json
[{ "path": "notes/plan.md", "versions": 3, "missing": false }]
```

`POST /folders/{id}/versions/restore` takes `{"path": "notes/plan.md", "stamp": "20260318-091500-01"}`. The stamp is the `Stamp` of an entry in the list for that file. The current content is kept as a version first, and `kept` in the answer is its stamp: restoring that one undoes the step. `kept` is empty if there was no file, or if it already had this content. The restored file counts as a new edit and goes to the other devices. If anything fails, such as a full disk, the current file stays as it is.

## Sync now

`POST /sync` compares all folders with all trusted devices at once, and tells the connected ones to do the same. `POST /folders/{id}/sync` does it for one folder. The direction of a folder counts as always, and paused folders are left out.

```json
{ "finished": true, "unreachable": ["4NGPJN..."] }
```

The answer comes when this device has taken everything. After 15 seconds it comes anyway with `finished` set to `false`, and the sync goes on. `unreachable` has the devices that did not answer. How the sync of each folder ended is in `GET /status`.

It is refused with 404 if the folder is not there, 409 if it is paused, and 503 if the sync port is not open.

## GET /events

A stream of [server-sent events](https://developer.mozilla.org/en-US/docs/Web/API/Server-sent_events). It needs the token in the header, so a browser has to read it with `fetch`, not with `EventSource`.

The first event is always `state` with the same body as `GET /status`. After a lost connection, connect again and replace everything with the new `state`. Events that happened in between are not sent again. The engine closes the stream if a client reads too slowly. A comment line arrives every 15 seconds to keep the connection open.

```
event: file_received
data: {"type":"file_received","time":"2026-12-26T12:34:31Z","folder_id":"docs","device_id":"4NGPJN...","path":"notes/a.txt","sync":{"folder_id":"docs","device_id":"4NGPJN...","state":"syncing","files_left":54,"bytes_left":150000520,"bytes_per_second":41250000}}
```

| Event | When | Extra fields |
| --- | --- | --- |
| `sync_started` | A round for a folder and a device begins. | `sync` |
| `progress` | While data arrives, at most twice a second. | `sync` |
| `file_received` | A file is complete and in its place. | `path`, `sync` |
| `conflict` | A conflict copy was written. It follows the `file_received` of the copy. | `path` of the copy, `sync` |
| `error` | A round failed, a folder cannot be read, or the sync port is not open. | `error`, and `sync` for a round |
| `sync_finished` | The round is over. `sync.state` tells how it ended. | `sync` |
| `device_seen` | A connection with a trusted device was made. | |
| `device_lost` | A device that was seen before, or was not tried yet, cannot be reached. | `error` |
| `file_restored` | An earlier version of a file was put back. | `path` |

`sync` is the entry from `syncs` in `GET /status` at that moment. New fields and events can be added, so ignore those you do not know.

## GET /history

What happened to files and folders, the newest first. It stays after a restart, for at most 90 days and 20,000 entries.

```json
[
  {
    "id": 42,
    "time": "2026-12-26T12:34:31Z",
    "kind": "received",
    "folder_id": "docs",
    "folder": "Documents",
    "device_id": "4NGPJN...",
    "device": "Laptop",
    "path": "notes/a.txt"
  }
]
```

| Kind | Meaning |
| --- | --- |
| `received` | A file arrived. |
| `sync` | A round ended well and brought `files` files. Without `files`, it is the first good round after an error. Rounds that change nothing are left out. |
| `conflict` | Both sides changed a file. `path` is the copy. |
| `restored` | An earlier version was put back. |
| `error` | A sync failed, a folder cannot be read, or the sync port is not open. The same `error` is listed once until a sync works again. |

`folder` and `device` are the names at that time. `?kind=` takes only one kind.

## GET /logs

The lines of the engine's log, the newest first: `id`, `time`, `level` (`INFO`, `WARN` or `ERROR`), `message` and `detail`. `?level=warn` leaves out everything below that level.

The log is the file `syncy.log` in the data folder. At 1 MB it becomes `syncy.log.1`, which replaces the one before, so the two together stay below 2 MB. It has names of folders, devices and files, but no file contents, tokens or keys.

## Pages

`GET /history` and `GET /logs` answer with up to 100 entries. `?limit=` changes that, up to 500. For older entries ask again with `?before=` and the last `id`.
