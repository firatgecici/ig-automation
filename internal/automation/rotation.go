package automation

import (
	"context"
	"fmt"

	"github.com/firatgecici/ig-automation/internal/db/gen"
	"github.com/firatgecici/ig-automation/internal/repo"
)

// nextVariant atomically picks the next reply variant for an automation and
// advances its rotation cursor. Row-locking the automation for the duration
// of the transaction serializes rotation for concurrent deliveries against
// the *same* automation; different automations are unaffected.
func nextVariant(ctx context.Context, store *repo.Store, automationID int64) (string, error) {
	var text string

	err := store.ExecTx(ctx, func(q *gen.Queries) error {
		count, err := q.CountReplyVariants(ctx, automationID)
		if err != nil {
			return err
		}
		if count == 0 {
			return fmt.Errorf("automation %d has no reply variants configured", automationID)
		}

		idx, err := q.GetNextVariantIndexForUpdate(ctx, automationID)
		if err != nil {
			return err
		}
		idx = idx % int16(count)

		variant, err := q.GetReplyVariantByAutomationAndIndex(ctx, gen.GetReplyVariantByAutomationAndIndexParams{
			AutomationID: automationID,
			VariantIndex: idx,
		})
		if err != nil {
			return err
		}
		text = variant.ReplyText

		return q.SetNextVariantIndex(ctx, gen.SetNextVariantIndexParams{
			ID:               automationID,
			NextVariantIndex: (idx + 1) % int16(count),
		})
	})

	return text, err
}
