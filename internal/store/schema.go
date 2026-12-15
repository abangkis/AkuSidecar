package store

const SchemaVersion = 31

const schemaVersion = "31"

// memorySchemaSQL is deliberately kept separate from the operational schema.
// Personal Memory has no foreign keys into sessions, runs, or Timeline rows;
// retention and Full Reset therefore cannot accidentally orphan or resurrect
// a memory through an operational cascade.
const memorySchemaSQL = `
CREATE TABLE IF NOT EXISTS memory_items (
  id TEXT PRIMARY KEY,
  source TEXT NOT NULL DEFAULT '',
  identity_digest TEXT NOT NULL DEFAULT '',
  canonical_evidence_key TEXT NOT NULL DEFAULT '',
  canonical_permalink TEXT NOT NULL DEFAULT '',
  canonical_platform_id TEXT NOT NULL DEFAULT '',
  content_fingerprint TEXT NOT NULL DEFAULT '',
  title TEXT NOT NULL DEFAULT '',
  summary TEXT NOT NULL DEFAULT '',
  author TEXT NOT NULL DEFAULT '',
  published_at TEXT,
  tags_json TEXT NOT NULL DEFAULT '[]',
  facets_json TEXT NOT NULL DEFAULT '[]',
  media_metadata_json TEXT NOT NULL DEFAULT '[]',
  retention_tier TEXT NOT NULL CHECK (retention_tier IN ('recall','full_copy')),
  lifecycle_state TEXT NOT NULL CHECK (lifecycle_state IN ('active','tombstone')),
  full_content_version_id TEXT NOT NULL DEFAULT '',
  content_bytes INTEGER NOT NULL DEFAULT 0 CHECK (content_bytes >= 0),
  reason TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS memory_items_identity_digest
  ON memory_items(identity_digest);
CREATE INDEX IF NOT EXISTS memory_items_lifecycle_updated
  ON memory_items(lifecycle_state, updated_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS memory_items_source_updated
  ON memory_items(source, updated_at DESC, id DESC);

CREATE TABLE IF NOT EXISTS memory_identity_aliases (
  source TEXT NOT NULL,
  alias_kind TEXT NOT NULL CHECK (alias_kind IN ('canonical_evidence_key','canonical_permalink','canonical_platform_id','content_fingerprint')),
  alias_value TEXT NOT NULL,
  memory_item_id TEXT NOT NULL,
  created_at TEXT NOT NULL,
  last_seen_at TEXT NOT NULL,
  UNIQUE(source, alias_kind, alias_value, memory_item_id)
);

CREATE INDEX IF NOT EXISTS memory_identity_aliases_lookup
  ON memory_identity_aliases(source, alias_kind, alias_value);
CREATE UNIQUE INDEX IF NOT EXISTS memory_identity_aliases_strong_unique
  ON memory_identity_aliases(source, alias_kind, alias_value)
  WHERE alias_kind IN ('canonical_evidence_key','canonical_permalink','canonical_platform_id');
CREATE INDEX IF NOT EXISTS memory_identity_aliases_item
  ON memory_identity_aliases(memory_item_id, alias_kind);

-- Deleted-memory suppression keeps only keyed per-alias digests. Raw source,
-- URL, evidence key, and content are deliberately absent from this table.
CREATE TABLE IF NOT EXISTS memory_tombstone_aliases (
  memory_item_id TEXT NOT NULL,
  alias_kind TEXT NOT NULL CHECK (alias_kind IN ('canonical_evidence_key','canonical_permalink','canonical_platform_id','content_fingerprint')),
  alias_digest TEXT NOT NULL,
  created_at TEXT NOT NULL,
  UNIQUE(memory_item_id, alias_kind, alias_digest)
);

CREATE INDEX IF NOT EXISTS memory_tombstone_aliases_lookup
  ON memory_tombstone_aliases(alias_kind, alias_digest);
CREATE INDEX IF NOT EXISTS memory_tombstone_aliases_item
  ON memory_tombstone_aliases(memory_item_id, alias_kind);

CREATE TABLE IF NOT EXISTS memory_content_versions (
  id TEXT PRIMARY KEY,
  memory_item_id TEXT NOT NULL,
  version INTEGER NOT NULL CHECK (version >= 1),
  content TEXT NOT NULL DEFAULT '',
  content_fingerprint TEXT NOT NULL DEFAULT '',
  media_metadata_json TEXT NOT NULL DEFAULT '[]',
  content_bytes INTEGER NOT NULL DEFAULT 0 CHECK (content_bytes >= 0),
  captured_at TEXT NOT NULL,
  created_at TEXT NOT NULL,
  released_at TEXT,
  UNIQUE(memory_item_id, version)
);

CREATE INDEX IF NOT EXISTS memory_content_versions_item_created
  ON memory_content_versions(memory_item_id, created_at DESC, version DESC);
CREATE INDEX IF NOT EXISTS memory_content_versions_active
  ON memory_content_versions(memory_item_id, released_at, version DESC);

CREATE TABLE IF NOT EXISTS memory_provenance (
  id TEXT PRIMARY KEY,
  memory_item_id TEXT NOT NULL,
  provenance_kind TEXT NOT NULL CHECK (provenance_kind IN ('captured','explicit_feedback','imported','manual','unknown')),
  source TEXT NOT NULL DEFAULT '',
  canonical_evidence_key TEXT NOT NULL DEFAULT '',
  source_url TEXT NOT NULL DEFAULT '',
  capture_context_json TEXT NOT NULL DEFAULT '{}',
  reason TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS memory_provenance_item_created
  ON memory_provenance(memory_item_id, created_at DESC, id DESC);

CREATE TABLE IF NOT EXISTS memory_actions (
  id TEXT PRIMARY KEY,
  memory_item_id TEXT NOT NULL,
  action TEXT NOT NULL CHECK (action IN ('create_stub','update_stub','keep_full_copy','release_full_copy','read_later','mark_read','import','delete')),
  detail_json TEXT NOT NULL DEFAULT '{}',
  created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS memory_actions_item_created
  ON memory_actions(memory_item_id, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS memory_actions_action_created
  ON memory_actions(action, created_at DESC, id DESC);
`

// memoryRetentionSchemaSQL materializes current retention state separately
// from the append-only memory_actions audit. A resolved claim remains as a
// compact state row so repeated Read later/Done/Keep calls are idempotent,
// while action history is never consulted as current ownership.
const memoryRetentionSchemaSQL = `
CREATE TABLE IF NOT EXISTS memory_retention_claims (
  memory_item_id TEXT NOT NULL,
  claim_kind TEXT NOT NULL CHECK (claim_kind IN ('saved','keep')),
  claimed_at TEXT NOT NULL,
  resolved_at TEXT,
  PRIMARY KEY(memory_item_id, claim_kind)
);

CREATE INDEX IF NOT EXISTS memory_retention_claims_active
  ON memory_retention_claims(claim_kind, resolved_at, claimed_at DESC, memory_item_id);
CREATE INDEX IF NOT EXISTS memory_retention_claims_item
  ON memory_retention_claims(memory_item_id, claim_kind, resolved_at);
`

// memoryRetentionMigrationSQL intentionally omits IF NOT EXISTS. A v13
// database must not silently accept an object with the wrong retention-claim
// definition; the enclosing transaction must fail and preserve schema_version=13.
const memoryRetentionMigrationSQL = `
CREATE TABLE memory_retention_claims (
  memory_item_id TEXT NOT NULL,
  claim_kind TEXT NOT NULL CHECK (claim_kind IN ('saved','keep')),
  claimed_at TEXT NOT NULL,
  resolved_at TEXT,
  PRIMARY KEY(memory_item_id, claim_kind)
);

CREATE INDEX memory_retention_claims_active
  ON memory_retention_claims(claim_kind, resolved_at, claimed_at DESC, memory_item_id);
CREATE INDEX memory_retention_claims_item
  ON memory_retention_claims(memory_item_id, claim_kind, resolved_at);
`

// contentContextFeedbackSchemaSQL stores append-only, pairwise relevance
// decisions. It deliberately does not foreign-key Timeline or Memory rows:
// feedback is learning/audit evidence, while current retrieval still requires
// both authoritative objects to exist and remain eligible.
const contentContextFeedbackSchemaSQL = `
CREATE TABLE IF NOT EXISTS content_context_feedback_events (
  id TEXT PRIMARY KEY,
  timeline_id TEXT NOT NULL,
  context_key TEXT NOT NULL,
  memory_item_id TEXT NOT NULL,
  verdict TEXT NOT NULL CHECK (verdict IN ('relevant','not_relevant','clear')),
  engine_version TEXT NOT NULL,
  result_rank INTEGER NOT NULL CHECK (result_rank >= 1 AND result_rank <= 5),
  match_reason TEXT NOT NULL DEFAULT '',
  supersedes_id TEXT REFERENCES content_context_feedback_events(id) ON DELETE SET NULL,
  created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS content_context_feedback_pair_created
  ON content_context_feedback_events(context_key,memory_item_id,created_at DESC,id DESC);
CREATE INDEX IF NOT EXISTS content_context_feedback_timeline_created
  ON content_context_feedback_events(timeline_id,created_at DESC,id DESC);
`

