package validation

import (
	"context"
	"encoding/base64"

	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"

	"github.com/hashicorp/terraform-plugin-framework-validators/helpers/validatordiag"
	"github.com/hashicorp/terraform-plugin-framework-validators/helpers/validatorfuncerr"
)

var _ validator.String = Base64Validator{}
var _ function.StringParameterValidator = Base64Validator{}

type Base64Validator struct {
}

func (validator Base64Validator) Description(_ context.Context) string {
	return "string must be a Base64 encoded value"
}

func (validator Base64Validator) MarkdownDescription(ctx context.Context) string {
	return validator.Description(ctx)
}

func (v Base64Validator) ValidateString(ctx context.Context, request validator.StringRequest, response *validator.StringResponse) {
	if request.ConfigValue.IsNull() || request.ConfigValue.IsUnknown() {
		return
	}

	value := request.ConfigValue.ValueString()

	b64 := string(value) // Make it a non-Null string
	if _, err := base64.StdEncoding.DecodeString(b64); err != nil {
		response.Diagnostics.Append(validatordiag.InvalidAttributeValueDiagnostic(
			request.Path,
			v.Description(ctx),
			value,
		))
		return
	}
}

func (v Base64Validator) ValidateParameterString(ctx context.Context, request function.StringParameterValidatorRequest, response *function.StringParameterValidatorResponse) {
	if request.Value.IsNull() || request.Value.IsUnknown() {
		return
	}

	value := request.Value.ValueString()

	b64 := string(value) // Make it a non-Null string
	if _, err := base64.StdEncoding.DecodeString(b64); err != nil {
		response.Error = validatorfuncerr.InvalidParameterValueFuncError(
			request.ArgumentPosition,
			v.Description(ctx),
			value,
		)
		return
	}
}
