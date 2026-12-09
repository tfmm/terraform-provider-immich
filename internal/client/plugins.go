package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// PluginMethod is a method exposed by an Immich workflow plugin.
type PluginMethod struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Types       []string `json:"types"`
}

// Plugin is an installed Immich workflow plugin.
type Plugin struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Author      string         `json:"author"`
	Version     string         `json:"version"`
	Methods     []PluginMethod `json:"methods"`
}

// GetPlugins lists the installed workflow plugins and their methods.
func (c *Client) GetPlugins(ctx context.Context) ([]Plugin, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/plugins", c.HostURL), nil)
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	var plugins []Plugin
	if err := json.Unmarshal(body, &plugins); err != nil {
		return nil, err
	}
	return plugins, nil
}
