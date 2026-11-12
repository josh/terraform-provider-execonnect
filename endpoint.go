package main

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type endpointResource struct {
	client *client
}

type endpointModel struct {
	Name          types.String `tfsdk:"name"`
	URL           types.String `tfsdk:"url"`
	TLSServerName types.String `tfsdk:"tls_server_name"`
}

func newEndpointResource() resource.Resource {
	return &endpointResource{}
}

func (r *endpointResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_endpoint"
}

func (r *endpointResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"name":            schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"url":             schema.StringAttribute{Required: true},
			"tls_server_name": schema.StringAttribute{Optional: true},
		},
	}
}

func (r *endpointResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*client)
	}
}

func (r *endpointResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	r.apply(ctx, "add", req.Plan, &resp.State, &resp.Diagnostics)
}

func (r *endpointResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	r.apply(ctx, "update", req.Plan, &resp.State, &resp.Diagnostics)
}

func (r *endpointResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var model endpointModel
	resp.Diagnostics.Append(req.State.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	live, ok, err := r.find(ctx, model.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Reading execonnect endpoint", err.Error())
		return
	}
	if !ok {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, toModel(live))...)
}

func (r *endpointResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var model endpointModel
	resp.Diagnostics.Append(req.State.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	_, ok, err := r.find(ctx, model.Name.ValueString())
	if err == nil && ok {
		err = r.client.mutate(ctx, "remove", map[string]string{"name": model.Name.ValueString()})
	}
	if err != nil {
		resp.Diagnostics.AddError("Removing execonnect endpoint", err.Error())
	}
}

func (r *endpointResource) apply(ctx context.Context, op string, plan tfsdk.Plan, state *tfsdk.State, diags *diag.Diagnostics) {
	var model endpointModel
	diags.Append(plan.Get(ctx, &model)...)
	if diags.HasError() {
		return
	}
	want := endpoint{
		Name:          model.Name.ValueString(),
		URL:           model.URL.ValueString(),
		TLSServerName: model.TLSServerName.ValueString(),
	}
	if err := r.client.mutate(ctx, op, want); err != nil {
		diags.AddError("Writing execonnect endpoint", err.Error())
		return
	}
	diags.Append(state.Set(ctx, &model)...)
}

func (r *endpointResource) find(ctx context.Context, name string) (endpoint, bool, error) {
	endpoints, err := r.client.list(ctx)
	if err != nil {
		return endpoint{}, false, err
	}
	for _, e := range endpoints {
		if e.Name == name {
			return e, true, nil
		}
	}
	return endpoint{}, false, nil
}

func toModel(e endpoint) *endpointModel {
	model := &endpointModel{Name: types.StringValue(e.Name), URL: types.StringValue(e.URL), TLSServerName: types.StringNull()}
	if e.TLSServerName != "" {
		model.TLSServerName = types.StringValue(e.TLSServerName)
	}
	return model
}
