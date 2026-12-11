# Camera Ingester

A Tool that imports photos and videos from a Sony camera's SD card to the server, so media is not left on the card. Terms are defined in `GLOSSARY.md` (Import, Camera, Media). See ADR 0003 for the transfer approach.

## Flow

1. Insert the card into the client machine and open the Tool.
2. Pick the card's folder or drag it onto the page (works in Firefox-based browsers).
3. Confirm the Camera, prefilled from the card layout, or choose "unlabelled".
4. Click Import. The browser skips ignored files, then uploads each Media; a pre-flight disk space check for the supported Media runs first (only when a new Import starts, not on resume).
5. On completion, the Import summary is shown.

## Requirements

- Sony cameras only in v1; multiple Cameras supported.
- One active Import at a time.
- Storage is a directory mounted into the Docker container, laid out as `<camera or unlabelled>/<import timestamp>/<original relative path>`.
- All supported Media is imported with no selection UI. Classification is by extension allowlist first (RAW, JPEG, HIF, MP4, MOV, XML sidecars), with MIME type as a fallback. Thumbnail files and `SUB` proxies are skipped.
  - Beyond the original list the allowlist also accepts `.srf`, `.sr2`, `.heif` and `.jpeg`, and the MIME fallback only accepts the listed types (JPEG, HEIF, MP4, QuickTime, XML). Anything else is ignored as unsupported.
  - The browser applies the same rules before uploading, so ignored files are never sent. It reports them (path and reason) when completing the Import, so the summary still shows counts by reason. The server still classifies any file it receives.
- Each Import is self-contained. There is no cross-Import dedup, but files already stored are skipped by default (cheap name/size/modified-time check, then content hash on a match), with an "import anyway" override.
- The browser and server each hash every file and compare. An Import is complete, and "safe to format the card" shown, only when all Media is verified.
  - Completing is refused if the Import has no Media (none stored and none already stored), or if the browser tells the server how many supported files the card has and fewer are covered by verified or already-stored files. A card with no supported Media cannot be imported.
  - An Import where every file was already stored has zero new Media; it is complete and "safe to format" because each file is verified in an earlier Import. The Import page says so explicitly.
  - A file whose hashes mismatch is marked failed and its stored bytes are removed; retrying uploads it again from scratch.
- Nothing is ever deleted from the card.
- An interrupted Import stays incomplete and resumes into the same Import when the card is re-selected; verified files are skipped. Failed files can be retried.
  - Uploads are chunked per file; a dropped connection resumes from the last received chunk.
  - The one `importing` Import is the interrupted Import: selecting a card resumes it, and the same action retries its failed files. A file counts as already verified only when path, size and modified time all match, so a different card with coincidentally matching names is re-uploaded rather than skipped. The server does not otherwise tie a card to its Import, so use the same card.
  - To abandon an incomplete Import, delete it (the button reads "Abandon"). This overrides the earlier rule that an active Import cannot be deleted: otherwise an interrupted Import would block every new Import, since only one may be active. It removes the Media and partial uploads received so far and never touches the card. An upload still in flight is not detected, so abandon only when nothing is uploading.
  - Deleting removes stored files before the record. If that fails midway the record remains and deleting again succeeds.
- A Camera is a name plus learned serial(s) and layout signature. After the first upload the server attaches the EXIF serial to the chosen Camera so later Imports auto-select it. A serial is only learned while the Camera has none; further serials (for example a second body) are not learned in v1.

## Import summary

Shown on completion and kept on the Import detail view:

- Imported: count and total size of verified Media.
- Already stored: files skipped as duplicates, by name.
- Ignored: unsupported, thumbnail and proxy files, with counts by reason.
- Failed: files that failed to upload or verify, with the reason. Any failure keeps the Import incomplete.

## Imports view

A list and detail view showing Camera, date, Media counts by type, size, status and summary, with rename, relabel Camera and delete (or abandon, for an incomplete Import). Relabelling only works on a complete Import, because its Media moves under the new Camera. Camera folder names are slugs made unique per Camera, so two Cameras with the same name get separate folders. No thumbnails, previews or downloads in v1.

## Out of scope for v1

- CLI or agent transfer
- Card auto-detection
- Server-attached card readers
- Non-Sony cameras
- Deleting from the card
