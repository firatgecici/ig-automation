package service

import "context"

type Media struct {
	ID           string
	Caption      string
	MediaType    string
	MediaURL     string
	ThumbnailURL string
	Timestamp    string
	Permalink    string
}

// ListMedia proxies the configured account's recent media from the Graph API,
// so the web view's post picker never needs its own igclient dependency.
func (s *Service) ListMedia(ctx context.Context, after string) ([]Media, string, error) {
	items, next, err := s.ig.ListMedia(ctx, after)
	if err != nil {
		return nil, "", err
	}

	media := make([]Media, len(items))
	for i, m := range items {
		media[i] = Media{
			ID:           m.ID,
			Caption:      m.Caption,
			MediaType:    m.MediaType,
			MediaURL:     m.MediaURL,
			ThumbnailURL: m.ThumbnailURL,
			Timestamp:    m.Timestamp,
			Permalink:    m.Permalink,
		}
	}
	return media, next, nil
}
