package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/sqlc-dev/pqtype"

	"github.com/firatgecici/ig-automation/internal/db/gen"
)

type Automation struct {
	ID            int64
	MediaID       string
	Keywords      []string // nil = matches any comment on the media
	DMMessage     string
	Active        bool
	ReplyVariants []string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type AutomationInput struct {
	MediaID       string
	Keywords      []string
	DMMessage     string
	Active        bool
	ReplyVariants []string
}

// maxDMMessageLength matches Meta's own private-reply length limit (observed
// in production: IGApiException, error_subcode 2534038, "Die Länge der
// gesendeten Nachricht überschreitet 1.000 Zeichen") — rejected here at
// save time instead of only failing silently later when the DM is sent.
const maxDMMessageLength = 1000

func validateAutomationInput(in AutomationInput) error {
	if strings.TrimSpace(in.MediaID) == "" {
		return fmt.Errorf("%w: media_id is required", ErrValidation)
	}
	if strings.TrimSpace(in.DMMessage) == "" {
		return fmt.Errorf("%w: dm_message is required", ErrValidation)
	}
	if length := len([]rune(in.DMMessage)); length > maxDMMessageLength {
		return fmt.Errorf("%w: dm_message must be %d characters or fewer (currently %d)", ErrValidation, maxDMMessageLength, length)
	}
	if len(in.ReplyVariants) < 1 || len(in.ReplyVariants) > 3 {
		return fmt.Errorf("%w: reply_variants must have between 1 and 3 items", ErrValidation)
	}
	for i, v := range in.ReplyVariants {
		if strings.TrimSpace(v) == "" {
			return fmt.Errorf("%w: reply_variants[%d] must not be empty", ErrValidation, i)
		}
	}
	return nil
}

func (s *Service) ListAutomations(ctx context.Context) ([]Automation, error) {
	rows, err := s.store.ListAutomationsForAccount(ctx, gen.ListAutomationsForAccountParams{
		IgAccountID:    s.accountID,
		IncludeDeleted: false,
	})
	if err != nil {
		return nil, err
	}

	result := make([]Automation, len(rows))
	for i, a := range rows {
		variants, err := s.replyVariantTexts(ctx, a.ID)
		if err != nil {
			return nil, err
		}
		result[i] = toAutomation(a, variants)
	}
	return result, nil
}

func (s *Service) GetAutomation(ctx context.Context, id int64) (Automation, error) {
	a, err := s.store.GetAutomationByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Automation{}, ErrNotFound
		}
		return Automation{}, err
	}

	variants, err := s.replyVariantTexts(ctx, id)
	if err != nil {
		return Automation{}, err
	}
	return toAutomation(a, variants), nil
}

func (s *Service) CreateAutomation(ctx context.Context, in AutomationInput) (Automation, error) {
	if err := validateAutomationInput(in); err != nil {
		return Automation{}, err
	}

	keywords, err := encodeKeywords(in.Keywords)
	if err != nil {
		return Automation{}, err
	}

	var result Automation
	err = s.store.ExecTx(ctx, func(q *gen.Queries) error {
		a, err := q.CreateAutomation(ctx, gen.CreateAutomationParams{
			IgAccountID: s.accountID,
			MediaID:     in.MediaID,
			Keywords:    keywords,
			DmMessage:   in.DMMessage,
			Active:      in.Active,
		})
		if err != nil {
			return err
		}

		if err := createReplyVariants(ctx, q, a.ID, in.ReplyVariants); err != nil {
			return err
		}

		result = toAutomation(a, in.ReplyVariants)
		return nil
	})
	return result, err
}

func (s *Service) UpdateAutomation(ctx context.Context, id int64, in AutomationInput) (Automation, error) {
	if err := validateAutomationInput(in); err != nil {
		return Automation{}, err
	}

	keywords, err := encodeKeywords(in.Keywords)
	if err != nil {
		return Automation{}, err
	}

	var result Automation
	err = s.store.ExecTx(ctx, func(q *gen.Queries) error {
		a, err := q.UpdateAutomation(ctx, gen.UpdateAutomationParams{
			ID:        id,
			MediaID:   in.MediaID,
			Keywords:  keywords,
			DmMessage: in.DMMessage,
			Active:    in.Active,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}

		if err := q.DeleteReplyVariantsForAutomation(ctx, id); err != nil {
			return err
		}
		if err := createReplyVariants(ctx, q, id, in.ReplyVariants); err != nil {
			return err
		}

		result = toAutomation(a, in.ReplyVariants)
		return nil
	})
	return result, err
}

func (s *Service) DeleteAutomation(ctx context.Context, id int64) error {
	if _, err := s.store.GetAutomationByID(ctx, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	return s.store.SoftDeleteAutomation(ctx, id)
}

// CountAutomationSends returns how many times an automation has actually
// sent a public reply (i.e. triggered and succeeded, not just matched).
func (s *Service) CountAutomationSends(ctx context.Context, automationID int64) (int64, error) {
	return s.store.CountSentRepliesForAutomation(ctx, sql.NullInt64{Int64: automationID, Valid: true})
}

func (s *Service) replyVariantTexts(ctx context.Context, automationID int64) ([]string, error) {
	variants, err := s.store.ListReplyVariantsForAutomation(ctx, automationID)
	if err != nil {
		return nil, err
	}
	texts := make([]string, len(variants))
	for i, v := range variants {
		texts[i] = v.ReplyText
	}
	return texts, nil
}

func createReplyVariants(ctx context.Context, q *gen.Queries, automationID int64, texts []string) error {
	for i, text := range texts {
		if _, err := q.CreateReplyVariant(ctx, gen.CreateReplyVariantParams{
			AutomationID: automationID,
			VariantIndex: int16(i),
			ReplyText:    text,
		}); err != nil {
			return err
		}
	}
	return nil
}

func encodeKeywords(keywords []string) (pqtype.NullRawMessage, error) {
	if len(keywords) == 0 {
		return pqtype.NullRawMessage{}, nil
	}
	raw, err := json.Marshal(keywords)
	if err != nil {
		return pqtype.NullRawMessage{}, err
	}
	return pqtype.NullRawMessage{RawMessage: raw, Valid: true}, nil
}

func decodeKeywords(raw pqtype.NullRawMessage) []string {
	if !raw.Valid {
		return nil
	}
	var keywords []string
	_ = json.Unmarshal(raw.RawMessage, &keywords)
	return keywords
}

func toAutomation(a gen.Automation, variants []string) Automation {
	return Automation{
		ID:            a.ID,
		MediaID:       a.MediaID,
		Keywords:      decodeKeywords(a.Keywords),
		DMMessage:     a.DmMessage,
		Active:        a.Active,
		ReplyVariants: variants,
		CreatedAt:     a.CreatedAt,
		UpdatedAt:     a.UpdatedAt,
	}
}