// The v14-to-v15 migration intentionally omits IF NOT EXISTS so a conflicting
// object cannot be accepted while advancing the schema marker.
const contentContextFeedbackMigrationSQL = `
CREATE TABLE content_context_feedback_events (
  id TEXT PRIMARY KEY,
  timeline_id TEXT NOT NULL,
  context_key TEXT NOT NULL,
  memory_item_id TEXT NOT NULL,
  verdict TEXT NOT NULL CHECK (verdict IN ('relevant','not_relevant','clear')),
  engine_version TEXT NOT NULL,
  result_rank INTEGER NOT NULL CHECK (result_rank >= 1 AND result_rank <= 5),
  match_reason TEXT NOT NULL DEFAULT '',
  supersedes_id TEXT REFERENCES content_context_feedback_events(id) ON DELETE SET NULL,
  created_at TEXT NOT NULL
);

CREATE INDEX content_context_feedback_pair_created
  ON content_context_feedback_events(context_key,memory_item_id,created_at DESC,id DESC);
CREATE INDEX content_context_feedback_timeline_created
  ON content_context_feedback_events(timeline_id,created_at DESC,id DESC);
`

// livingTopicsSchemaSQL stores the bounded manual topic, membership, and
// append-only snapshot boundary. It never references operational session,
// run, Timeline, preference, or knowledge-event tables.
const livingTopicsSchemaSQL = `
CREATE TABLE IF NOT EXISTS living_topics (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  criteria_revision INTEGER NOT NULL DEFAULT 1 CHECK (criteria_revision >= 1),
  aliases_json TEXT NOT NULL DEFAULT '[]',
  include_criteria TEXT NOT NULL DEFAULT '',
  exclude_criteria TEXT NOT NULL DEFAULT '',
  routing_status TEXT NOT NULL DEFAULT 'idle' CHECK (routing_status IN ('idle','pending','running','current','failed')),
  routing_checked_at TEXT,
  routing_last_error TEXT NOT NULL DEFAULT '',
  evidence_seen_at TEXT,
  understanding_status TEXT NOT NULL DEFAULT 'idle' CHECK (understanding_status IN ('idle','pending','running','current','insufficient_evidence','failed')),
  understanding_input_digest TEXT NOT NULL DEFAULT '',
  understanding_checked_at TEXT,
  understanding_trigger TEXT NOT NULL DEFAULT '',
  understanding_last_error TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS living_topics_updated
  ON living_topics(updated_at DESC,id DESC);

CREATE TABLE IF NOT EXISTS living_topic_memberships (
  topic_id TEXT NOT NULL,
  memory_item_id TEXT NOT NULL,
  added_at TEXT NOT NULL,
  origin TEXT NOT NULL DEFAULT 'manual' CHECK (origin IN ('manual','automatic')),
  match_mode TEXT NOT NULL DEFAULT 'manual',
  confidence REAL NOT NULL DEFAULT 1 CHECK (confidence >= 0 AND confidence <= 1),
  reason TEXT NOT NULL DEFAULT '',
  new_evidence INTEGER NOT NULL DEFAULT 0 CHECK (new_evidence IN (0,1)),
  new_evidence_at TEXT,
  move_id TEXT,
  PRIMARY KEY(topic_id,memory_item_id)
);

CREATE INDEX IF NOT EXISTS living_topic_memberships_memory
  ON living_topic_memberships(memory_item_id,topic_id);

CREATE TABLE IF NOT EXISTS living_topic_membership_moves (
  id TEXT PRIMARY KEY,
  memory_item_id TEXT NOT NULL,
  from_topic_id TEXT NOT NULL,
  to_topic_id TEXT NOT NULL,
  source_origin TEXT NOT NULL,
  source_match_mode TEXT NOT NULL,
  source_confidence REAL NOT NULL CHECK (source_confidence >= 0 AND source_confidence <= 1),
  source_reason TEXT NOT NULL DEFAULT '',
  source_added_at TEXT NOT NULL,
  source_new_evidence INTEGER NOT NULL DEFAULT 0 CHECK (source_new_evidence IN (0,1)),
  source_new_evidence_at TEXT,
  source_move_id TEXT,
  target_preexisted INTEGER NOT NULL DEFAULT 0 CHECK (target_preexisted IN (0,1)),
  created_at TEXT NOT NULL,
  undone_at TEXT
);
CREATE INDEX IF NOT EXISTS living_topic_membership_moves_memory_created
  ON living_topic_membership_moves(memory_item_id,created_at DESC,id DESC);

CREATE TABLE IF NOT EXISTS living_topic_feedback_events (
  id TEXT PRIMARY KEY,
  topic_id TEXT NOT NULL,
  memory_item_id TEXT NOT NULL,
  verdict TEXT NOT NULL CHECK (verdict IN ('include','exclude','clear')),
  created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS living_topic_feedback_pair_created
  ON living_topic_feedback_events(topic_id,memory_item_id,created_at DESC,id DESC);

CREATE TABLE IF NOT EXISTS living_topic_routing_jobs (
  id TEXT PRIMARY KEY,
  session_id TEXT NOT NULL,
  timeline_id TEXT NOT NULL UNIQUE,
  status TEXT NOT NULL CHECK (status IN ('pending','running','completed','failed')),
  engine_version TEXT NOT NULL,
  result_json TEXT NOT NULL DEFAULT '[]',
  last_error TEXT NOT NULL DEFAULT '',
  queued_at TEXT NOT NULL,
  started_at TEXT,
  completed_at TEXT
);
CREATE INDEX IF NOT EXISTS living_topic_routing_queue
  ON living_topic_routing_jobs(status,queued_at,id);

CREATE TABLE IF NOT EXISTS living_topic_activation_jobs (
  id TEXT PRIMARY KEY,
  topic_id TEXT NOT NULL,
  criteria_revision INTEGER NOT NULL CHECK (criteria_revision >= 1),
  status TEXT NOT NULL CHECK (status IN ('pending','running','completed','failed')),
  trigger TEXT NOT NULL DEFAULT '',
  result_json TEXT NOT NULL DEFAULT '{}',
  last_error TEXT NOT NULL DEFAULT '',
  queued_at TEXT NOT NULL,
  started_at TEXT,
  completed_at TEXT,
  UNIQUE(topic_id,criteria_revision)
);
CREATE INDEX IF NOT EXISTS living_topic_activation_queue
  ON living_topic_activation_jobs(status,queued_at,id);

CREATE TABLE IF NOT EXISTS living_topic_candidate_evaluations (
  topic_id TEXT NOT NULL,
  memory_item_id TEXT NOT NULL,
  criteria_revision INTEGER NOT NULL CHECK (criteria_revision >= 1),
  status TEXT NOT NULL CHECK (status IN ('suggested','accepted','rejected','not_matched')),
  engine_version TEXT NOT NULL,
  match_mode TEXT NOT NULL DEFAULT '',
  confidence REAL NOT NULL DEFAULT 0 CHECK (confidence >= 0 AND confidence <= 1),
  reason TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  reviewed_at TEXT,
  PRIMARY KEY(topic_id,memory_item_id,criteria_revision)
);
CREATE INDEX IF NOT EXISTS living_topic_candidates_topic_status
  ON living_topic_candidate_evaluations(topic_id,criteria_revision,status,confidence DESC,updated_at DESC,memory_item_id);
CREATE INDEX IF NOT EXISTS living_topic_candidates_memory
  ON living_topic_candidate_evaluations(memory_item_id,topic_id,criteria_revision);

CREATE TABLE IF NOT EXISTS living_topic_snapshots (
  id TEXT PRIMARY KEY,
  topic_id TEXT NOT NULL,
  version INTEGER NOT NULL CHECK (version >= 1),
  status TEXT NOT NULL CHECK (status IN ('ready','insufficient_evidence','no_change')),
  overview TEXT NOT NULL DEFAULT '',
  claims_json TEXT NOT NULL DEFAULT '[]',
  deltas_json TEXT NOT NULL DEFAULT '[]',
  evidence_ids_json TEXT NOT NULL DEFAULT '[]',
  evidence_roles_json TEXT NOT NULL DEFAULT '[]',
  evidence_as_of TEXT NOT NULL DEFAULT '',
  input_digest TEXT NOT NULL,
  contract_version TEXT NOT NULL DEFAULT 'legacy-v1',
  material_change INTEGER NOT NULL DEFAULT 1 CHECK (material_change IN (0,1)),
  coverage_state TEXT NOT NULL DEFAULT 'legacy',
  source_diversity_state TEXT NOT NULL DEFAULT 'unknown' CHECK (source_diversity_state IN ('unknown','single_platform','limited','diverse')),
  source_platform_count INTEGER NOT NULL DEFAULT 0 CHECK (source_platform_count >= 0),
  independent_source_count INTEGER NOT NULL DEFAULT 0 CHECK (independent_source_count >= 0),
  independent_cluster_count INTEGER NOT NULL DEFAULT 0 CHECK (independent_cluster_count >= 0),
  provider TEXT NOT NULL DEFAULT '',
  model TEXT NOT NULL DEFAULT '',
  effort TEXT NOT NULL DEFAULT '',
  duration_ms INTEGER NOT NULL DEFAULT 0 CHECK (duration_ms >= 0),
  usage_json TEXT NOT NULL DEFAULT '{}',
  previous_snapshot_id TEXT,
  created_at TEXT NOT NULL,
  UNIQUE(topic_id,version)
);

CREATE INDEX IF NOT EXISTS living_topic_snapshots_topic_created
  ON living_topic_snapshots(topic_id,created_at DESC,id DESC);

CREATE TABLE IF NOT EXISTS living_topic_understanding_jobs (
  id TEXT PRIMARY KEY,
  topic_id TEXT NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('pending','running','completed','failed')),
  trigger TEXT NOT NULL DEFAULT '',
  outcome TEXT NOT NULL DEFAULT '',
  input_digest TEXT NOT NULL DEFAULT '',
  snapshot_id TEXT,
  last_error TEXT NOT NULL DEFAULT '',
  queued_at TEXT NOT NULL,
  started_at TEXT,
  completed_at TEXT
);
CREATE INDEX IF NOT EXISTS living_topic_understanding_queue
  ON living_topic_understanding_jobs(status,queued_at,id);
CREATE INDEX IF NOT EXISTS living_topic_understanding_topic
  ON living_topic_understanding_jobs(topic_id,queued_at DESC,id DESC);

CREATE TABLE IF NOT EXISTS living_topic_model_invocations (
  id TEXT PRIMARY KEY,
  category TEXT NOT NULL CHECK (category IN ('living_topic_routing','living_topic_understanding')),
  owner_id TEXT NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('completed','failed')),
  provider TEXT NOT NULL,
  model TEXT NOT NULL DEFAULT '',
  model_descriptor_version TEXT NOT NULL DEFAULT '',
  model_maturity TEXT NOT NULL DEFAULT '',
  effort TEXT NOT NULL DEFAULT '',
  duration_ms INTEGER NOT NULL DEFAULT 0 CHECK (duration_ms >= 0),
  caller_latency_ms INTEGER NOT NULL DEFAULT 0 CHECK (caller_latency_ms >= 0),
  queue_wait_ms INTEGER NOT NULL DEFAULT 0 CHECK (queue_wait_ms >= 0),
  provider_execution_ms INTEGER NOT NULL DEFAULT 0 CHECK (provider_execution_ms >= 0),
  response_total_ms INTEGER NOT NULL DEFAULT 0 CHECK (response_total_ms >= 0),
  input_tokens INTEGER,
  cached_input_tokens INTEGER,
  output_tokens INTEGER,
  reasoning_output_tokens INTEGER,
  created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS living_topic_model_invocations_category_created
  ON living_topic_model_invocations(category,created_at,id);
`

