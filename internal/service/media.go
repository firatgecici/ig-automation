package service

import (
	"context"

	"github.com/firatgecici/ig-automation/internal/igclient"
)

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
		media[i] = toMedia(m)
	}
	return media, next, nil
}

// GetMedia fetches a single media item's details, used to show a thumbnail
// for an automation already bound to a media_id.
func (s *Service) GetMedia(ctx context.Context, mediaID string) (Media, error) {
	m, err := s.ig.GetMedia(ctx, mediaID)
	if err != nil {
		return Media{}, err
	}
	return toMedia(m), nil
}

func toMedia(m igclient.Media) Media {
	return Media{
		ID:           m.ID,
		Caption:      m.Caption,
		MediaType:    m.MediaType,
		MediaURL:     m.MediaURL,
		ThumbnailURL: m.ThumbnailURL,
		Timestamp:    m.Timestamp,
		Permalink:    m.Permalink,
	}
}
