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
