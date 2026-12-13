package provider

import (
	"context"
	"encoding/base64"
	"fmt"

	gopartgen "github.com/go-part-gen/go-partition-generator"
	uuid "github.com/google/uuid"

	"github.com/go-part-gen/terraform-provider-esp32-partition-generator/internal/validation"
	"github.com/hashicorp/terraform-plugin-framework-validators/int32validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int32planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &NvsEncryptionKeyResource{}
var _ resource.ResourceWithImportState = &NvsEncryptionKeyResource{}

func NewNvsEncryptionKeyResource() resource.Resource {
	return &NvsEncryptionKeyResource{}
}

type NvsEncryptionKeyResource struct{}

type NvsEncryptionKeyResourceModel struct {
	Id                   types.String `tfsdk:"id"`
	Protected            types.Bool   `tfsdk:"protected"`
	GenerateHmac         types.Bool   `tfsdk:"generate_hmac"`
	Hmac                 types.String `tfsdk:"hmac"`
	HmacWriteOnly        types.String `tfsdk:"hmac_wo"`
	HmacWriteOnlyVersion types.Int32  `tfsdk:"hmac_wo_version"`
	Key                  types.String `tfsdk:"key"`
}

func (r *NvsEncryptionKeyResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	tflog.Trace(ctx, "NVS encryption key Metadata")
	resp.TypeName = req.ProviderTypeName + "_nvs_encryption_key"
}

func (r *NvsEncryptionKeyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	tflog.Trace(ctx, "NVS encryption key Schema")
	resp.Schema = schema.Schema{
		MarkdownDescription: "NVS Encryption Key resource",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "NVS Encryption Key identifier",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"protected": schema.BoolAttribute{
				MarkdownDescription: "Wether or not the key should be HMAC protected",
				Required:            true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplace(),
				},
			},
			"generate_hmac": schema.BoolAttribute{
				MarkdownDescription: "Wether or not the HMAC key should be auto generated",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplace(),
				},
			},
			"hmac": schema.StringAttribute{
				MarkdownDescription: "The HMAC key used to protect the encryption key.",
				Optional:            true,
				Computed:            true,
				Sensitive:           true,
				Validators: []validator.String{
					stringvalidator.PreferWriteOnlyAttribute(
						path.MatchRoot("hmac_wo"),
					),
					stringvalidator.ConflictsWith(
						path.MatchRoot("hmac_wo"),
					),
					validation.Base64Validator{},
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"hmac_wo": schema.StringAttribute{
				MarkdownDescription: "The write-only HMAC key used to protect the encryption key.",
				Optional:            true,
				WriteOnly:           true,
				Sensitive:           true,
				Validators: []validator.String{
					stringvalidator.AlsoRequires(
						path.MatchRoot("hmac_wo_version"),
					),
					stringvalidator.ConflictsWith(
						path.MatchRoot("hmac"),
					),
					validation.Base64Validator{},
				},
			},
			"hmac_wo_version": schema.Int32Attribute{
				MarkdownDescription: "The write-only HMAC key version. Bump this value to force rotation of `hmac_wo` and regenerate the key.",
				Optional:            true,
				PlanModifiers: []planmodifier.Int32{
					int32planmodifier.RequiresReplace(),
				},
				Validators: []validator.Int32{
					int32validator.AlsoRequires(
						path.MatchRoot("hmac_wo"),
					),
				},
			},
			"key": schema.StringAttribute{
				MarkdownDescription: "The HMAC key used to protect the encryption key.",
				Required:            false,
				Optional:            false,
				Computed:            true,
				Sensitive:           true,
			},
		},
	}
}

func (r *NvsEncryptionKeyResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	tflog.Trace(ctx, "NVS encryption key Configure")
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}
}

