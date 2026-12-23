### Fixed — `mcp-n4`: half-sent batches, two rollbacks at once, large replies, ping and cancel

- A batch that stops halfway lists the inverse of the ops the station accepted only, and the inverse of the op in
  doubt apart, marked. An op that was never sent is listed in neither (#1786). A complete batch answers as before.
- Only one server at a time can roll back a given batch: the second is refused and sends nothing. The claim is a
  kernel lock in the state directory, so it ends when its process ends (#1785).
- A reply whose text is over 64 KiB carries it once, in `content`, without `structuredContent`. A client that reads
  only `structuredContent` gets no data from such a reply (#1784).
- A `ping` is answered while a call runs, and `notifications/cancelled` stops the running or queued call (#1784).
- The station's `KeyError` for an ORD now says that the component or slot does not exist (#1784).
- The kit documents the time limit of the race run of the black-box tests (#1784).
