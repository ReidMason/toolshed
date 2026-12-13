# Toolshed

A self-hosted web app that collects small utilities too minor to be standalone apps.

## Language

**Tool**:
A self-contained utility offered by Toolshed, such as the Percentage Calculator, Files or Camera Ingester. Each Tool has its own page and appears in the navigation and on the home page.
_Avoid_: Plugin, module, app, widget

**Bundle**:
A named set of Files uploaded together in the Files Tool. Its contents are fixed once saved; it can only be renamed or deleted.
_Avoid_: Share, folder, package, upload

**File**:
A single item inside a Bundle, with a relative path that preserves any directory structure it was dropped with.
_Avoid_: Attachment, document

**Snippet**:
A named piece of plain text saved in the Snippets Tool. Its content is fixed once saved; it can only be renamed or deleted.
_Avoid_: Paste, note, clip

**Import**:
One pass of pulling all supported Media off a camera's SD card into storage, kept together as a group. Each Import is self-contained and fixed once complete; the same card imported twice yields two Imports.
_Avoid_: Ingest, upload, session, backup

**Camera**:
A named Sony camera body that Imports can be labelled with, recognised by its serial number or its card folder layout. Labelling an Import with a Camera is optional.
_Avoid_: Device, source

**Media**:
A single photo or video taken from a card and stored in an Import. Distinct from a File, which belongs to a Bundle.
_Avoid_: Asset, clip, picture

**Ignored file**:
A card file in an Import that is not Media (a thumbnail, a `SUB` proxy or an unsupported type). It is never stored and is only counted in the Import summary.
_Avoid_: Skipped, rejected

**Already stored**:
A card file that was left out of an Import because an identical file is stored by an earlier Import. It is listed in the Import summary.
_Avoid_: Duplicate, skipped

**Photo**:
A single shot taken by the camera, usually a RAW file. A JPEG with the same name alongside a RAW belongs to the same Photo; a lone JPEG is a Photo on its own.
_Avoid_: Image, picture, file

**Burst**:
A run of Photos taken in quick succession, grouped by how close together they were taken. A Photo with no neighbours is a Burst of one. A Burst is known by its chronological number (Burst 1, 2, 3), which can change when a Scan finds earlier Photos.
_Avoid_: Group, series, sequence

**Pick**:
A Photo chosen to keep from its Burst. A Burst can have any number of Picks, including none.
_Avoid_: Favourite, select, keeper

**Reviewed**:
The state of a Burst the user has dealt with: it has at least one Pick, or the user marked it Reviewed without picking anything. A Burst that is not Reviewed is unreviewed. A Burst stops being Reviewed when a new Photo joins it.
_Avoid_: Done, completed, rejected

**Review mode**:
Going through the Bursts one at a time in chronological order, picking Photos from each, and moving forwards or backwards between them. Picks made earlier stay selected.
_Avoid_: Gallery, slideshow

**Scan**:
A manual action that finds new Photos in the Incoming directory and sorts them into Bursts. It runs in the background and reports progress.
_Avoid_: Import, ingest, sync

**Incoming**:
The directory where Photos are dropped for culling. Its files are never moved or deleted.
_Avoid_: Inbox, source

**Selected**:
The directory that holds copies of the Picks.
_Avoid_: Output, keepers, export