// A v15 database must fail closed when any canonical object already exists
// with an incompatible definition.
const livingTopicsMigrationSQL = `
CREATE TABLE living_topics (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE INDEX living_topics_updated ON living_topics(updated_at DESC,id DESC);
CREATE TABLE living_topic_memberships (
  topic_id TEXT NOT NULL,
  memory_item_id TEXT NOT NULL,
  added_at TEXT NOT NULL,
  PRIMARY KEY(topic_id,memory_item_id)
);
CREATE INDEX living_topic_memberships_memory ON living_topic_memberships(memory_item_id,topic_id);
CREATE TABLE living_topic_snapshots (
  id TEXT PRIMARY KEY,
  topic_id TEXT NOT NULL,
  version INTEGER NOT NULL CHECK (version >= 1),
  status TEXT NOT NULL CHECK (status IN ('ready','insufficient_evidence','no_change')),
  overview TEXT NOT NULL DEFAULT '',
  claims_json TEXT NOT NULL DEFAULT '[]',
  deltas_json TEXT NOT NULL DEFAULT '[]',
  evidence_ids_json TEXT NOT NULL DEFAULT '[]',
  input_digest TEXT NOT NULL,
  provider TEXT NOT NULL DEFAULT '',
  model TEXT NOT NULL DEFAULT '',
  effort TEXT NOT NULL DEFAULT '',
  duration_ms INTEGER NOT NULL DEFAULT 0 CHECK (duration_ms >= 0),
  usage_json TEXT NOT NULL DEFAULT '{}',
  previous_snapshot_id TEXT,
  created_at TEXT NOT NULL,
  UNIQUE(topic_id,version)
);
CREATE INDEX living_topic_snapshots_topic_created ON living_topic_snapshots(topic_id,created_at DESC,id DESC);
`

const livingTopicsRoutingMigrationSQL = `
ALTER TABLE living_topics ADD COLUMN description TEXT NOT NULL DEFAULT '';
ALTER TABLE living_topic_memberships ADD COLUMN origin TEXT NOT NULL DEFAULT 'manual' CHECK (origin IN ('manual','automatic'));
ALTER TABLE living_topic_memberships ADD COLUMN match_mode TEXT NOT NULL DEFAULT 'manual';
ALTER TABLE living_topic_memberships ADD COLUMN confidence REAL NOT NULL DEFAULT 1 CHECK (confidence >= 0 AND confidence <= 1);
ALTER TABLE living_topic_memberships ADD COLUMN reason TEXT NOT NULL DEFAULT '';
CREATE TABLE living_topic_feedback_events (
  id TEXT PRIMARY KEY,
  topic_id TEXT NOT NULL,
  memory_item_id TEXT NOT NULL,
  verdict TEXT NOT NULL CHECK (verdict IN ('include','exclude')),
  created_at TEXT NOT NULL
);
CREATE INDEX living_topic_feedback_pair_created ON living_topic_feedback_events(topic_id,memory_item_id,created_at DESC,id DESC);
CREATE TABLE living_topic_routing_jobs (
  id TEXT PRIMARY KEY,
  session_id TEXT NOT NULL,
  timeline_id TEXT NOT NULL UNIQUE,
  status TEXT NOT NULL CHECK (status IN ('pending','running','completed','failed')),
  engine_version TEXT NOT NULL,
  result_json TEXT NOT NULL DEFAULT '[]',
  last_error TEXT NOT NULL DEFAULT '',
  queued_at TEXT NOT NULL,
  started_at TEXT,
  completed_at TEXT
);
CREATE INDEX living_topic_routing_queue ON living_topic_routing_jobs(status,queued_at,id);
`

const livingTopicsUnderstandingMigrationSQL = `
ALTER TABLE living_topics ADD COLUMN understanding_status TEXT NOT NULL DEFAULT 'idle' CHECK (understanding_status IN ('idle','pending','running','current','insufficient_evidence','failed'));
ALTER TABLE living_topics ADD COLUMN understanding_input_digest TEXT NOT NULL DEFAULT '';
ALTER TABLE living_topics ADD COLUMN understanding_checked_at TEXT;
ALTER TABLE living_topics ADD COLUMN understanding_trigger TEXT NOT NULL DEFAULT '';
ALTER TABLE living_topics ADD COLUMN understanding_last_error TEXT NOT NULL DEFAULT '';
CREATE TABLE living_topic_understanding_jobs (
  id TEXT PRIMARY KEY,
  topic_id TEXT NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('pending','running','completed','failed')),
  trigger TEXT NOT NULL DEFAULT '',
  outcome TEXT NOT NULL DEFAULT '',
  input_digest TEXT NOT NULL DEFAULT '',
  snapshot_id TEXT,
  last_error TEXT NOT NULL DEFAULT '',
  queued_at TEXT NOT NULL,
  started_at TEXT,
  completed_at TEXT
);
CREATE INDEX living_topic_understanding_queue ON living_topic_understanding_jobs(status,queued_at,id);
CREATE INDEX living_topic_understanding_topic ON living_topic_understanding_jobs(topic_id,queued_at DESC,id DESC);
UPDATE living_topics SET
  understanding_status=CASE
    WHEN EXISTS (SELECT 1 FROM living_topic_snapshots s WHERE s.topic_id=living_topics.id AND s.status IN ('ready','no_change')) THEN 'current'
    WHEN EXISTS (SELECT 1 FROM living_topic_snapshots s WHERE s.topic_id=living_topics.id AND s.status='insufficient_evidence') THEN 'insufficient_evidence'
    ELSE 'idle'
  END,
  understanding_input_digest=COALESCE((SELECT s.input_digest FROM living_topic_snapshots s WHERE s.topic_id=living_topics.id ORDER BY s.version DESC LIMIT 1),''),
  understanding_checked_at=(SELECT s.created_at FROM living_topic_snapshots s WHERE s.topic_id=living_topics.id ORDER BY s.version DESC LIMIT 1),
  understanding_trigger=CASE WHEN EXISTS (SELECT 1 FROM living_topic_snapshots s WHERE s.topic_id=living_topics.id) THEN 'migration' ELSE '' END;
`

