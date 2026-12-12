# Import cards by browser upload, not a CLI or agent

The Camera Ingester Tool imports a card by having the user pick the card's folder in the browser, which uploads each Media to the server. We chose this over a CLI or agent because the server cannot host a card reader, the only machine with one is a Mac, and the Tool must work in Firefox-based browsers (Zen), which lack the File System Access API. A folder picker and folder drag-and-drop work everywhere.

## Consequences

- The whole card travels over the network, so Imports are slower than a local copy and the tab must stay open.
- Integrity relies on hashing in both the browser (WASM) and the server, since "safe to format the card" depends on it.
- Interrupted Imports must be resumable, because multi-GB videos make restarting costly.
- The card is not auto-detected; the user selects the folder each time.
- A CLI or agent remains a possible later addition against the same upload API.
