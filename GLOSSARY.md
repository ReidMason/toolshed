# Toolshed

A self-hosted web app that collects small utilities too minor to be standalone apps.

## Language

**Tool**:
A self-contained utility offered by Toolshed, such as the Percentage Calculator or Files. Each Tool has its own page and appears in the navigation and on the home page.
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
