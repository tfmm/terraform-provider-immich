package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// bulkResult is one entry of the per-item responses returned by Immich's bulk
// asset endpoints. Shared links use assetId, tags use id.
type bulkResult struct {
	AssetID      string `json:"assetId"`
	ID           string `json:"id"`
	Success      bool   `json:"success"`
	Error        string `json:"error"`
	ErrorMessage string `json:"errorMessage"`
}

// bulkAssets sends a PUT (add) or DELETE (remove) with the given body and
// reports the first per-item failure. Adding an item that is already present
// ("duplicate") and removing one that is already absent ("not_found") are
// treated as success so the operations are idempotent.
func (c *Client) bulkAssets(ctx context.Context, method, url string, payload any) error {
	rb, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewBuffer(rb))
	if err != nil {
		return err
	}
	body, err := c.doRequest(req)
	if err != nil {
		return err
	}

	var results []bulkResult
	if err := json.Unmarshal(body, &results); err != nil {
		return err
	}
	for _, r := range results {
		if r.Success {
			continue
		}
		if method == http.MethodPut && r.Error == "duplicate" {
			continue
		}
		if method == http.MethodDelete && r.Error == "not_found" {
			continue
		}
		id := r.AssetID
		if id == "" {
			id = r.ID
		}
		return fmt.Errorf("asset %s: %s %s", id, r.Error, r.ErrorMessage)
	}
	return nil
}

// AddSharedLinkAssets adds assets to an INDIVIDUAL shared link.
func (c *Client) AddSharedLinkAssets(ctx context.Context, linkID string, assetIDs []string) error {
	return c.bulkAssets(ctx, http.MethodPut, fmt.Sprintf("%s/shared-links/%s/assets", c.HostURL, linkID), map[string][]string{"assetIds": assetIDs})
}

// RemoveSharedLinkAssets removes assets from an INDIVIDUAL shared link.
func (c *Client) RemoveSharedLinkAssets(ctx context.Context, linkID string, assetIDs []string) error {
	return c.bulkAssets(ctx, http.MethodDelete, fmt.Sprintf("%s/shared-links/%s/assets", c.HostURL, linkID), map[string][]string{"assetIds": assetIDs})
}

// AddTagAssets tags the given assets.
func (c *Client) AddTagAssets(ctx context.Context, tagID string, assetIDs []string) error {
	return c.bulkAssets(ctx, http.MethodPut, fmt.Sprintf("%s/tags/%s/assets", c.HostURL, tagID), map[string][]string{"ids": assetIDs})
}

// RemoveTagAssets removes the tag from the given assets.
func (c *Client) RemoveTagAssets(ctx context.Context, tagID string, assetIDs []string) error {
	return c.bulkAssets(ctx, http.MethodDelete, fmt.Sprintf("%s/tags/%s/assets", c.HostURL, tagID), map[string][]string{"ids": assetIDs})
}
