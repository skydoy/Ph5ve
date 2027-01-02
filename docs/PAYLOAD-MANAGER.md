**English** · [Português](PAYLOAD-MANAGER.pt.md) · [Deutsch](PAYLOAD-MANAGER.de.md)

# Payload Manager

The Payload Manager stores ELF/binary files on the Ph5ve host, serves them through the admin panel, and (final API, see below) sends an ELF to a PS5 listening on TCP port **9021**. It is a file store and sender only: it does not jailbreak the console by itself.

## What it is for

- Keep payload files in one place (`files/`, see below) instead of chasing them across disks.
- List, upload and remove them from the panel card or the API below.
- Download/serve a stored file at `GET /api/payloads/{file}`.
- Send a stored ELF directly to a jailbroken PS5 at `<ip>:9021` with `POST /api/payloads/send`.

## API endpoints

All routes live on the admin panel server (default `http://<hive-ip>:8080/`). JSON responses use `Content-Type: application/json; charset=utf-8` and `Cache-Control: no-store`.

| Method | Path | Body / query | Response |
|---|---|---|---|
| GET | `/api/payloads` | — | `{"total":N,"payloads":[{"name","file","size","created"},…]}` |
| POST | `/api/payloads` | multipart/form-data: `payload` (file), optional `name` | `{"ok":true,"name":"…"}` · 400 `{"error":"…"}` |
| DELETE | `/api/payloads?name=<name>` | query `name` (required) | `{"ok":true\|false}` · 400 if `name` missing |
| GET | `/api/payloads/{file}` | file name only, no path separators | file bytes (`application/octet-stream` for `.elf`/`.bin`/`.dat`) · 404 if absent · 403 on traversal |
| POST | `/api/payloads/send` **(final API)** | JSON `{"name":"<payload>","ip":"<ps5-ip>"}` | `{"ok":true,"bytes":N}` · 400 invalid name/IP or payload not found · 502 connect/send failed · 405 non-POST |

> **`/api/payloads/send` is part of the final API.** It opens a TCP connection to `<ip>:9021` and streams the whole stored file named by `name`, returning the byte count; the console must already be jailbroken and listening on 9021. Errors return `{"ok":false,"error":"…"}`.

Upload details: the file field is named `payload`; an optional `name` form field overrides the base name derived from the uploaded file name (sanitised: path separators, `..` and `:` removed, only `[A-Za-z0-9._-]` kept). The multipart form is parsed with a 32 MB in-memory limit (`ParseMultipartForm`). `created` is the file modification time, formatted `YYYY-MM-DD HH:MM:SS`.

## Example

```powershell
curl.exe -F "payload=@exemplo.elf" -F "name=exemplo" http://<hive-ip>:8080/api/payloads
curl.exe http://<hive-ip>:8080/api/payloads
curl.exe -X DELETE "http://<hive-ip>:8080/api/payloads?name=exemplo"
```

## Using it in the panel

The **Payload Manager** card on the dashboard (`http://<hive-ip>:8080/`) shows each stored payload with its file name and size in KB, and provides a **file picker** (accepts `.elf`, `.bin`, `.dat`, `.txt`, `.json`, images, `.css`, `.js`/`.mjs`), an optional **Name** (stored name; defaults to the uploaded file's base name), an optional **Note** free-text field (the current API does not persist or return `note` yet — treat it as a UI placeholder, see limits), an **Upload** button (posts the file; the list refreshes on success), and a **Remove** button per payload (asks for confirmation, then deletes the entry and the file on disk). If the card is not visible in your build, use the API directly — the routes above are the same ones the card calls.

## Firmware compatibility

- The Payload Manager runs **on the Ph5ve host** (the PC/hive), so it serves files the same way on every firmware: it has no firmware offsets of its own.
- **Executing** a payload is a different matter: the PS5 must already be jailbroken and listening on port 9021. Ph5ve's embedded **HenKatio** chain covers **14.00, 14.10, 14.20, 14.22, 14.23, 14.40 and 14.42**.
- On **13.60** or any other firmware outside those five, supply your own host/chain via `-jb-dir` (see [The jailbreak slot](JB-SLOT.md)) — Ph5ve serves the file, it does not bring an exploit. Full matrix: [Compatibility](COMPATIBILITY.md).

## The `files/` folder and `-jb-dir`

- Default payload folder: **`files/`** relative to the working directory Ph5ve is started from. It is created automatically if missing, and scanned at startup: every non-hidden file becomes a payload named after its base name, so dropping a file in by hand is enough — no upload needed. Subfolders are ignored; only top-level files are listed.
- With **`-jb-dir <folder>`**, that folder is used as the payload folder instead of `files/` (it is also the jailbreak-slot folder). Keep in mind that host-page files and payloads then live in the same place.

## Security and honest limits

- **LAN only.** The panel and API are meant for your own local network; do not expose port 8080 (or 9021 on the PS5) to the internet. There is no authentication on these routes.
- **Path traversal is refused**: names containing `..` or `/` are rejected (403 on download), and upload names are sanitised. The download route reads only inside the payload folder.
- **Never serve keys or secrets from `files/`** — anything placed there can be fetched by anyone on the LAN via `GET /api/payloads/{file}`.
- Limits: `note` is not stored/returned yet; there is no per-file authentication, malware check, or content validation — Ph5ve stores and forwards bytes exactly as given. Only run payloads you trust, only on your own console.

## See also

- [The jailbreak slot (`-jb-dir` / `-jb-url`)](JB-SLOT.md)
- [Compatibility](COMPATIBILITY.md)
