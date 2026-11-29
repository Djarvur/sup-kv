# sup-kv multi-node behavior

How a sup-kv cluster behaves with three or more nodes on one UDP broadcast
segment: the traffic shape, the timing bounds, what
`wait_for_replication` means when more than one peer exists, the protocol
bounds actually shipped, the topology the tests exercise, and the windows
that remain. [ADR 0009](adr/0009-multi-node-support.md) decides that
three-or-more-node support is completed; this document records what the code
and tests establish, with every residual window labelled. For the per-node
operational contract see [OPERATIONS.md](OPERATIONS.md); for trying the API
see [EXAMPLES.md](EXAMPLES.md).

## Traffic shape

Every node broadcasts one full listing per `sync_interval` — and one at
startup, right after its first Hello (`internal/app/repl/core.go`,
`Core.syncListing`) — cut into chunks by the `sync_chunk_bytes` budget
(default 1400; an entry that alone reaches the budget ships as its own
chunk) and drained one datagram per chunk at the shared listing pacer's
`sync_response_rate` cadence (`Core.drainListings`).
The listing is a broadcast, so one emission reaches every peer; the sender's
listing work is one shared chunk build, not one store copy per peer
(`Core.listingBuild` reuses a build while it is younger than `sync_interval`
and the store generation is unchanged — one `Versions()` copy per build age,
not per trigger or per peer).

The periodic broadcast reserves its place in both listing caps, so targeted
traffic can never refuse it, and it drains ahead of every targeted FIFO
(`Core.enqueueListing`, `Core.drainListings`): a flood of first-seen/restart
tests can delay the broadcast round by at most one pacing slot. A targeted
listing the caps refuse is kept for re-arm and enqueued as soon as the drain
frees capacity (`Core.oweListing`, `Core.retryOwedListings`) — a refusal
delays a first-seen or restart listing, it no longer loses it for that run.

Discovery adds targeted traffic on top. The first `Hello` from an unknown
`node_id` — a join, or a peer returning after `peer_timeout` — receives
exactly one unicast identity echo (a `Hello`, so the receiver holds our peer
row before it trusts the listing: a received listing is bound to a known
`(node_id, run_id)` row, CR-01) plus exactly one unicast targeted listing; a
restart (a new `run_id`) receives
one more (`Core.handleHello`; pinned by
`internal/app/repl/restart_test.go#TestRestart_firstHelloExactlyOneListing`,
`#TestRestart_runIDChangeTriggersFullSync` and
`#TestRestart_returningAfterEvictionGetsListing`). The echo is bounded — the
receiver of an echo it did not ask for answers with its own echo and listing,
and that reply reaches us as a repeat Hello — so each side echoes at most
once per pair. A node joining an N-node
segment therefore receives up to N−1 targeted listings from its peers plus
the N−1 periodic listings, while each sender still emits only its own chunk
stream.

Reactive answers — the answer to a `DataRequest`, a stale-record answer, a
`DataSync` reply — are unicast and share the single egress queue paced at
`sync_response_rate` (`Core.enqueueResponse`, `Core.drainEgress`). The
receiver's completeness state is per `(node_id, run_id, sync_id)`
(`Core.accumulateSync`), bounded as the next section records.

A snapshot load replicates through the paced record-send queue, never as an
immediate broadcast burst (T-4-20, WR-04): each replayed record is tracked
like a local write and drained one datagram per pacing slot
(`Core.NotifyReplayedWrite`, `Core.drainRecordSends`), so loading a
20 000-record snapshot cannot emit 20 000 back-to-back datagrams against the
peers' inbound queues — the retransmission ladder still covers loss. A live
write keeps its immediate broadcast: a client waits on it, a load does not.

## Timing

These are the bounds the tests establish; none is a new rule.

- **Normal write visibility:** one write broadcast, one round trip. Every
  peer applies the `DataReplication` locally; the N=3 real-socket test polls
  every origin's write into both other stores byte-equal
  (`internal/udprepl/three_node_test.go#TestSmoke_threeNodeBroadcastConvergence`).
- **Partition heal without eviction:** within the existing
  `2 × sync_interval + response` bound (default `sync_interval` 30 s). Both
  sides resume periodic listings and answer the missed keys; the N=3
  simulator applies a real block and asserts convergence inside
  `boundPartitionHeal`
  (`internal/app/repl/sim_scenario_test.go#TestScenario_threeNode`;
  `boundPartitionHeal` in `internal/app/repl/sim_bound_test.go`).
- **Heal after eviction:** at the next `Hello` plus `N /
  sync_response_rate`, with no `sync_interval` term — the returning node is
  unknown again, so the first-seen path sends one targeted listing
  immediately (`#TestRestart_returningAfterEvictionGetsListing`; D-04's
  N / `sync_response_rate` bound). The default hello cadence is 1 s, so a
  restarted node rides this path instead of waiting for the periodic round.
- **A joining node:** converges at its first `Hello` listing. The joiner's
  `Hello` triggers every peer's first-seen listing, and the empty-disk
  scenario's bound carries no `sync_interval` term
  (`#TestScenario_emptyDisk`; `#TestRestart_firstHelloExactlyOneListing`).

