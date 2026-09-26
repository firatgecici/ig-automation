package api

import "net/http"

type mediaDTO struct {
	ID           string `json:"id"`
	Caption      string `json:"caption"`
	MediaType    string `json:"media_type"`
	MediaURL     string `json:"media_url"`
	ThumbnailURL string `json:"thumbnail_url"`
	Timestamp    string `json:"timestamp"`
	Permalink    string `json:"permalink"`
}

type mediaListDTO struct {
	Items      []mediaDTO `json:"items"`
	NextCursor string     `json:"next_cursor,omitempty"`
}

// listMedia proxies the account's recent posts for the web view's post
// picker. A Graph API failure is a 502 (upstream), not a 500 — it's not our
// bug, it's Meta being unreachable or the token being invalid.
func (h *Handler) listMedia(w http.ResponseWriter, r *http.Request) {
	after := r.URL.Query().Get("after")

	items, next, err := h.svc.ListMedia(r.Context(), after)
	if err != nil {
		h.log.Error("list media failed", "error", err)
		writeError(w, http.StatusBadGateway, "igapi_error", "failed to fetch media from Instagram")
		return
	}

	dtos := make([]mediaDTO, len(items))
	for i, m := range items {
		dtos[i] = mediaDTO{
			ID:           m.ID,
			Caption:      m.Caption,
			MediaType:    m.MediaType,
			MediaURL:     m.MediaURL,
			ThumbnailURL: m.ThumbnailURL,
			Timestamp:    m.Timestamp,
			Permalink:    m.Permalink,
		}
	}
	writeJSON(w, http.StatusOK, mediaListDTO{Items: dtos, NextCursor: next})
}
