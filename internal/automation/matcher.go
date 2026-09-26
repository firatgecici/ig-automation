package automation

import (
	"encoding/json"
	"strings"

	"github.com/firatgecici/ig-automation/internal/db/gen"
)

// matchAutomation returns the first automation that should handle a comment:
// one with no keyword list (matches any comment on the media), or one whose
// keyword list contains a case-insensitive substring match against text.
// Kept isolated from the engine so smarter matching can replace it later.
func matchAutomation(automations []gen.Automation, text string) *gen.Automation {
	lowerText := strings.ToLower(text)

	for i := range automations {
		a := automations[i]
		if !a.Keywords.Valid {
			return &a
		}

		var keywords []string
		if err := json.Unmarshal(a.Keywords.RawMessage, &keywords); err != nil {
			continue
		}

		for _, kw := range keywords {
			if kw == "" {
				continue
			}
			if strings.Contains(lowerText, strings.ToLower(kw)) {
				return &a
			}
		}
	}

	return nil
}
