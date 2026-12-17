package provider

import (
	"context"
	"encoding/base64"
	"fmt"

	gopartgen "github.com/go-part-gen/go-partition-generator"
	uuid "github.com/google/uuid"

	"github.com/go-part-gen/terraform-provider-esp32-partition-generator/internal/validation"
	"github.com/hashicorp/terraform-plugin-framework-validators/int32validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int32default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int32planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &NvsPartitionResource{}
var _ resource.ResourceWithImportState = &NvsPartitionResource{}

func NewNvsPartitionResource() resource.Resource {
	return &NvsPartitionResource{}
}

type NvsPartitionResource struct{}

type NvsPartitionResourceModel struct {
	Id         types.String `tfsdk:"id"`
	Name       types.String `tfsdk:"name"`
	Size       types.Int32  `tfsdk:"size"`
	Version    types.Int32  `tfsdk:"version"`
	Namespaces types.List   `tfsdk:"namespaces"`
	Entries    types.List   `tfsdk:"entries"`
	Encryption types.Object `tfsdk:"encryption"`
	File       types.String `tfsdk:"file"`
}

type NvsPartitionEncryptionResourceModel struct {
	Key                 types.String `tfsdk:"key"`
	KeyWriteOnly        types.String `tfsdk:"key_wo"`
	KeyWriteOnlyVersion types.Int32  `tfsdk:"key_wo_version"`
}

type NvsPartitionEntryResourceModel struct {
	Namespace             types.String `tfsdk:"namespace"`
	Key                   types.String `tfsdk:"key"`
	Value                 types.String `tfsdk:"value"`
	ValueWriteOnly        types.String `tfsdk:"value_wo"`
	ValueWriteOnlyVersion types.Int32  `tfsdk:"value_wo_version"`
	Encoding              types.String `tfsdk:"encoding"`
}

func (r *NvsPartitionResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	tflog.Trace(ctx, "NVS partition Metadata")
	resp.TypeName = req.ProviderTypeName + "_nvs_partition"
}

func (r *NvsPartitionResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	tflog.Trace(ctx, "NVS partition Schema")
	resp.Schema = schema.Schema{
		MarkdownDescription: "NVS partition file resource",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "NVS Partition identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the resulting NVS partition file.",
				Optional:            true,
			},
			"namespaces": schema.ListAttribute{
				MarkdownDescription: "All namespaces present in the NVs partition. Used to orders the entries.",
				Required:            true,
				ElementType:         types.StringType,
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
					listvalidator.UniqueValues(),
					listvalidator.NoNullValues(),
					listvalidator.ValueStringsAre(stringvalidator.LengthAtMost(15)),
				},
			},
			"version": schema.Int32Attribute{
				MarkdownDescription: "Version is for multipage blob support. 1 allows blobs up to 1984 bytes and 2 allows larger blobs across multiple pages, up to 4000 bytes.",
				Optional:            true,
				Computed:            true,
				Default:             int32default.StaticInt32(2),
				Validators: []validator.Int32{
					int32validator.OneOf(1, 2),
				},
			},
			"size": schema.Int32Attribute{
				MarkdownDescription: "Size of the resulting partition file. Must be a multiple of 4096 bytes.",
				Required:            true,
				Validators: []validator.Int32{
					int32validator.AtLeast(4096),
					validation.MultipleOf(4096),
				},
			},
			"file": schema.StringAttribute{
				MarkdownDescription: "File content in base64 for the resulting NVS partition.",
				Computed:            true,
			},
			"entries": schema.ListNestedAttribute{
				MarkdownDescription: "All namespaces present in the partitions. Used to orders the entries.",
				Required:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"namespace": schema.StringAttribute{
							MarkdownDescription: "Namespace to which this value will be attached to.",
							Required:            true,
							Validators: []validator.String{
								stringvalidator.LengthAtMost(15),
							},
						},
						"key": schema.StringAttribute{
							MarkdownDescription: "The key to retreive this value from it's namespace in the NVS partition file.",
							Required:            true,
							Validators: []validator.String{
								stringvalidator.LengthAtMost(15),
							},
						},
						"value": schema.StringAttribute{
							MarkdownDescription: "The value.",
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.PreferWriteOnlyAttribute(
									path.MatchRoot("entries").AtAnyListIndex().AtName("value_wo"),
								),
							},
						},
						"value_wo": schema.StringAttribute{
							MarkdownDescription: "The write-only value.",
							Optional:            true,
							WriteOnly:           true,
							Sensitive:           true,
							Validators: []validator.String{
								stringvalidator.AlsoRequires(
									path.MatchRelative().AtParent().AtName("value_wo_version"),
								),
								stringvalidator.ConflictsWith(
									path.MatchRelative().AtParent().AtName("value"),
								),
							},
						},
						"value_wo_version": schema.Int32Attribute{
							MarkdownDescription: "The write-only value version. Bump this value to force rotation of `value_wo` and regenerate the partition.",
							Optional:            true,
							PlanModifiers: []planmodifier.Int32{
								int32planmodifier.RequiresReplace(),
							},
							Validators: []validator.Int32{
								int32validator.AlsoRequires(
									path.MatchRelative().AtParent().AtName("value_wo_version"),
								),
								int32validator.ConflictsWith(
									path.MatchRelative().AtParent().AtName("value"),
								),
							},
						},
						"encoding": schema.StringAttribute{
							Required: true,
							Validators: []validator.String{
								stringvalidator.OneOf(
									gopartgen.CsvEncodingU8Label,
									gopartgen.CsvEncodingI8Label,
									gopartgen.CsvEncodingU16Label,
									gopartgen.CsvEncodingI16Label,
									gopartgen.CsvEncodingU32Label,
									gopartgen.CsvEncodingI32Label,
									gopartgen.CsvEncodingU64Label,
									gopartgen.CsvEncodingI64Label,
									gopartgen.CsvEncodingStringLabel,
									gopartgen.CsvEncodingHex2BinLabel,
									gopartgen.CsvEncodingBase64Label),
							},
						},
					},
				},
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
					listvalidator.UniqueValues(),
					listvalidator.NoNullValues(),
				},
			},
			"encryption": schema.SingleNestedAttribute{
				MarkdownDescription: "The encryption configuration for this partition file.",
				Optional:            true,
				Attributes: map[string]schema.Attribute{
					"key": schema.StringAttribute{
						MarkdownDescription: "The HMAC key used to protect the encryption key.",
						Optional:            true,
						Computed:            true,
						Sensitive:           true,
						Validators: []validator.String{
							stringvalidator.PreferWriteOnlyAttribute(
								path.MatchRoot("encryption").AtName("key_wo"),
							),
							stringvalidator.ConflictsWith(
								path.MatchRelative().AtParent().AtName("key_wo"),
							),
							validation.Base64Validator{},
						},
					},
					"key_wo": schema.StringAttribute{
						MarkdownDescription: "The write-only HMAC key used to protect the encryption key.",
						Optional:            true,
						WriteOnly:           true,
						Sensitive:           true,
						Validators: []validator.String{
							stringvalidator.AlsoRequires(
								path.MatchRelative().AtParent().AtName("key_wo_version"),
							),
							stringvalidator.ConflictsWith(
								path.MatchRelative().AtParent().AtName("key"),
							),
							validation.Base64Validator{},
						},
					},
					"key_wo_version": schema.Int32Attribute{
						MarkdownDescription: "The write-only HMAC key version. Bump this value to force rotation of `hmac_wo` and regenerate the key.",
						Optional:            true,
						PlanModifiers: []planmodifier.Int32{
							int32planmodifier.RequiresReplace(),
						},
						Validators: []validator.Int32{
							int32validator.AlsoRequires(
								path.MatchRelative().AtParent().AtName("key_wo"),
							),
						},
					},
				},
			},
		},
	}
}

