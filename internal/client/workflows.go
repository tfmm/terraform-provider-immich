package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// WorkflowStep is a single plugin method invocation within a workflow.
type WorkflowStep struct {
	Method  string                 `json:"method"`
	Config  map[string]interface{} `json:"config"`
	Enabled *bool                  `json:"enabled,omitempty"`
}

type Workflow struct {
	ID          string         `json:"id"`
	Name        *string        `json:"name"`
	Description *string        `json:"description"`
	Enabled     bool           `json:"enabled"`
	Logging     bool           `json:"logging"`
	Trigger     string         `json:"trigger"`
	Steps       []WorkflowStep `json:"steps"`
}

type CreateWorkflowRequest struct {
	Name        string         `json:"name,omitempty"`
	Description string         `json:"description,omitempty"`
	Enabled     bool           `json:"enabled"`
	Logging     bool           `json:"logging"`
	Trigger     string         `json:"trigger"`
	Steps       []WorkflowStep `json:"steps"`
}

type UpdateWorkflowRequest struct {
	Name        *string        `json:"name,omitempty"`
	Description *string        `json:"description,omitempty"`
	Enabled     *bool          `json:"enabled,omitempty"`
	Logging     *bool          `json:"logging,omitempty"`
	Trigger     string         `json:"trigger,omitempty"`
	Steps       []WorkflowStep `json:"steps"`
}

func (c *Client) GetWorkflows(ctx context.Context) ([]Workflow, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/workflows", c.HostURL), nil)
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	var workflows []Workflow
	err = json.Unmarshal(body, &workflows)
	if err != nil {
		return nil, err
	}

	return workflows, nil
}

func (c *Client) GetWorkflow(ctx context.Context, id string) (*Workflow, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/workflows/%s", c.HostURL, id), nil)
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	var workflow Workflow
	err = json.Unmarshal(body, &workflow)
	if err != nil {
		return nil, err
	}

	return &workflow, nil
}

func (c *Client) CreateWorkflow(ctx context.Context, workflow CreateWorkflowRequest) (*Workflow, error) {
	rb, err := json.Marshal(workflow)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("%s/workflows", c.HostURL), bytes.NewBuffer(rb))
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	var newWorkflow Workflow
	err = json.Unmarshal(body, &newWorkflow)
	if err != nil {
		return nil, err
	}

	return &newWorkflow, nil
}

func (c *Client) UpdateWorkflow(ctx context.Context, id string, workflow UpdateWorkflowRequest) (*Workflow, error) {
	rb, err := json.Marshal(workflow)
	if err != nil {
		return nil, err
	}

	body, err := c.doUpdateRequest(ctx, fmt.Sprintf("%s/workflows/%s", c.HostURL, id), rb)
	if err != nil {
		return nil, err
	}

	var updatedWorkflow Workflow
	err = json.Unmarshal(body, &updatedWorkflow)
	if err != nil {
		return nil, err
	}

	return &updatedWorkflow, nil
}

func (c *Client) DeleteWorkflow(ctx context.Context, id string) error {
	req, err := http.NewRequestWithContext(ctx, "DELETE", fmt.Sprintf("%s/workflows/%s", c.HostURL, id), nil)
	if err != nil {
		return err
	}

	_, err = c.doRequest(req)
	return err
}
