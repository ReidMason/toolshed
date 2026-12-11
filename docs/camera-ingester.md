# Camera Ingester

A Tool that imports photos and videos from a Sony camera's SD card to the server, so media is not left on the card. Terms are defined in `GLOSSARY.md` (Import, Camera, Media). See ADR 0003 for the transfer approach.

## Flow

1. Insert the card into the client machine and open the Tool.
2. Pick the card's folder or drag it onto the page (works in Firefox-based browsers).
3. Confirm the Camera, prefilled from the card layout, or choose "unlabelled".
4. Click Import. The browser uploads each Media; a pre-flight disk space check runs first.
5. On completion, the Import summary is shown.

## Requirements

- Sony cameras only in v1; multiple Cameras supported.
- One active Import at a time.
- Storage is a directory mounted into the Docker container, laid out as `<camera or unlabelled>/<import timestamp>/<original relative path>`.
- All supported Media is imported with no selection UI. Classification is by extension allowlist first (RAW, JPEG, HIF, MP4, MOV, XML sidecars), with MIME type as a fallback. Thumbnail files and `SUB` proxies are skipped.
- Each Import is self-contained. There is no cross-Import dedup, but files already stored are skipped by default (cheap name/size/modified-time check, then content hash on a match), with an "import anyway" override.
- The browser and server each hash every file and compare. An Import is complete, and "safe to format the card" shown, only when all Media is verified.
- Nothing is ever deleted from the card.
- An interrupted Import stays incomplete and resumes into the same Import when the card is re-selected; verified files are skipped. Failed files can be retried.
  - Uploads are chunked per file; a dropped connection resumes from the last received chunk.
  - The one `importing` Import is the interrupted Import: selecting a card resumes it (a card is not matched to its Import, so use the same card), and the same action retries its failed files. To abandon it, delete the Import.
- A Camera is a name plus learned serial(s) and layout signature. After the first upload the server attaches the EXIF serial to the chosen Camera so later Imports auto-select it.

## Import summary

Shown on completion and kept on the Import detail view:

- Imported: count and total size of verified Media.
- Already stored: files skipped as duplicates, by name.
- Ignored: unsupported, thumbnail and proxy files, with counts by reason.
- Failed: files that failed to upload or verify, with the reason. Any failure keeps the Import incomplete.

## Imports view

A list and detail view showing Camera, date, Media counts by type, size, status and summary, with rename, relabel Camera and delete. No thumbnails, previews or downloads in v1.

## Out of scope for v1

- CLI or agent transfer
- Card auto-detection
- Server-attached card readers
- Non-Sony cameras
- Deleting from the card
