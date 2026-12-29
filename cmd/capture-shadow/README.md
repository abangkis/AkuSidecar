# Capture schedule shadow

Run from the AkuSidecar checkout with an existing compatible database and the matching Sidecar configuration.

```powershell
go build -o .go-build/capture-shadow.exe ./cmd/capture-shadow
./.go-build/capture-shadow.exe -db C:/path/to/aku-sidecar.db -config config/sidecar.json -recent 8 -wait 10m
```

This standalone diagnostic opens the database read-only. It emits newline-delimited JSON to stdout. It does not start an engine, request a batch, contact a provider, schedule commands or change settings. Exit or interrupt the command to stop observing. No activation or rollback is needed.

- **as_of** reconstructs the first opportunity of up to 30 recent ordinary prepared batches. Profiles only contain earlier completed history. Archived batches lack historical pause and authorization snapshots. This comparison assumes clear first turns and the supplied pacing config.
- **prospective** projects one first opportunity from current settings, quota, pacing and prior history. Bridge permissions remain conditional. If any source is blocked, the tool reports `not_ready`. A positive wait polls every five seconds for one subsequent terminal batch, for up to 30 minutes. A timeout reports `no_sample`. A zero wait prints the forecast and exits.
- **same** and **different** compare the protected recommendation with the first actual Bridge claim. Changed source order, unsupported adapter versions, partial or failed batches and stale predictions are not comparable. `ProposedGrantCheck` checks the unprotected proposal against observed cumulative work only after capture. It cannot prove the same posts would have been available under a different order.

The guard retains the first eligible source when the promoted source's historical key peak or browser demand exceeds its projected grant. Demand is the larger of the longest cumulative run and the longest first frame plus the longest continuation. An unprecedented chain can still exceed it.

For Instagram, a yield is at least one assessed candidate on a feed-ready run. The first yield after four dry runs protects up to three subsequent turns. Two yields among the latest three versus at most one in the five before them also signal recovery. Closed windows use at most 30 prior compatible observations. No current-batch evidence is fed back into the prediction.

This comparison measures recommendations and observed supply. Only a separate authorized pilot can establish real latency and quality under a different dispatch order.