// Schema 22 adds a content-free invocation ledger for asynchronous Living
// Topic routing and understanding. Historical calls whose receipts were not
// retained remain unknown instead of being reconstructed as zero usage.
const livingTopicsModelUsageMigrationSQL = `
CREATE TABLE living_topic_model_invocations (
  id TEXT PRIMARY KEY,
  category TEXT NOT NULL CHECK (category IN ('living_topic_routing','living_topic_understanding')),
  owner_id TEXT NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('completed','failed')),
  provider TEXT NOT NULL,
  model TEXT NOT NULL DEFAULT '',
  model_descriptor_version TEXT NOT NULL DEFAULT '',
  model_maturity TEXT NOT NULL DEFAULT '',
  effort TEXT NOT NULL DEFAULT '',
  duration_ms INTEGER NOT NULL DEFAULT 0 CHECK (duration_ms >= 0),
  caller_latency_ms INTEGER NOT NULL DEFAULT 0 CHECK (caller_latency_ms >= 0),
  queue_wait_ms INTEGER NOT NULL DEFAULT 0 CHECK (queue_wait_ms >= 0),
  provider_execution_ms INTEGER NOT NULL DEFAULT 0 CHECK (provider_execution_ms >= 0),
  response_total_ms INTEGER NOT NULL DEFAULT 0 CHECK (response_total_ms >= 0),
  input_tokens INTEGER,
  cached_input_tokens INTEGER,
  output_tokens INTEGER,
  reasoning_output_tokens INTEGER,
  created_at TEXT NOT NULL
);
CREATE INDEX living_topic_model_invocations_category_created
  ON living_topic_model_invocations(category,created_at,id);
INSERT INTO living_topic_model_invocations(
  id,category,owner_id,status,provider,model,model_descriptor_version,model_maturity,effort,
  duration_ms,caller_latency_ms,queue_wait_ms,provider_execution_ms,response_total_ms,
  input_tokens,cached_input_tokens,output_tokens,reasoning_output_tokens,created_at
)
SELECT
  'topic_snapshot_usage:' || id,'living_topic_understanding',topic_id,'completed',provider,model,
  COALESCE(json_extract(usage_json,'$.modelDescriptorVersion'),''),
  COALESCE(json_extract(usage_json,'$.modelMaturity'),''),effort,
  duration_ms,COALESCE(json_extract(usage_json,'$.callerLatencyMs'),duration_ms),
  COALESCE(json_extract(usage_json,'$.queueWaitMs'),0),
  COALESCE(json_extract(usage_json,'$.providerExecutionMs'),0),
  COALESCE(json_extract(usage_json,'$.responseTotalMs'),0),
  json_extract(usage_json,'$.inputTokens'),json_extract(usage_json,'$.cachedInputTokens'),
  json_extract(usage_json,'$.outputTokens'),json_extract(usage_json,'$.reasoningOutputTokens'),created_at
FROM living_topic_snapshots
WHERE provider<>'' AND model<>'';
`

// Schema 23 separates the replaceable current projection from material
// history without rewriting legacy snapshots. Every successful V2 evaluation
// is retained as an auditable projection; only material_change rows appear in
// semantic history. Existing topics are lazily rebaselined from active
// evidence and legacy prose is never used as synthesis input.
const livingTopicsCurrentProjectionMigrationSQL = `
UPDATE living_topics SET understanding_status='pending',understanding_input_digest='',understanding_trigger='migration_rebaseline',understanding_last_error='';
INSERT INTO living_topic_understanding_jobs(id,topic_id,status,trigger,queued_at)
SELECT 'topic_understanding_rebaseline:' || id,id,'pending','migration_rebaseline',strftime('%Y-%m-%dT%H:%M:%fZ','now')
FROM living_topics
WHERE NOT EXISTS (
  SELECT 1 FROM living_topic_understanding_jobs j
  WHERE j.topic_id=living_topics.id AND j.status IN ('pending','running')
);
`

// The v18-to-v19 migration adds bounded local topic activation and a
// per-criteria-revision candidate ledger. Feedback is rebuilt transactionally
// so Undo can append a neutral clear event without rewriting history.
const livingTopicsActivationMigrationSQL = `
ALTER TABLE living_topics ADD COLUMN criteria_revision INTEGER NOT NULL DEFAULT 1 CHECK (criteria_revision >= 1);
ALTER TABLE living_topics ADD COLUMN aliases_json TEXT NOT NULL DEFAULT '[]';
ALTER TABLE living_topics ADD COLUMN include_criteria TEXT NOT NULL DEFAULT '';
ALTER TABLE living_topics ADD COLUMN exclude_criteria TEXT NOT NULL DEFAULT '';
ALTER TABLE living_topics ADD COLUMN routing_status TEXT NOT NULL DEFAULT 'idle' CHECK (routing_status IN ('idle','pending','running','current','failed'));
ALTER TABLE living_topics ADD COLUMN routing_checked_at TEXT;
ALTER TABLE living_topics ADD COLUMN routing_last_error TEXT NOT NULL DEFAULT '';
DROP INDEX living_topic_feedback_pair_created;
ALTER TABLE living_topic_feedback_events RENAME TO living_topic_feedback_events_v18;
CREATE TABLE living_topic_feedback_events (
  id TEXT PRIMARY KEY,
  topic_id TEXT NOT NULL,
  memory_item_id TEXT NOT NULL,
  verdict TEXT NOT NULL CHECK (verdict IN ('include','exclude','clear')),
  created_at TEXT NOT NULL
);
INSERT INTO living_topic_feedback_events(id,topic_id,memory_item_id,verdict,created_at)
 SELECT id,topic_id,memory_item_id,verdict,created_at FROM living_topic_feedback_events_v18;
DROP TABLE living_topic_feedback_events_v18;
CREATE INDEX living_topic_feedback_pair_created ON living_topic_feedback_events(topic_id,memory_item_id,created_at DESC,id DESC);
CREATE TABLE living_topic_activation_jobs (
  id TEXT PRIMARY KEY,
  topic_id TEXT NOT NULL,
  criteria_revision INTEGER NOT NULL CHECK (criteria_revision >= 1),
  status TEXT NOT NULL CHECK (status IN ('pending','running','completed','failed')),
  trigger TEXT NOT NULL DEFAULT '',
  result_json TEXT NOT NULL DEFAULT '{}',
  last_error TEXT NOT NULL DEFAULT '',
  queued_at TEXT NOT NULL,
  started_at TEXT,
  completed_at TEXT,
  UNIQUE(topic_id,criteria_revision)
);
CREATE INDEX living_topic_activation_queue ON living_topic_activation_jobs(status,queued_at,id);
CREATE TABLE living_topic_candidate_evaluations (
  topic_id TEXT NOT NULL,
  memory_item_id TEXT NOT NULL,
  criteria_revision INTEGER NOT NULL CHECK (criteria_revision >= 1),
  status TEXT NOT NULL CHECK (status IN ('suggested','accepted','rejected','not_matched')),
  engine_version TEXT NOT NULL,
  match_mode TEXT NOT NULL DEFAULT '',
  confidence REAL NOT NULL DEFAULT 0 CHECK (confidence >= 0 AND confidence <= 1),
  reason TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  reviewed_at TEXT,
  PRIMARY KEY(topic_id,memory_item_id,criteria_revision)
);
CREATE INDEX living_topic_candidates_topic_status ON living_topic_candidate_evaluations(topic_id,criteria_revision,status,confidence DESC,updated_at DESC,memory_item_id);
CREATE INDEX living_topic_candidates_memory ON living_topic_candidate_evaluations(memory_item_id,topic_id,criteria_revision);
INSERT INTO living_topic_activation_jobs(id,topic_id,criteria_revision,status,trigger,queued_at)
 SELECT 'topic_activation_' || lower(hex(randomblob(16))),id,criteria_revision,'pending','migration',strftime('%Y-%m-%dT%H:%M:%fZ','now') FROM living_topics;
UPDATE living_topics SET routing_status='pending' WHERE EXISTS (SELECT 1 FROM living_topic_activation_jobs j WHERE j.topic_id=living_topics.id);
`