func (r *NvsPartitionResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	tflog.Trace(ctx, "NVS partition Configure")
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}
}

func (r *NvsPartitionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	tflog.Trace(ctx, "NVS partition Create")
	var planData NvsPartitionResourceModel
	var configData NvsPartitionResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &planData)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &configData)...)
	if resp.Diagnostics.HasError() {
		return
	}

	file := r.generateFile(ctx, resp.Diagnostics, planData, configData)
	if resp.Diagnostics.HasError() {
		return
	}

	planData.Id = types.StringValue(uuid.NewString())
	planData.File = file

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &planData)...)
}

func (r *NvsPartitionResource) generateFile(ctx context.Context, diags diag.Diagnostics, planData, configData NvsPartitionResourceModel) types.String {
	encrypt := !planData.Encryption.IsNull() && !planData.Encryption.IsUnknown()

	var byteKey []byte
	if encrypt {
		opts := basetypes.ObjectAsOptions{
			UnhandledNullAsEmpty:    true,
			UnhandledUnknownAsEmpty: true,
		}

		var planEncryption NvsPartitionEncryptionResourceModel
		diags.Append(planData.Encryption.As(ctx, &planEncryption, opts)...)
		if diags.HasError() {
			return types.StringNull()
		}

		var configEncryption NvsPartitionEncryptionResourceModel
		diags.Append(configData.Encryption.As(ctx, &configEncryption, opts)...)
		if diags.HasError() {
			return types.StringNull()
		}

		keySuppliedWriteOnly := !configEncryption.KeyWriteOnly.IsNull() && !configEncryption.KeyWriteOnly.IsUnknown()
		keySuppliedByUser := !planEncryption.Key.IsNull() && !planEncryption.Key.IsUnknown()

		switch {
		case keySuppliedWriteOnly:
			tflog.Trace(ctx, "key provided in `key_wo` field")
			encoded := configEncryption.KeyWriteOnly.ValueString()
			var err error
			byteKey, err = base64.StdEncoding.DecodeString(encoded)
			if err != nil {
				diags.AddError("Invalid `key_wo`", fmt.Sprintf("Unable to decode base64 enncryption key, got error: %s", err))
				return types.StringNull()
			}
		case keySuppliedByUser:
			tflog.Trace(ctx, "key provided in `key` field")
			encoded := planEncryption.Key.ValueString()
			var err error
			byteKey, err = base64.StdEncoding.DecodeString(encoded)
			if err != nil {
				diags.AddError("Invalid `key`", fmt.Sprintf("Unable to decode base64 enncryption key, got error: %s", err))
				return types.StringNull()
			}
		}
	}
	var namespaces []string
	diags.Append(planData.Namespaces.ElementsAs(ctx, &namespaces, false)...)
	if diags.HasError() {
		return types.StringNull()
	}
	entries := buildEntries(ctx, &diags, planData, configData, namespaces)
	if diags.HasError() {
		return types.StringNull()
	}

	inputConfig := gopartgen.NvsGenConfig{
		Version: gopartgen.Version(planData.Version.ValueInt32()),
		Size:    int(planData.Size.ValueInt32()),
	}

	encryptConfig := gopartgen.NvsEncryptionKey{
		Encrypt: encrypt,
		Key:     byteKey,
	}

	tflog.Trace(ctx, "generating NVS partition")
	buffer, err := gopartgen.Generate(entries, inputConfig, encryptConfig)
	if err != nil {
		diags.AddError("Error while generating partition", fmt.Sprintf("Unable to generate partition, got error: %s", err))
		return types.StringNull()
	}

	return types.StringValue(base64.StdEncoding.EncodeToString(buffer))
}

