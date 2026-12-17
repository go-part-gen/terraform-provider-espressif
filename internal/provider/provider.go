package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Ensure Esp32PartitionGeneratorProvider satisfies various provider interfaces.
var _ provider.Provider = &Esp32PartitionGeneratorProvider{}
var _ provider.ProviderWithFunctions = &Esp32PartitionGeneratorProvider{}
var _ provider.ProviderWithEphemeralResources = &Esp32PartitionGeneratorProvider{}
var _ provider.ProviderWithActions = &Esp32PartitionGeneratorProvider{}

// Esp32PartitionGeneratorProvider defines the provider implementation.
type Esp32PartitionGeneratorProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

// Esp32PartitionGeneratorProviderModel describes the provider data model.
type Esp32PartitionGeneratorProviderModel struct{}

func (p *Esp32PartitionGeneratorProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "esppartgen"
	resp.Version = p.version
}

func (p *Esp32PartitionGeneratorProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			// nothing for now
		},
	}
}

func (p *Esp32PartitionGeneratorProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data Esp32PartitionGeneratorProviderModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}
}

func (p *Esp32PartitionGeneratorProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewNvsEncryptionKeyResource,
		NewNvsPartitionResource,
	}
}

func (p *Esp32PartitionGeneratorProvider) EphemeralResources(ctx context.Context) []func() ephemeral.EphemeralResource {
	return []func() ephemeral.EphemeralResource{}
}

func (p *Esp32PartitionGeneratorProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{}
}

func (p *Esp32PartitionGeneratorProvider) Functions(ctx context.Context) []func() function.Function {
	return []func() function.Function{}
}

func (p *Esp32PartitionGeneratorProvider) Actions(ctx context.Context) []func() action.Action {
	return []func() action.Action{}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &Esp32PartitionGeneratorProvider{
			version: version,
		}
	}
}
