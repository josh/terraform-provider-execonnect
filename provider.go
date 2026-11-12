package main

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type execonnectProvider struct{}

type providerModel struct {
	Socket types.String `tfsdk:"socket"`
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
			"socket": schema.StringAttribute{Required: true},
		},
	}
}

func (p *execonnectProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.ResourceData = newClient(config.Socket.ValueString())
}

func (p *execonnectProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return nil
}

func (p *execonnectProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{newEndpointResource}
}