// The v19-to-v20 migration adds durable in-app notification state. Existing
// topic evidence is treated as already seen; only later automatic membership
// receives an unread marker.
const livingTopicsNewEvidenceMigrationSQL = `
ALTER TABLE living_topics ADD COLUMN evidence_seen_at TEXT;
ALTER TABLE living_topic_memberships ADD COLUMN new_evidence INTEGER NOT NULL DEFAULT 0 CHECK (new_evidence IN (0,1));
ALTER TABLE living_topic_memberships ADD COLUMN new_evidence_at TEXT;
`

// The v20-to-v21 migration makes cross-topic corrections reversible without
// changing Personal Memory ownership. A move receipt preserves the exact
// source membership while move_id prevents Undo from deleting a target the
// user subsequently claimed independently.
const livingTopicsMembershipMoveMigrationSQL = `
ALTER TABLE living_topic_memberships ADD COLUMN move_id TEXT;
CREATE TABLE living_topic_membership_moves (
  id TEXT PRIMARY KEY,
  memory_item_id TEXT NOT NULL,
  from_topic_id TEXT NOT NULL,
  to_topic_id TEXT NOT NULL,
  source_origin TEXT NOT NULL,
  source_match_mode TEXT NOT NULL,
  source_confidence REAL NOT NULL CHECK (source_confidence >= 0 AND source_confidence <= 1),
  source_reason TEXT NOT NULL DEFAULT '',
  source_added_at TEXT NOT NULL,
  source_new_evidence INTEGER NOT NULL DEFAULT 0 CHECK (source_new_evidence IN (0,1)),
  source_new_evidence_at TEXT,
  source_move_id TEXT,
  target_preexisted INTEGER NOT NULL DEFAULT 0 CHECK (target_preexisted IN (0,1)),
  created_at TEXT NOT NULL,
  undone_at TEXT
);
CREATE INDEX living_topic_membership_moves_memory_created
  ON living_topic_membership_moves(memory_item_id,created_at DESC,id DESC);
`

// memorySearchSchemaSQL is a local FTS5 index over active Personal Memory
// fields. It intentionally stores the item id as an unindexed lookup value;
// lifecycle state and public filtering remain authoritative in memory_items.
// The index is rebuilt transactionally on every memory lifecycle mutation.
const memorySearchSchemaSQL = `
CREATE VIRTUAL TABLE IF NOT EXISTS memory_search_fts USING fts5(
  memory_item_id UNINDEXED,
  title,
  summary,
  author,
  tags,
  facets,
  full_content,
  tokenize='unicode61'
);
`

// memorySearchMigrationSQL intentionally omits IF NOT EXISTS. A v12
// database must not silently accept an object with the wrong definition under
// the canonical FTS name; the enclosing transaction must fail and preserve
// schema_version=12 instead.
const memorySearchMigrationSQL = `
CREATE VIRTUAL TABLE memory_search_fts USING fts5(
  memory_item_id UNINDEXED,
  title,
  summary,
  author,
  tags,
  facets,
  full_content,
  tokenize='unicode61'
);
`