func buildEntries(ctx context.Context, diags *diag.Diagnostics, planData, configData NvsPartitionResourceModel, namespaces []string) []gopartgen.InputEntry {
	var entries []NvsPartitionEntryResourceModel
	diags.Append(planData.Entries.ElementsAs(ctx, &entries, false)...)
	var configEntries []NvsPartitionEntryResourceModel
	diags.Append(configData.Entries.ElementsAs(ctx, &configEntries, false)...)
	if diags.HasError() {
		return nil
	}

	var result []gopartgen.InputEntry
	for _, ns := range namespaces {
		result = append(result, gopartgen.InputEntry{
			Key:      ns,
			Type:     gopartgen.Namespace,
			Value:    "",
			Encoding: "",
		})
		for i, entry := range entries {
			if entry.Namespace.ValueString() != ns {
				continue
			}
			value := entry.Value.ValueString()
			if entry.Value.IsNull() || entry.Value.IsUnknown() {
				if len(configEntries) != len(entries) {
					diags.AddError(
						"Write-only entry mismatch",
						"Unable to match write-only entry values between plan and config. Try bumping `value_wo_version` to force a replacement.",
					)
					return nil
				}
				value = configEntries[i].ValueWriteOnly.ValueString()
			}
			result = append(result, gopartgen.InputEntry{
				Key:      entry.Key.ValueString(),
				Type:     gopartgen.Data,
				Value:    value,
				Encoding: entry.Encoding.ValueString(),
			})
		}
	}

	return result
}

func (r *NvsPartitionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	tflog.Trace(ctx, "NVS partition Read")
	var data NvsPartitionResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *NvsPartitionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	tflog.Trace(ctx, "NVS partition Update")
	var planData NvsPartitionResourceModel
	var configData NvsPartitionResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &planData)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &configData)...)
	if resp.Diagnostics.HasError() {
		return
	}

	file := r.generateFile(ctx, resp.Diagnostics, planData, configData)
	if resp.Diagnostics.HasError() {
		return
	}

	planData.File = file

	tflog.Trace(ctx, "updated NVS partition")

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &planData)...)
}

func (r *NvsPartitionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	tflog.Trace(ctx, "NVS partition Delete")
	var data NvsPartitionResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	tflog.Warn(ctx, "deleting NVS partition", map[string]any{"id": data.Id.ValueString()})
}

func (r *NvsPartitionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	tflog.Trace(ctx, "NVS partition Import")
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
