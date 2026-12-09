package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tfmm/terraform-provider-immich/internal/client"
)

// Ensure the implementation satisfies the expected interfaces.
var _ resource.Resource = &workflowResource{}
var _ resource.ResourceWithImportState = &workflowResource{}

func NewWorkflowResource() resource.Resource {
	return &workflowResource{}
}

// workflowResource defines the resource implementation.
type workflowResource struct {
	client *client.Client
}

// workflowResourceModel describes the resource data model.
type workflowResourceModel struct {
	ID          types.String        `tfsdk:"id"`
	Name        types.String        `tfsdk:"name"`
	Description types.String        `tfsdk:"description"`
	Enabled     types.Bool          `tfsdk:"enabled"`
	Logging     types.Bool          `tfsdk:"logging"`
	Trigger     types.String        `tfsdk:"trigger"`
	Steps       []workflowStepModel `tfsdk:"steps"`
}

type workflowStepModel struct {
	Method  types.String `tfsdk:"method"`
	Config  types.String `tfsdk:"config"` // JSON object
	Enabled types.Bool   `tfsdk:"enabled"`
}

func (r *workflowResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_workflow"
}

func (r *workflowResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an Immich workflow. A workflow runs an ordered list of plugin method steps whenever its trigger fires.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Unique identifier for the workflow.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Name of the workflow.",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Description of the workflow.",
			},
			"enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether the workflow is enabled.",
			},
			"logging": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				MarkdownDescription: "Whether the workflow logs run results.",
			},
			"trigger": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Event that triggers the workflow: `AssetCreate`, `AssetMetadataExtraction`, `AssetOcrExtraction` or `AssetTagged`.",
			},
			"steps": schema.ListNestedAttribute{
				Required:            true,
				MarkdownDescription: "Ordered list of plugin method steps to run.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"method": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "Plugin method to invoke (see the Immich plugins API for available methods).",
						},
						"config": schema.StringAttribute{
							Optional:            true,
							Computed:            true,
							Default:             stringdefault.StaticString("{}"),
							MarkdownDescription: "JSON object with the step configuration, e.g. via `jsonencode()`. Defaults to `{}`.",
						},
						"enabled": schema.BoolAttribute{
							Optional:            true,
							Computed:            true,
							Default:             booldefault.StaticBool(true),
							MarkdownDescription: "Whether this step is enabled.",
						},
					},
				},
			},
		},
	}
}

func workflowStepsToClient(steps []workflowStepModel) ([]client.WorkflowStep, error) {
	out := make([]client.WorkflowStep, 0, len(steps))
	for i, s := range steps {
		cfg := map[string]interface{}{}
		if !s.Config.IsNull() && !s.Config.IsUnknown() && s.Config.ValueString() != "" {
			if err := json.Unmarshal([]byte(s.Config.ValueString()), &cfg); err != nil {
				return nil, fmt.Errorf("steps[%d].config is not a valid JSON object: %w", i, err)
			}
		}
		step := client.WorkflowStep{Method: s.Method.ValueString(), Config: cfg}
		if !s.Enabled.IsNull() && !s.Enabled.IsUnknown() {
			e := s.Enabled.ValueBool()
			step.Enabled = &e
		}
		out = append(out, step)
	}
	return out, nil
}

func (r *workflowResource) applyWorkflow(data *workflowResourceModel, wf *client.Workflow, prior []workflowStepModel) {
	data.ID = types.StringValue(wf.ID)
	if wf.Name != nil {
		data.Name = types.StringValue(*wf.Name)
	}
	if wf.Description != nil && *wf.Description != "" {
		data.Description = types.StringValue(*wf.Description)
	} else if !data.Description.IsNull() && data.Description.ValueString() != "" {
		data.Description = types.StringNull()
	}
	data.Enabled = types.BoolValue(wf.Enabled)
	data.Logging = types.BoolValue(wf.Logging)
	data.Trigger = types.StringValue(wf.Trigger)

	steps := make([]workflowStepModel, 0, len(wf.Steps))
	for i, s := range wf.Steps {
		cfgStr := "{}"
		// Keep the user's formatting when the config is semantically unchanged.
		if i < len(prior) && !prior[i].Config.IsNull() && !prior[i].Config.IsUnknown() {
			var old map[string]interface{}
			if json.Unmarshal([]byte(prior[i].Config.ValueString()), &old) == nil && reflect.DeepEqual(old, nonNilMap(s.Config)) {
				cfgStr = prior[i].Config.ValueString()
			} else if b, err := json.Marshal(nonNilMap(s.Config)); err == nil {
				cfgStr = string(b)
			}
		} else if b, err := json.Marshal(nonNilMap(s.Config)); err == nil {
			cfgStr = string(b)
		}
		enabled := true
		if s.Enabled != nil {
			enabled = *s.Enabled
		}
		steps = append(steps, workflowStepModel{
			Method:  types.StringValue(s.Method),
			Config:  types.StringValue(cfgStr),
			Enabled: types.BoolValue(enabled),
		})
	}
	data.Steps = steps
}

func nonNilMap(m map[string]interface{}) map[string]interface{} {
	if m == nil {
		return map[string]interface{}{}
	}
	return m
}

func (r *workflowResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.client = client
}

func (r *workflowResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data workflowResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	steps, err := workflowStepsToClient(data.Steps)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Steps", err.Error())
		return
	}

	workflow, err := r.client.CreateWorkflow(ctx, client.CreateWorkflowRequest{
		Name:        data.Name.ValueString(),
		Description: data.Description.ValueString(),
		Enabled:     data.Enabled.ValueBool(),
		Logging:     data.Logging.ValueBool(),
		Trigger:     data.Trigger.ValueString(),
		Steps:       steps,
	})
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create workflow, got error: %s", err))
		return
	}

	r.applyWorkflow(&data, workflow, data.Steps)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *workflowResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data workflowResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	workflow, err := r.client.GetWorkflow(ctx, data.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read workflow, got error: %s", err))
		return
	}

	r.applyWorkflow(&data, workflow, data.Steps)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *workflowResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data workflowResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	steps, err := workflowStepsToClient(data.Steps)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Steps", err.Error())
		return
	}

	name := data.Name.ValueString()
	description := data.Description.ValueString() // empty string clears it
	enabled := data.Enabled.ValueBool()
	logging := data.Logging.ValueBool()
	workflow, err := r.client.UpdateWorkflow(ctx, data.ID.ValueString(), client.UpdateWorkflowRequest{
		Name:        &name,
		Description: &description,
		Enabled:     &enabled,
		Logging:     &logging,
		Trigger:     data.Trigger.ValueString(),
		Steps:       steps,
	})
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update workflow, got error: %s", err))
		return
	}

	r.applyWorkflow(&data, workflow, data.Steps)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *workflowResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data workflowResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteWorkflow(ctx, data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete workflow, got error: %s", err))
		return
	}
}

func (r *workflowResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
