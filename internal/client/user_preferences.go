package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// UserPreferences is a user's preferences as returned by Immich, keyed by
// section (e.g. "memories") and then by property (e.g. "enabled"). A map is
// used so the provider can round-trip only the properties it manages.
type UserPreferences map[string]map[string]any

func (c *Client) GetUserPreferences(ctx context.Context, userID string) (UserPreferences, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/admin/users/%s/preferences", c.HostURL, userID), nil)
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	var prefs UserPreferences
	if err := json.Unmarshal(body, &prefs); err != nil {
		return nil, err
	}
	return prefs, nil
}

// UpdateUserPreferences updates only the sections and properties in update.
func (c *Client) UpdateUserPreferences(ctx context.Context, userID string, update UserPreferences) (UserPreferences, error) {
	rb, err := json.Marshal(update)
	if err != nil {
		return nil, err
	}

	body, err := c.doUpdateRequest(ctx, fmt.Sprintf("%s/admin/users/%s/preferences", c.HostURL, userID), rb)
	if err != nil {
		return nil, err
	}

	var prefs UserPreferences
	if err := json.Unmarshal(body, &prefs); err != nil {
		return nil, err
	}
	return prefs, nil
}
