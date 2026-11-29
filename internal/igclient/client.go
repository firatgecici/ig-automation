// Package igclient wraps Meta's Instagram Graph API (Instagram Login,
// Standard Access) for the three calls this service needs: posting a public
// comment reply, sending a private reply (DM) to a commenter, and listing an
// account's recent media. Base URL/version are overridable so tests can point
// at an httptest.Server instead of the real API.
package igclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"
)

const (
	defaultBaseURL    = "https://graph.instagram.com"
	defaultAPIVersion = "v21.0"
)

type Client struct {
	httpClient  *http.Client
	baseURL     string
	apiVersion  string
	accessToken string

	selfIDMu sync.Mutex
	selfID   string
}

type Option func(*Client)

func WithBaseURL(baseURL string) Option {
	return func(c *Client) { c.baseURL = baseURL }
}

func WithAPIVersion(version string) Option {
	return func(c *Client) { c.apiVersion = version }
}

func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) { c.httpClient = hc }
}

func NewClient(accessToken string, opts ...Option) *Client {
	c := &Client{
		// The /messages (private reply) endpoint regularly takes longer than
		// 8s; at that limit dozens of DMs were recorded as failed with
		// "Client.Timeout exceeded while awaiting headers", even though Meta
		// may still have delivered them.
		httpClient:  &http.Client{Timeout: 30 * time.Second},
		baseURL:     defaultBaseURL,
		apiVersion:  defaultAPIVersion,
		accessToken: accessToken,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func (c *Client) endpoint(path string) string {
	return fmt.Sprintf("%s/%s/%s", c.baseURL, c.apiVersion, path)
}

// PostCommentReply publishes a public reply to an Instagram comment.
// POST /{version}/{ig-comment-id}/replies
func (c *Client) PostCommentReply(ctx context.Context, igCommentID, message string) error {
	form := url.Values{}
	form.Set("message", message)
	form.Set("access_token", c.accessToken)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint(igCommentID+"/replies"), bytes.NewBufferString(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	return c.do(req, nil)
}

// SendPrivateReply sends a DM in reply to a comment, addressed by comment_id
// rather than by recipient user id (Meta's private-reply messaging shape).
// POST /{version}/{ig-user-id}/messages
func (c *Client) SendPrivateReply(ctx context.Context, igCommentID, message string) error {
	igUserID, err := c.SelfID(ctx)
	if err != nil {
		return fmt.Errorf("igclient: resolve self id: %w", err)
	}

	body, err := json.Marshal(map[string]any{
		"recipient": map[string]string{"comment_id": igCommentID},
		"message":   map[string]string{"text": message},
	})
	if err != nil {
		return err
	}

	u := c.endpoint(igUserID+"/messages") + "?access_token=" + url.QueryEscape(c.accessToken)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	return c.do(req, nil)
}

type User struct {
	ID            string `json:"id"`
	Username      string `json:"username"`
	Name          string `json:"name"`
	ProfilePicURL string `json:"profile_pic"`
}

// GetUser fetches public profile info for an Instagram user (e.g. a
// commenter), used to show a name/photo instead of a bare numeric ID.
// NOTE: confirmed working for accounts registered as Instagram Testers on
// this app; not yet confirmed for arbitrary non-tester users once Advanced
// Access is in place — re-verify then.
// GET /{version}/{user-id}
func (c *Client) GetUser(ctx context.Context, userID string) (User, error) {
	q := url.Values{}
	q.Set("fields", "username,name,profile_pic")
	q.Set("access_token", c.accessToken)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.endpoint(userID)+"?"+q.Encode(), nil)
	if err != nil {
		return User{}, err
	}

	var u User
	if err := c.do(req, &u); err != nil {
		return User{}, err
	}
	return u, nil
}

type Media struct {
	ID           string `json:"id"`
	Caption      string `json:"caption"`
	MediaType    string `json:"media_type"`
	MediaURL     string `json:"media_url"`
	ThumbnailURL string `json:"thumbnail_url"`
	Timestamp    string `json:"timestamp"`
	Permalink    string `json:"permalink"`
}

type mediaListResponse struct {
	Data   []Media `json:"data"`
	Paging struct {
		Cursors struct {
			After string `json:"after"`
		} `json:"cursors"`
	} `json:"paging"`
}

// SelfID resolves and caches the ig-user-id Meta expects in self-referential
// endpoint paths (media, messages) for this access token. Kept separate from
// any ig_user_id stored in the database: webhook payloads and the Graph API's
// own self-identification can use different ID formats for the same account
// (observed directly against Meta's live API), so callers needing an ID for
// an outbound API call should always go through this rather than reusing a
// webhook-derived value.
func (c *Client) SelfID(ctx context.Context) (string, error) {
	c.selfIDMu.Lock()
	defer c.selfIDMu.Unlock()

	if c.selfID != "" {
		return c.selfID, nil
	}

	u := c.endpoint("me") + "?fields=id&access_token=" + url.QueryEscape(c.accessToken)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return "", err
	}

	var resp struct {
		ID string `json:"id"`
	}
	if err := c.do(req, &resp); err != nil {
		return "", err
	}

	c.selfID = resp.ID
	return c.selfID, nil
}

// GetMedia fetches a single media item's details (used to show a thumbnail
// for an automation bound to a media_id already on record).
// GET /{version}/{media-id}
func (c *Client) GetMedia(ctx context.Context, mediaID string) (Media, error) {
	q := url.Values{}
	q.Set("fields", "id,caption,media_type,media_url,thumbnail_url,timestamp,permalink")
	q.Set("access_token", c.accessToken)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.endpoint(mediaID)+"?"+q.Encode(), nil)
	if err != nil {
		return Media{}, err
	}

	var m Media
	if err := c.do(req, &m); err != nil {
		return Media{}, err
	}
	return m, nil
}

// ListMedia returns one page of the account's recent media and the cursor to
// pass as `after` for the next page (empty when there is no next page).
// GET /{version}/{ig-user-id}/media
func (c *Client) ListMedia(ctx context.Context, after string) ([]Media, string, error) {
	igUserID, err := c.SelfID(ctx)
	if err != nil {
		return nil, "", fmt.Errorf("igclient: resolve self id: %w", err)
	}

	q := url.Values{}
	q.Set("fields", "id,caption,media_type,media_url,thumbnail_url,timestamp,permalink")
	q.Set("access_token", c.accessToken)
	if after != "" {
		q.Set("after", after)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.endpoint(igUserID+"/media")+"?"+q.Encode(), nil)
	if err != nil {
		return nil, "", err
	}

	var resp mediaListResponse
	if err := c.do(req, &resp); err != nil {
		return nil, "", err
	}
	return resp.Data, resp.Paging.Cursors.After, nil
}

func (c *Client) do(req *http.Request, out any) error {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode >= 300 {
		return newAPIError(resp.StatusCode, body)
	}

	if out != nil {
		if err := json.Unmarshal(body, out); err != nil {
			return fmt.Errorf("igclient: decode response: %w", err)
		}
	}
	return nil
}