func (r *NvsEncryptionKeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	tflog.Trace(ctx, "NVS encryption key Create")
	var planData NvsEncryptionKeyResourceModel
	var configData NvsEncryptionKeyResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &planData)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &configData)...)
	if resp.Diagnostics.HasError() {
		return
	}

	hmacSuppliedByUser := !planData.Hmac.IsNull() && !planData.Hmac.IsUnknown()
	hmacSuppliedWriteOnly := !configData.HmacWriteOnly.IsNull() && !configData.HmacWriteOnly.IsUnknown()

	// Resolve the HMAC key to feed into the generator, and remember where
	// it came from so we know whether it's OK to persist the result back
	// into `hmac` (which is Optional+Computed, and the user may not want
	// it in state if they used the write-only path).
	var byteKey []byte
	switch {
	case hmacSuppliedByUser:
		tflog.Trace(ctx, "hmac provided in `hmac` field")
		encoded := planData.Hmac.ValueString()
		var err error
		byteKey, err = base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			resp.Diagnostics.AddError("Invalid `hmac`", fmt.Sprintf("Unable to decode base64 hmac key, got error: %s", err))
			return
		}
	case hmacSuppliedWriteOnly:
		tflog.Trace(ctx, "hmac provided in `hmac_wo` field")
		encoded := configData.HmacWriteOnly.ValueString()
		var err error
		byteKey, err = base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			resp.Diagnostics.AddError("Invalid `hmac_wo`", fmt.Sprintf("Unable to decode base64 hmac key, got error: %s", err))
			return
		}
		// If we're not generating a new HMAC, don't leak the write-only
		// value back into the Optional+Computed `hmac` field.
		if !planData.GenerateHmac.ValueBool() {
			planData.Hmac = types.StringNull()
			configData.Hmac = types.StringNull()
		}
	case planData.GenerateHmac.ValueBool():
		tflog.Trace(ctx, "hmac generation requested")
		byteKey = nil
	case !planData.Protected.ValueBool():
		tflog.Trace(ctx, "unprotected hmac requested")
		byteKey = nil
	default:
		tflog.Trace(ctx, "hmac config conflict")
		resp.Diagnostics.AddError(
			"Missing HMAC key",
			"Set `hmac`, `hmac_wo`, or `generate_hmac = true` so an HMAC key can be used to protect the NVS key.",
		)
		return
	}

	keyConfig := gopartgen.NvsKeyConfig{
		ProtectHmac:  planData.Protected.ValueBool(),
		GenerateHmac: planData.GenerateHmac.ValueBool(),
		HmacKey:      byteKey,
	}

	tflog.Trace(ctx, "generating encryption key")
	key, hmac, err := gopartgen.GenerateKey(keyConfig)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to generate encryption key, got error: %s", err))
		return
	}

	planData.Id = types.StringValue(uuid.NewString())
	planData.Key = types.StringValue(base64.StdEncoding.EncodeToString(key))

	if !hmacSuppliedWriteOnly {
		planData.Hmac = types.StringValue(base64.StdEncoding.EncodeToString(hmac))
	}

	tflog.Trace(ctx, "created NVS encryption key")

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &planData)...)
}

func (r *NvsEncryptionKeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	tflog.Trace(ctx, "NVS encryption key Read")
	var data NvsEncryptionKeyResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *NvsEncryptionKeyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	tflog.Trace(ctx, "NVS encryption key Update")
	// In-place updates are intentionally not supported:
	//   - protected / generate_hmac / hmac / hmac_wo_version all force replace
	//   - hmac_wo is write-only (not persisted to state), so changes to it are
	//     invisible to Terraform's diff; bump hmac_wo_version to rotate it
	// If we ever reach here, something unexpected changed. Fail loudly rather
	// than silently keeping a stale key.
	resp.Diagnostics.AddError(
		"In-place update not supported",
		"The NVS encryption key cannot be updated in place. To rotate the HMAC key, change `hmac_wo` and bump `hmac_wo_version` to force a replacement.",
	)
}

func (r *NvsEncryptionKeyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	tflog.Trace(ctx, "NVS encryption key Delete")
	var data NvsEncryptionKeyResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	tflog.Warn(ctx, "deleting NVS encryption key", map[string]any{"id": data.Id.ValueString()})
}

func (r *NvsEncryptionKeyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	tflog.Trace(ctx, "NVS encryption key Import")
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
