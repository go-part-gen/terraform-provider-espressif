package validation

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"

	"github.com/hashicorp/terraform-plugin-framework-validators/helpers/validatordiag"
	"github.com/hashicorp/terraform-plugin-framework-validators/helpers/validatorfuncerr"
)

var _ validator.Int32 = powerOfValidator{}
var _ function.Int32ParameterValidator = powerOfValidator{}

type powerOfValidator struct {
	exp int32
}

func (validator powerOfValidator) Description(_ context.Context) string {
	return fmt.Sprintf("value must be a power of %d", validator.exp)
}

func (validator powerOfValidator) MarkdownDescription(ctx context.Context) string {
	return validator.Description(ctx)
}

func (v powerOfValidator) ValidateInt32(ctx context.Context, request validator.Int32Request, response *validator.Int32Response) {
	if request.ConfigValue.IsNull() || request.ConfigValue.IsUnknown() {
		return
	}

	if request.ConfigValue.ValueInt32()%v.exp != 0 {
		response.Diagnostics.Append(validatordiag.InvalidAttributeValueDiagnostic(
			request.Path,
			v.Description(ctx),
			fmt.Sprintf("%d", request.ConfigValue.ValueInt32()),
		))
	}
}

func (v powerOfValidator) ValidateParameterInt32(ctx context.Context, request function.Int32ParameterValidatorRequest, response *function.Int32ParameterValidatorResponse) {
	if request.Value.IsNull() || request.Value.IsUnknown() {
		return
	}

	if request.Value.ValueInt32()%v.exp != 0 {
		response.Error = validatorfuncerr.InvalidParameterValueFuncError(
			request.ArgumentPosition,
			v.Description(ctx),
			fmt.Sprintf("%d", request.Value.ValueInt32()),
		)
	}
}

// PowerOf returns an AttributeValidator which ensures that any configured
// attribute or function parameter value:
//
//   - Is a number, which can be represented by a 32-bit integer.
//   - Is a power of the given value.
//
// Null (unconfigured) and unknown (known after apply) values are skipped.
func PowerOf(expVal int32) powerOfValidator {
	return powerOfValidator{
		exp: expVal,
	}
}