## wait_for_replication at N > 2

`wait_for_replication` is the optional write-time wait for peer
acknowledgements (`internal/grpcapi/wait.go`). The awaited set is captured
by the `ServerOptions.WritePeers` seam in `internal/grpcapi/gate.go`, which
reports the sorted peer ids known when the write is accepted. At N > 2 its
report is:

- `total` is the write-time peer set captured exactly once by `WritePeers`
  immediately before the engine write, not a live count: a peer discovered
  during the wait never extends the awaited set.
- `acked=true` requires every one of those write-time peers to Ack the
  version. One unreachable peer therefore yields `acked=false` at the
  timeout even when the other N−1 peers Acked.
- An Ack from a peer outside the captured set is inert: the adapter's
  tracker requires an Ack from every captured peer and reports the acked
  count clamped to `total` (`wait.go`, the WR-01 clamp), so the report can
  never claim more coverage than exists.
- Zero known peers answers immediately: `acked=false` with `acked_count=0`
  and `total_peers=0`. Nothing was awaited and nothing was acknowledged, so
  the honest answer is a false; the write itself is unaffected.

IN-05 is closed in v1.1 (APIS-01). The discovery flush — the broadcast that
answers a first-seen or restarted peer — still broadcasts and re-arms the
retransmission ladder, but it no longer grows the awaited set: the peer it
discovers is not inserted into any wait set or per-peer ledger, so a
notification can no longer widen the set after `WritePeers` captured it.
`docs/API.md` states the client-visible contract.

## Protocol bounds

The bounds are code constants in `internal/app/repl/core.go`. Every discarded
datagram class (including `bad_sync_header`) and the egress-queue drop are
published in the `/metrics` families. The four replication-core queue counters
are exported accessors and are also published: `supkv_replication_listings_dropped_total`
(refused listing triggers), `supkv_replication_sync_streams_dropped_total`
(partial streams evicted by the accumulator bounds),
`supkv_replication_listed_keys_evicted_total` (retained listed keys released
by whole-peer eviction or expiry) and
`supkv_replication_notifications_regressed_total` (local-write notifications
ignored as not greater than the tracked version). Nothing is dropped or
evicted without a count, and the same values are available to tests, the
simulator and a scrape.

| Bound | Value | What it bounds | Why this value |
|---|---|---|---|
| `maxSyncStreams` | 16 | concurrent partial `(node_id, run_id, sync_id)` rounds | a healthy segment has one in-flight round per peer plus transient stragglers; overflow evicts the least-progressed stream deterministically |
| `maxSyncEntriesPerStream` | 65 536 | one round's accumulated key→version entries | a single hostile round is dropped whole before it can fill memory |
| `maxSyncEntriesTotal` | 131 072 | all partial rounds' retained entries | sized for the documented 20 000-key scale with headroom |
| `maxSyncChunks` | 65 536 | an accepted `chunk_count` | a worst-case 20 000-key round at one entry per chunk fits |
| `maxListedKeysTotal` | 131 072 | the retained per-peer listed-key union | same 20 000-key scale with headroom; overflow evicts whole peer sets in LRU order so the union, refcounts and retained total shrink together. A set a peer has not republished for two `sync_interval`s is released too (CR-01): retention is bounded in time as well as size |
| `maxListingDestinations` | 32 | in-flight TARGETED listing FIFOs | one per known peer; room for a 32-node segment. The periodic broadcast round is exempt — it reserves its own FIFO |
| `maxListingChunks` | 2 162 688 | queued listing chunk work across destinations | `(32 + 1) × 65 536`: one full receiver-acceptable round per targeted destination plus the reserved broadcast round, so the destination cap — not this bound — refuses a documented-scale round. The count is virtual: every FIFO points at one shared build |
| `seenRunsCap` | 8 | per-peer history of previous `run_id`s | bounds hostile identity flapping; the oldest entry is forgotten when the ring wraps |

**Listing drain time (WR-01).** The caps bound the queue, not the wire time.
One round is `round_chunks ÷ sync_response_rate`; at the 500/s default a
20 000-key store costs ~690 chunks with ordinary keys (~1.4 s), while the
protocol's worst case — keys long enough that one entry fills a chunk
(~20 000 chunks) — costs 40 s. The broadcast round drains ahead of targeted
rounds, so its own round completes within that time of its admission; the
last of a full destination table (32 targeted rounds plus the broadcast)
costs the sum of the rounds ahead of it, ~45 s at the ordinary-key scale and
~22 minutes at the one-entry-per-chunk worst case. When a round takes longer
than `sync_interval`, the next periodic trigger finds the broadcast still in
flight and is a no-op, so the effective broadcast period becomes the round
time; `sync_interval` is the floor, never a guarantee, for a large store.

