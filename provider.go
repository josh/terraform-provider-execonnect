package main

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type execonnectProvider struct{}

type providerModel struct {
	Socket  types.String `tfsdk:"socket"`
	BaseURL types.String `tfsdk:"base_url"`
}

func newProvider() provider.Provider {
	return &execonnectProvider{}
}

func (p *execonnectProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "execonnect"
}

func (p *execonnectProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"socket": schema.StringAttribute{
				Optional:    true,
				Description: "Path to the execonnect daemon's control socket. Conflicts with base_url.",
			},
			"base_url": schema.StringAttribute{
				Optional:    true,
				Description: "HTTP URL that forwards to the control socket, such as a TCP proxy beside the daemon. Conflicts with socket.",
			},
		},
	}
}

func (p *execonnectProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if config.Socket.IsUnknown() || config.BaseURL.IsUnknown() {
		return
	}
	switch {
	case !config.Socket.IsNull() && !config.BaseURL.IsNull():
		resp.Diagnostics.AddAttributeError(path.Root("base_url"), "Conflicting execonnect connection", "Set either socket or base_url, not both.")
	case !config.Socket.IsNull():
		resp.ResourceData = newSocketClient(config.Socket.ValueString())
	case !config.BaseURL.IsNull():
		resp.ResourceData = newHTTPClient(config.BaseURL.ValueString())
	default:
		resp.Diagnostics.AddError("Missing execonnect connection", "Set socket or base_url.")
	}
}

func (p *execonnectProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return nil
}

func (p *execonnectProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{newEndpointResource}
}
