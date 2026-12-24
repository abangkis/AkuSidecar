package store

import "context"

// A recall stub may originate outside Saved and Library. Once an item has
// retention claims, resolving the last one leaves only independent topic
// membership as a reason to surface it. Check at read time so old indexes,
// late routing decisions and subsequent membership changes obey the same rule.
// This query never grants Library access or ownership of the full text.
const discoverableMemory = `
 SELECT m.id,m.updated_at FROM memory_items m
 WHERE m.lifecycle_state='active' AND (
   NOT EXISTS (SELECT 1 FROM memory_retention_claims c WHERE c.memory_item_id=m.id)
   OR EXISTS (SELECT 1 FROM memory_retention_claims c WHERE c.memory_item_id=m.id AND c.resolved_at IS NULL)
   OR EXISTS (SELECT 1 FROM living_topic_memberships t WHERE t.memory_item_id=m.id)
 )`

func memoryDiscoverable(ctx context.Context, q memoryRowQueryer, id string) (bool, error) {
	var found bool
	err := q.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM (`+discoverableMemory+`) WHERE id=?)`, id).Scan(&found)
	return found, err
}