The counters are `Core.SyncStreamDropped` (streams the entry bounds
dropped), `Core.ListedKeysEvicted` (keys released from the retained union,
including whole-peer-set LRU eviction and the two-interval expiry, CR-01),
`Core.ListingDropped` (refused listing triggers — each destination- or
chunk-bound refusal is one count, and a refused targeted trigger is re-armed,
WR-01) and `Core.NotificationsRegressed` (local-write notifications ignored
as not greater than the tracked version; a strictly older one also resolves
its waiter as Superseded, WR-03). The receive path also counts every
discarded datagram class, including `bad_sync_header` for a listing part
whose header is outside its domain.

## Three-node topology in tests

The real-socket N=3 proof is
`internal/udprepl/three_node_test.go#TestSmoke_threeNodeBroadcastConvergence`:
three production stores, cores and adapters — the real codec, read loop and
pacing, never a fake socket — constructed in-process and sharing ONE
wildcard loopback port through `udprepl.WithAddressReuse()`.

That topology is deliberately broadcast-only. Unicast to a port shared by
`SO_REUSEADDR` sockets is delivered to exactly one socket, the kernel's
choice (kernel-arbitrary), so the test asserts broadcast-delivered
convergence: every origin's write, and same-key LWW, in both other stores.
Unicast at N=3 is covered by the deterministic simulator and by the
asymmetric-port two-node real-adapter harness, where each node binds a
different port and broadcasts to the other's — every broadcast and every
unicast crosses to exactly the peer
(`internal/udprepl/scenario_test.go`). The production binary intentionally
has no address-reuse flag; `WithAddressReuse` is a test-only option.

## Residual windows (accepted)

These windows are accepted, not fixed in this phase. Each is labelled with
its owner.

- **Mixed-cluster gate window (accepted, D-01 literal reading).** A
  complete listing from ANY peer opens the gate. In a three-node cluster
  where one peer is empty and another holds data, a joiner can open on the
  empty peer's complete one-chunk listing before the data peer's listing
  arrives, then write with a clock that has not absorbed the data peer's
  versions. The first-Hello listings from every peer shrink the window to
  the hello cadence; the two-empty-nodes acceptance is pinned by
  `internal/stand/stand_test.go#TestStand_startupGateEmptyTwoEmptyNodes`.
  ADR 0005 and the two-empty-nodes decision (research Open Question 8) keep
  the literal reading.
- **Listed-but-unarrived Delete (accepted, 14.5(6) scope).** A read of a
  key named by a peer's complete listing whose value has not arrived answers
  `Unavailable` (`internal/grpcapi/server.go`, `(*Server).Get`;
  `internal/grpcapi/server_test.go#TestServer_getListedNotArrived`), but a
  `Delete` of that key keeps the local `NotFound`. ADR 0005 rule (6)
  specifies reads only (research A7); Phase 6 owns any API-wording change.
- **Listing trust binding (CR-01).** A received complete listing is trusted
  only from a `(node_id, run_id)` row the peer table holds: an unbound identity
  or a forged `run_id` is discarded as `unbound_listing` (counted, WARNed
  through the per-peer rate limiter, never retained), and a retained set
  nobody republishes for two `sync_interval`s leaves the union
  (`Core.listingBound`, `Core.expireListedKeys`). Two consequences are
  deliberate: an identity the node has not learned must announce itself before
  its listing counts — which is exactly what the first-seen identity echo
  does — and a peer that stops publishing listings stops protecting its keys
  after that window, so the F14 protection is bounded rather than permanent.
  Tests: `internal/app/repl/listedkeys_internal_test.go#TestSync_unboundListingDiscarded`,
  `#TestSync_forgedRunIDCannotReplaceListing`, `#TestSync_listedKeysExpire`.
- **Unbounded peer table (residual trusted-LAN risk, Phase 7).** The peer
  table itself is unbounded in peer rows — a pre-existing risk on a trusted
  segment, recorded as research Open Question 5 and owned by Phase 7
  hardening. Each row is O(1), and the retained listed-key payload is capped
  at `maxListedKeysTotal` with whole-peer-set eviction
  (`Core.retainListedKeys`), so spoofed peers cannot pin peers × keys.
- **Listing drift is counted once per offending part (OBSV-05).** A listing
  part's maximum version reaches the clock (`StateStore.Observe`), and a part
  whose maximum leads local wall time by more than `drift_warn` increments
  `MergeStats.DriftWarnings` once — never per entry — and emits the
  rate-limited `Clock drift` WARN. `MergeStats.Conflicts` stays zero because
  a listing is not a record merge. The published counter is
  `supkv_clock_drift_warnings_total`; the test is
  `internal/app/repl/merge_stats_test.go#TestMergeStats_listingAndStaleExcluded`.

## Handoffs

- **Phase 9 (DOCS-05)** owns the surrounding documentation completion;
  `docs/API.md` (this phase) already states the `wait_for_replication`
  contract, and IN-05 is closed above.
- **Phase 9** owns the node-replacement runbook text, including what happens
  when the neighbour never appears: an empty-disk node waits
  `--startup-gate-empty` (default 60 s) before opening.
- **Phase 7 (OBSV)** delivered the drift semantics and metric catalog; the
  current behavior is recorded above. Phase 9 keeps this document aligned
  with the shipped binary.