const schemaSQL = `
PRAGMA foreign_keys = ON;
PRAGMA journal_mode = WAL;
PRAGMA synchronous = NORMAL;
PRAGMA busy_timeout = 5000;

CREATE TABLE IF NOT EXISTS meta (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS settings (
  key TEXT PRIMARY KEY,
  value_json TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS source_definitions (
  id TEXT PRIMARY KEY,
  display_name TEXT NOT NULL,
  ordinal INTEGER NOT NULL UNIQUE CHECK (ordinal >= 0),
  enabled INTEGER NOT NULL CHECK (enabled IN (0,1))
);

CREATE TABLE IF NOT EXISTS sessions (
  id TEXT PRIMARY KEY,
  intent TEXT NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('queued','running','completed','partial','failed','cancelled')),
  active_source TEXT REFERENCES source_definitions(id),
  max_items_per_source INTEGER NOT NULL CHECK (max_items_per_source BETWEEN 1 AND 15),
  max_items_total INTEGER NOT NULL CHECK (max_items_total BETWEEN 1 AND 30),
  created_at TEXT NOT NULL,
  started_at TEXT,
  completed_at TEXT,
  coverage_json TEXT NOT NULL DEFAULT '{}',
  error_json TEXT
);

CREATE INDEX IF NOT EXISTS sessions_status_created ON sessions(status, created_at DESC);

CREATE TABLE IF NOT EXISTS auto_update_batches (
  session_id TEXT PRIMARY KEY REFERENCES sessions(id) ON DELETE CASCADE,
  state TEXT NOT NULL CHECK (state IN ('preparing','prepared','visible','expired')),
  created_at TEXT NOT NULL,
  prepared_at TEXT,
  revealed_at TEXT,
  expires_at TEXT
);

CREATE INDEX IF NOT EXISTS auto_update_batches_state_prepared
  ON auto_update_batches(state, prepared_at);

CREATE TABLE IF NOT EXISTS auto_update_state (
  id INTEGER PRIMARY KEY CHECK (id = 1),
  last_ui_access_at TEXT,
  last_attempt_at TEXT,
  last_success_at TEXT,
  last_error TEXT NOT NULL DEFAULT ''
);

INSERT OR IGNORE INTO auto_update_state(id) VALUES(1);

CREATE TABLE IF NOT EXISTS runs (
  id TEXT PRIMARY KEY,
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  source TEXT NOT NULL REFERENCES source_definitions(id),
  ordinal INTEGER NOT NULL CHECK (ordinal >= 0),
  status TEXT NOT NULL CHECK (status IN ('queued','waiting_for_bridge','reasoning','completed','failed','cancelled')),
  stage TEXT NOT NULL,
  created_at TEXT NOT NULL,
  started_at TEXT,
  completed_at TEXT,
  summary TEXT NOT NULL DEFAULT '',
  coverage_json TEXT NOT NULL DEFAULT '{}',
  error_json TEXT,
  UNIQUE(session_id, source),
  UNIQUE(session_id, ordinal)
);

CREATE INDEX IF NOT EXISTS runs_session_ordinal ON runs(session_id, ordinal);
CREATE INDEX IF NOT EXISTS runs_status_created ON runs(status, created_at);

CREATE TABLE IF NOT EXISTS x_daily_account_checks (
  run_id TEXT PRIMARY KEY REFERENCES runs(id) ON DELETE CASCADE,
  reader_source TEXT NOT NULL CHECK (reader_source IN ('main','dedicated','unknown')),
  outcome TEXT NOT NULL CHECK (outcome IN ('matched','mismatched','unverified')),
  CHECK (reader_source != 'unknown' OR outcome = 'unverified')
);

CREATE TABLE IF NOT EXISTS bridge_commands (
  id TEXT PRIMARY KEY,
  run_id TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
  type TEXT NOT NULL CHECK (type IN ('collect_visible','release_capture')),
  status TEXT NOT NULL CHECK (status IN ('queued','claimed','completed','failed','cancelled')),
  payload_json TEXT NOT NULL,
  claimed_by TEXT,
  created_at TEXT NOT NULL,
  claimed_at TEXT,
  completed_at TEXT,
  error_json TEXT
);

CREATE INDEX IF NOT EXISTS bridge_commands_run_status ON bridge_commands(run_id, status, created_at);

CREATE TABLE IF NOT EXISTS progressive_evaluations (
 run_id TEXT PRIMARY KEY REFERENCES runs(id) ON DELETE CASCADE,
 result_json TEXT
);
CREATE TABLE IF NOT EXISTS observations (
  id TEXT PRIMARY KEY,
  run_id TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
  command_id TEXT NOT NULL UNIQUE REFERENCES bridge_commands(id) ON DELETE CASCADE,
  source TEXT NOT NULL REFERENCES source_definitions(id),
  observation_json TEXT NOT NULL,
  captured_at TEXT NOT NULL,
  created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS observations_run_created ON observations(run_id, created_at);

CREATE TABLE IF NOT EXISTS capture_surface_events (
  id TEXT PRIMARY KEY,
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  run_id TEXT REFERENCES runs(id) ON DELETE CASCADE,
  source TEXT REFERENCES source_definitions(id),
  event TEXT NOT NULL CHECK (event IN (
    'created','reused','release_requested','released',
    'preserved_user_owned','focus_intervention','reconciled','native_trace'
  )),
  outcome TEXT NOT NULL DEFAULT '',
  detail_json TEXT NOT NULL DEFAULT '{}',
  occurred_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS capture_surface_events_run_occurred
  ON capture_surface_events(run_id, occurred_at);
CREATE INDEX IF NOT EXISTS capture_surface_events_session_source
  ON capture_surface_events(session_id, source, occurred_at);

CREATE TABLE IF NOT EXISTS content_continuity (
  source TEXT NOT NULL REFERENCES source_definitions(id),
  evidence_key TEXT NOT NULL,
  content_fingerprint TEXT NOT NULL,
  context_fingerprint TEXT NOT NULL DEFAULT '',
  engagement_score INTEGER NOT NULL DEFAULT 0 CHECK (engagement_score >= 0),
  first_seen_at TEXT NOT NULL,
  last_seen_at TEXT NOT NULL,
  last_run_id TEXT NOT NULL,
  seen_count INTEGER NOT NULL CHECK (seen_count >= 1),
  PRIMARY KEY(source,evidence_key)
);

CREATE INDEX IF NOT EXISTS content_continuity_last_seen
  ON content_continuity(last_seen_at);

CREATE TABLE IF NOT EXISTS content_identity_aliases (
  source TEXT NOT NULL REFERENCES source_definitions(id),
  identity_fingerprint TEXT NOT NULL,
  canonical_evidence_key TEXT NOT NULL,
  canonical_platform_id TEXT NOT NULL DEFAULT '',
  canonical_permalink TEXT NOT NULL DEFAULT '',
  canonical_content_kind TEXT NOT NULL DEFAULT '',
  canonical_published_at TEXT NOT NULL DEFAULT '',
  ambiguous INTEGER NOT NULL DEFAULT 0 CHECK (ambiguous IN (0,1)),
  first_seen_at TEXT NOT NULL,
  last_seen_at TEXT NOT NULL,
  last_run_id TEXT NOT NULL,
  seen_count INTEGER NOT NULL CHECK (seen_count >= 1),
  PRIMARY KEY(source,identity_fingerprint)
);

CREATE INDEX IF NOT EXISTS content_identity_aliases_last_seen
  ON content_identity_aliases(last_seen_at);

CREATE TABLE IF NOT EXISTS content_continuity_occurrences (
  run_id TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
  evidence_key TEXT NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('fresh','resurfaced_unchanged','resurfaced_changed','resurfaced_after_cooldown')),
  action TEXT NOT NULL CHECK (action IN ('evaluate','fail_fast')),
  previous_seen_at TEXT,
  observed_at TEXT NOT NULL,
  reason TEXT NOT NULL,
  PRIMARY KEY(run_id,evidence_key)
);

CREATE INDEX IF NOT EXISTS content_continuity_occurrences_status
  ON content_continuity_occurrences(run_id,status,action);

CREATE TABLE IF NOT EXISTS run_stage_timings (
  run_id TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
  stage TEXT NOT NULL CHECK (stage IN ('captured','evaluated','selected','added')),
  duration_ms INTEGER NOT NULL CHECK (duration_ms >= 0),
  completed_at TEXT NOT NULL,
  PRIMARY KEY(run_id,stage)
);

CREATE TABLE IF NOT EXISTS reasoning_invocations (
  id TEXT PRIMARY KEY,
  run_id TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
  phase TEXT NOT NULL CHECK (phase IN ('acquisition_planning','candidate_evaluation')),
  provider TEXT NOT NULL,
  model TEXT NOT NULL,
  model_descriptor_version TEXT NOT NULL DEFAULT '',
  model_maturity TEXT NOT NULL DEFAULT '',
  effort TEXT NOT NULL,
  duration_ms INTEGER NOT NULL CHECK (duration_ms >= 0),
  caller_latency_ms INTEGER NOT NULL DEFAULT 0 CHECK (caller_latency_ms >= 0),
  queue_wait_ms INTEGER NOT NULL DEFAULT 0 CHECK (queue_wait_ms >= 0),
  provider_execution_ms INTEGER NOT NULL DEFAULT 0 CHECK (provider_execution_ms >= 0),
  response_total_ms INTEGER NOT NULL DEFAULT 0 CHECK (response_total_ms >= 0),
  status TEXT NOT NULL CHECK (status IN ('completed','failed','cancelled')),
  input_tokens INTEGER,
  cached_input_tokens INTEGER,
  output_tokens INTEGER,
  reasoning_output_tokens INTEGER,
  created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS reasoning_run_created ON reasoning_invocations(run_id, created_at);

CREATE TABLE IF NOT EXISTS candidate_assessments (
  run_id TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
  evidence_key TEXT NOT NULL,
  source TEXT NOT NULL REFERENCES source_definitions(id),
  assessment_json TEXT NOT NULL,
  item_json TEXT NOT NULL DEFAULT '{}',
  base_score REAL NOT NULL,
  preference_score REAL NOT NULL,
  final_score REAL NOT NULL,
  selected INTEGER NOT NULL CHECK (selected IN (0,1)),
  created_at TEXT NOT NULL,
  PRIMARY KEY(run_id, evidence_key)
);

CREATE TABLE IF NOT EXISTS timeline_items (
  id TEXT PRIMARY KEY,
  session_id TEXT NOT NULL,
  run_id TEXT NOT NULL,
  source TEXT NOT NULL REFERENCES source_definitions(id),
  evidence_key TEXT NOT NULL,
  rank INTEGER NOT NULL CHECK (rank >= 0),
  item_json TEXT NOT NULL,
  assessment_json TEXT NOT NULL,
  coverage_json TEXT NOT NULL DEFAULT '{}',
  origin_status TEXT NOT NULL DEFAULT 'unavailable',
  presentation TEXT NOT NULL DEFAULT '',
  presented_at TEXT,
  batch_state TEXT NOT NULL DEFAULT '',
  evidence_snapshot_json TEXT,
  created_at TEXT NOT NULL,
  UNIQUE(run_id, evidence_key)
);

CREATE INDEX IF NOT EXISTS timeline_session_rank ON timeline_items(session_id, rank);
CREATE INDEX IF NOT EXISTS timeline_created ON timeline_items(created_at DESC);
CREATE INDEX IF NOT EXISTS timeline_presented ON timeline_items(presented_at DESC);

CREATE TABLE IF NOT EXISTS ai_assessments (
  id TEXT PRIMARY KEY,
  timeline_id TEXT NOT NULL REFERENCES timeline_items(id) ON DELETE CASCADE,
  session_id TEXT NOT NULL,
  stage TEXT NOT NULL CHECK (stage IN ('fast','deep')),
  status TEXT NOT NULL CHECK (status IN ('strong_signals','insufficient_evidence','no_signal_detected','conflicting_evidence')),
  confidence_band TEXT NOT NULL CHECK (confidence_band IN ('low','medium','high')),
  evidence_json TEXT NOT NULL DEFAULT '[]',
  assessed_object TEXT NOT NULL CHECK (assessed_object IN ('social_post')),
  signal_scope TEXT NOT NULL CHECK (signal_scope IN ('social_post','quoted_post','external_artifact','attached_media','none','mixed')),
  provider TEXT NOT NULL,
  detector_version TEXT NOT NULL,
  content_fingerprint TEXT NOT NULL DEFAULT '',
  rationale TEXT NOT NULL DEFAULT '',
  supersedes_id TEXT REFERENCES ai_assessments(id),
  created_at TEXT NOT NULL,
  undone_at TEXT
);

CREATE INDEX IF NOT EXISTS ai_assessments_timeline_created ON ai_assessments(timeline_id, created_at, id);
CREATE INDEX IF NOT EXISTS ai_assessments_session_stage ON ai_assessments(session_id, stage, created_at);
CREATE INDEX IF NOT EXISTS ai_assessments_fingerprint ON ai_assessments(content_fingerprint, stage, created_at);

CREATE TABLE IF NOT EXISTS ai_feedback_events (
  id TEXT PRIMARY KEY,
  timeline_id TEXT NOT NULL,
  session_id TEXT NOT NULL,
  source TEXT NOT NULL REFERENCES source_definitions(id),
  target_type TEXT NOT NULL CHECK (target_type IN ('post','media','quote','account')),
  target_key TEXT NOT NULL,
  verdict TEXT NOT NULL CHECK (verdict IN ('ai','not_ai','unsure','clear')),
  signal_scope TEXT NOT NULL CHECK (signal_scope IN ('social_post','attached_media','quoted_post','author_account')),
  reason TEXT NOT NULL DEFAULT '' CHECK (reason IN ('','author_disclosed_ai','platform_label','content_credentials','account_identifies_as_agent','repeated_automated_pattern','signal_applies_to_another_object','known_human_authored','insufficient_evidence')),
  supersedes_id TEXT REFERENCES ai_feedback_events(id) ON DELETE SET NULL,
  created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS ai_feedback_target_created
  ON ai_feedback_events(target_type,target_key,created_at DESC,id DESC);
CREATE INDEX IF NOT EXISTS ai_feedback_timeline_created
  ON ai_feedback_events(timeline_id,created_at DESC,id DESC);
CREATE INDEX IF NOT EXISTS ai_feedback_session_created
  ON ai_feedback_events(session_id,created_at DESC,id DESC);

CREATE TABLE IF NOT EXISTS ai_detection_jobs (
  id TEXT PRIMARY KEY,
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  status TEXT NOT NULL CHECK (status IN ('queued','running','completed','failed','cancelled')),
  provider TEXT NOT NULL,
  model TEXT NOT NULL,
  model_descriptor_version TEXT NOT NULL DEFAULT '',
  model_maturity TEXT NOT NULL DEFAULT '',
  effort TEXT NOT NULL,
  candidate_count INTEGER NOT NULL CHECK (candidate_count >= 0),
  duration_ms INTEGER NOT NULL DEFAULT 0 CHECK (duration_ms >= 0),
  caller_latency_ms INTEGER NOT NULL DEFAULT 0 CHECK (caller_latency_ms >= 0),
  queue_wait_ms INTEGER NOT NULL DEFAULT 0 CHECK (queue_wait_ms >= 0),
  provider_execution_ms INTEGER NOT NULL DEFAULT 0 CHECK (provider_execution_ms >= 0),
  response_total_ms INTEGER NOT NULL DEFAULT 0 CHECK (response_total_ms >= 0),
  input_tokens INTEGER,
  cached_input_tokens INTEGER,
  output_tokens INTEGER,
  reasoning_output_tokens INTEGER,
  error TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  started_at TEXT,
  completed_at TEXT
);

CREATE INDEX IF NOT EXISTS ai_detection_jobs_status_created ON ai_detection_jobs(status, created_at);

CREATE TABLE IF NOT EXISTS media_provenance_assessments (
  id TEXT PRIMARY KEY,
  timeline_id TEXT NOT NULL REFERENCES timeline_items(id) ON DELETE CASCADE,
  session_id TEXT NOT NULL,
  source TEXT NOT NULL REFERENCES source_definitions(id),
  media_index INTEGER NOT NULL CHECK (media_index >= 0),
  media_kind TEXT NOT NULL CHECK (media_kind IN ('image')),
  target_url TEXT NOT NULL,
  target_url_hash TEXT NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('queued','running','completed','failed','cancelled')),
  manifest_state TEXT NOT NULL CHECK (manifest_state IN ('pending','no_manifest','valid','invalid','unsupported','unavailable')),
  trust_state TEXT NOT NULL CHECK (trust_state IN ('pending','not_applicable','not_evaluated','trusted','untrusted')),
  ai_origin TEXT NOT NULL CHECK (ai_origin IN ('unknown','none','generated','edited')),
  evidence_json TEXT NOT NULL DEFAULT '[]',
  asset_sha256 TEXT NOT NULL DEFAULT '',
  provider TEXT NOT NULL,
  verifier_version TEXT NOT NULL,
  rationale TEXT NOT NULL DEFAULT '',
  duration_ms INTEGER NOT NULL DEFAULT 0 CHECK (duration_ms >= 0),
  error TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  started_at TEXT,
  completed_at TEXT,
  UNIQUE(timeline_id,target_url_hash,verifier_version)
);

CREATE INDEX IF NOT EXISTS media_provenance_status_created
  ON media_provenance_assessments(status, created_at);
CREATE INDEX IF NOT EXISTS media_provenance_timeline_completed
  ON media_provenance_assessments(timeline_id, completed_at);

CREATE TABLE IF NOT EXISTS media_recaptures (
  id TEXT PRIMARY KEY,
  timeline_id TEXT NOT NULL REFERENCES timeline_items(id) ON DELETE CASCADE,
  source TEXT NOT NULL REFERENCES source_definitions(id),
  target_url TEXT NOT NULL,
  evidence_key TEXT NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('queued','claimed','completed','failed')),
  outcome TEXT NOT NULL DEFAULT '',
  payload_json TEXT NOT NULL,
  result_json TEXT,
  claimed_by TEXT,
  created_at TEXT NOT NULL,
  claimed_at TEXT,
  completed_at TEXT,
  error_json TEXT
);

CREATE UNIQUE INDEX IF NOT EXISTS media_recaptures_one_active
  ON media_recaptures(timeline_id) WHERE status IN ('queued','claimed');

-- Media-only social posts are held here until a pixel-capable evaluator is
-- available. The queue is source-scoped and intentionally independent from
-- Inbox presentation: Inbox only projects these durable states.
CREATE TABLE IF NOT EXISTS vision_evaluation_jobs (
  id TEXT PRIMARY KEY,
  run_id TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  source TEXT NOT NULL REFERENCES source_definitions(id),
  evidence_key TEXT NOT NULL,
  canonical_identity TEXT NOT NULL,
  media_fingerprint TEXT NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('pending','deferred','evaluating','retry_wait','ready','failed')),
  reason TEXT NOT NULL DEFAULT '',
  attempt_count INTEGER NOT NULL DEFAULT 0 CHECK (attempt_count >= 0 AND attempt_count <= 2),
  queued_at TEXT NOT NULL,
  next_attempt_at TEXT,
  last_error TEXT NOT NULL DEFAULT '',
  candidate_json TEXT NOT NULL DEFAULT '{}',
  result_json TEXT NOT NULL DEFAULT '{}',
  created_at TEXT NOT NULL,
  started_at TEXT,
  completed_at TEXT,
  UNIQUE(source,canonical_identity,media_fingerprint)
);

CREATE INDEX IF NOT EXISTS vision_evaluation_queue_order
  ON vision_evaluation_jobs(source,status,queued_at,id);
CREATE INDEX IF NOT EXISTS vision_evaluation_run
  ON vision_evaluation_jobs(run_id,created_at);

CREATE TABLE IF NOT EXISTS timeline_evidence_overrides (
  timeline_id TEXT PRIMARY KEY REFERENCES timeline_items(id) ON DELETE CASCADE,
  recapture_id TEXT NOT NULL REFERENCES media_recaptures(id) ON DELETE CASCADE,
  evidence_json TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS calibration_sessions (
  id TEXT PRIMARY KEY,
  session_id TEXT NOT NULL UNIQUE REFERENCES sessions(id) ON DELETE CASCADE,
  trigger_kind TEXT NOT NULL CHECK (trigger_kind IN ('first_run','manual','source_added','drift','random_audit')),
  status TEXT NOT NULL CHECK (status IN ('reviewing','completed')),
  max_items INTEGER NOT NULL CHECK (max_items BETWEEN 2 AND 10),
  sample_count INTEGER NOT NULL CHECK (sample_count BETWEEN 1 AND 10),
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  completed_at TEXT
);

CREATE TABLE IF NOT EXISTS calibration_samples (
  calibration_session_id TEXT NOT NULL REFERENCES calibration_sessions(id) ON DELETE CASCADE,
  ordinal INTEGER NOT NULL CHECK (ordinal BETWEEN 0 AND 9),
  run_id TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
  evidence_key TEXT NOT NULL,
  source TEXT NOT NULL REFERENCES source_definitions(id),
  candidate_json TEXT NOT NULL,
  label TEXT CHECK (label IN ('more_like_this','neutral','less_like_this') OR label IS NULL),
  issue_code TEXT CHECK (issue_code IN ('capture_incomplete','wrong_source','duplicate','formatting') OR issue_code IS NULL),
  labeled_at TEXT,
  PRIMARY KEY(calibration_session_id, ordinal),
  UNIQUE(calibration_session_id, run_id, evidence_key),
  CHECK (label IS NULL OR issue_code IS NULL)
);

CREATE INDEX IF NOT EXISTS calibration_samples_resolution
  ON calibration_samples(calibration_session_id, label, issue_code, ordinal);

CREATE TABLE IF NOT EXISTS calibration_profile_snapshots (
  id TEXT PRIMARY KEY,
  calibration_session_id TEXT NOT NULL UNIQUE REFERENCES calibration_sessions(id) ON DELETE CASCADE,
  snapshot_json TEXT NOT NULL,
  created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS feedback_events (
  id TEXT PRIMARY KEY,
  timeline_id TEXT REFERENCES timeline_items(id) ON DELETE SET NULL,
  session_id TEXT NOT NULL,
  run_id TEXT NOT NULL,
  evidence_key TEXT NOT NULL,
  direction TEXT NOT NULL CHECK (direction IN ('more','less')),
  reason TEXT CHECK (reason = 'not_interested' OR reason IS NULL),
  created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS feedback_evidence_created ON feedback_events(evidence_key, created_at DESC);
CREATE INDEX IF NOT EXISTS feedback_timeline_created ON feedback_events(timeline_id, created_at DESC);

CREATE TABLE IF NOT EXISTS selection_corrections (
  id TEXT PRIMARY KEY,
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  run_id TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
  evidence_key TEXT NOT NULL,
  timeline_id TEXT REFERENCES timeline_items(id) ON DELETE SET NULL,
  action TEXT NOT NULL CHECK (action = 'should_select'),
  created_at TEXT NOT NULL,
  undone_at TEXT
);

CREATE INDEX IF NOT EXISTS selection_corrections_evidence_created
  ON selection_corrections(run_id,evidence_key,created_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS selection_corrections_one_active
  ON selection_corrections(run_id,evidence_key) WHERE undone_at IS NULL;

CREATE TABLE IF NOT EXISTS preference_model (
  id INTEGER PRIMARY KEY CHECK (id = 1),
  model_json TEXT NOT NULL,
  feedback_count INTEGER NOT NULL CHECK (feedback_count >= 0),
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS preference_learning_ledger (
  event_id TEXT PRIMARY KEY,
  source TEXT NOT NULL,
  evidence_key TEXT NOT NULL,
  direction TEXT NOT NULL CHECK (direction IN ('more','neutral','less')),
  reason TEXT,
  origin TEXT NOT NULL CHECK (origin IN ('routine','calibration','selection_correction')),
  created_at TEXT NOT NULL,
  assessment_json TEXT NOT NULL,
  active INTEGER NOT NULL DEFAULT 1 CHECK (active IN (0,1))
);

CREATE INDEX IF NOT EXISTS preference_learning_effective
  ON preference_learning_ledger(active,source,evidence_key,created_at);

CREATE TABLE IF NOT EXISTS knowledge_events (
  id TEXT PRIMARY KEY,
  source TEXT NOT NULL REFERENCES source_definitions(id),
  event_key TEXT NOT NULL,
  evidence_key TEXT NOT NULL,
  item_json TEXT NOT NULL,
  first_seen_at TEXT NOT NULL,
  last_seen_at TEXT NOT NULL,
  UNIQUE(source, event_key)
);

CREATE INDEX IF NOT EXISTS knowledge_source_last_seen ON knowledge_events(source, last_seen_at DESC);

CREATE TABLE IF NOT EXISTS semantic_events (
  id TEXT PRIMARY KEY,
  canonical_claim TEXT NOT NULL,
  actor TEXT NOT NULL DEFAULT '',
  action TEXT NOT NULL DEFAULT '',
  object TEXT NOT NULL DEFAULT '',
  event_kind TEXT NOT NULL DEFAULT 'other',
  event_start TEXT,
  event_end TEXT,
  aliases_json TEXT NOT NULL DEFAULT '[]',
  first_seen_at TEXT NOT NULL,
  last_seen_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS semantic_events_last_seen ON semantic_events(last_seen_at DESC);

CREATE TABLE IF NOT EXISTS semantic_event_reports (
  id TEXT PRIMARY KEY,
  event_id TEXT NOT NULL REFERENCES semantic_events(id) ON DELETE CASCADE,
  timeline_id TEXT NOT NULL UNIQUE,
  item_json TEXT,
  session_id TEXT NOT NULL,
  run_id TEXT NOT NULL,
  evidence_key TEXT NOT NULL,
  source TEXT NOT NULL REFERENCES source_definitions(id),
  relation TEXT NOT NULL CHECK (relation IN ('new_event','duplicate_report','material_update','contradiction','new_consequence','context_only')),
  confidence REAL NOT NULL CHECK (confidence BETWEEN 0 AND 1),
  reason TEXT NOT NULL DEFAULT '',
  corrected INTEGER NOT NULL DEFAULT 0 CHECK (corrected IN (0,1)),
  created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS semantic_reports_event_created ON semantic_event_reports(event_id, created_at DESC);
CREATE INDEX IF NOT EXISTS semantic_reports_session_relation ON semantic_event_reports(session_id, relation);

CREATE TABLE IF NOT EXISTS semantic_event_deltas (
  id TEXT PRIMARY KEY,
  event_id TEXT NOT NULL REFERENCES semantic_events(id) ON DELETE CASCADE,
  report_id TEXT REFERENCES semantic_event_reports(id) ON DELETE SET NULL,
  fingerprint TEXT NOT NULL,
  claim TEXT NOT NULL,
  kind TEXT NOT NULL CHECK (kind IN ('material_update','contradiction','new_consequence','context_only')),
  source TEXT NOT NULL REFERENCES source_definitions(id),
  evidence_key TEXT NOT NULL,
  confidence REAL NOT NULL CHECK (confidence BETWEEN 0 AND 1),
  first_seen_at TEXT NOT NULL,
  last_seen_at TEXT NOT NULL,
  UNIQUE(event_id, fingerprint)
);

CREATE INDEX IF NOT EXISTS semantic_event_deltas_event_seen ON semantic_event_deltas(event_id, last_seen_at DESC);

CREATE TABLE IF NOT EXISTS semantic_event_constraints (
  evidence_key TEXT NOT NULL,
  event_id TEXT NOT NULL REFERENCES semantic_events(id) ON DELETE CASCADE,
  kind TEXT NOT NULL CHECK (kind IN ('must_merge','must_not_merge')),
  created_at TEXT NOT NULL,
  PRIMARY KEY(evidence_key, event_id)
);

CREATE TABLE IF NOT EXISTS semantic_novelty_constraints (
  evidence_key TEXT NOT NULL,
  event_id TEXT NOT NULL REFERENCES semantic_events(id) ON DELETE CASCADE,
  relation TEXT NOT NULL CHECK (relation IN ('duplicate_report','material_update')),
  created_at TEXT NOT NULL,
  PRIMARY KEY(evidence_key, event_id)
);

CREATE TABLE IF NOT EXISTS event_resolution_invocations (
  session_id TEXT PRIMARY KEY REFERENCES sessions(id) ON DELETE CASCADE,
  status TEXT NOT NULL CHECK (status IN ('completed','failed','bypassed')),
  provider TEXT NOT NULL,
  model TEXT NOT NULL,
  model_descriptor_version TEXT NOT NULL DEFAULT '',
  model_maturity TEXT NOT NULL DEFAULT '',
  effort TEXT NOT NULL,
  candidate_count INTEGER NOT NULL CHECK (candidate_count >= 0),
  shortlist_count INTEGER NOT NULL CHECK (shortlist_count >= 0),
  unique_items INTEGER NOT NULL CHECK (unique_items >= 0),
  duplicate_reports INTEGER NOT NULL CHECK (duplicate_reports >= 0),
  duration_ms INTEGER NOT NULL CHECK (duration_ms >= 0),
  caller_latency_ms INTEGER NOT NULL DEFAULT 0 CHECK (caller_latency_ms >= 0),
  queue_wait_ms INTEGER NOT NULL DEFAULT 0 CHECK (queue_wait_ms >= 0),
  provider_execution_ms INTEGER NOT NULL DEFAULT 0 CHECK (provider_execution_ms >= 0),
  response_total_ms INTEGER NOT NULL DEFAULT 0 CHECK (response_total_ms >= 0),
  input_tokens INTEGER,
  cached_input_tokens INTEGER,
  output_tokens INTEGER,
  reasoning_output_tokens INTEGER,
  error_json TEXT,
  created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS event_resolution_diagnostics (
  session_id TEXT PRIMARY KEY REFERENCES event_resolution_invocations(session_id) ON DELETE CASCADE,
  historical_event_count INTEGER NOT NULL CHECK (historical_event_count >= 0),
  resolver_invoked INTEGER NOT NULL CHECK (resolver_invoked IN (0,1)),
  trigger_reason TEXT NOT NULL,
  strongest_overlap INTEGER NOT NULL CHECK (strongest_overlap >= 0),
  trigger_tokens_json TEXT NOT NULL DEFAULT '[]',
  receipt_json TEXT NOT NULL DEFAULT '{}'
);

CREATE TABLE IF NOT EXISTS semantic_event_corrections (
  id TEXT PRIMARY KEY,
  report_id TEXT NOT NULL REFERENCES semantic_event_reports(id) ON DELETE CASCADE,
  timeline_id TEXT NOT NULL,
  action TEXT NOT NULL CHECK (action IN ('not_same_event','same_event')),
  from_event_id TEXT NOT NULL,
  from_relation TEXT NOT NULL,
  to_event_id TEXT NOT NULL,
  to_relation TEXT NOT NULL,
  created_at TEXT NOT NULL,
  undone_at TEXT
);

CREATE INDEX IF NOT EXISTS semantic_corrections_timeline_created ON semantic_event_corrections(timeline_id, created_at DESC);
` + memorySchemaSQL + memorySearchSchemaSQL + memoryRetentionSchemaSQL + contentContextFeedbackSchemaSQL + livingTopicsSchemaSQL + timelineActiveLifecycleSQL + timelineRetentionSQL + semanticEvidenceOwnershipSQL + splitActionAuditSQL
