package validation

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestMultipleOfValidator_Description(t *testing.T) {
	t.Parallel()

	v := MultipleOf(4)

	if got, want := v.Description(context.Background()), "value must be a multiple of 4"; got != want {
		t.Errorf("Description() = %q, want %q", got, want)
	}
	if got := v.MarkdownDescription(context.Background()); got != v.Description(context.Background()) {
		t.Errorf("MarkdownDescription() = %q, want %q", got, v.Description(context.Background()))
	}
}

func TestMultipleOfValidator_ValidateInt32(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name            string
		multipleOf      int32
		value           types.Int32
		wantDiagnostics int
	}{
		{
			name:            "exact multiple produces no diagnostic",
			multipleOf:      4,
			value:           types.Int32Value(8),
			wantDiagnostics: 0,
		},
		{
			name:            "zero is a multiple of any non-zero value",
			multipleOf:      4,
			value:           types.Int32Value(0),
			wantDiagnostics: 0,
		},
		{
			name:            "negative multiple produces no diagnostic",
			multipleOf:      4,
			value:           types.Int32Value(-8),
			wantDiagnostics: 0,
		},
		{
			name:            "multiple of one is always valid",
			multipleOf:      1,
			value:           types.Int32Value(7),
			wantDiagnostics: 0,
		},
		{
			name:            "non-multiple produces diagnostic",
			multipleOf:      4,
			value:           types.Int32Value(7),
			wantDiagnostics: 1,
		},
		{
			name:            "negative non-multiple produces diagnostic",
			multipleOf:      4,
			value:           types.Int32Value(-7),
			wantDiagnostics: 1,
		},
		{
			name:            "one is not a multiple of four",
			multipleOf:      4,
			value:           types.Int32Value(1),
			wantDiagnostics: 1,
		},
		{
			name:            "null value is skipped",
			multipleOf:      4,
			value:           types.Int32Null(),
			wantDiagnostics: 0,
		},
		{
			name:            "unknown value is skipped",
			multipleOf:      4,
			value:           types.Int32Unknown(),
			wantDiagnostics: 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			v := MultipleOf(tc.multipleOf)
			request := validator.Int32Request{
				Path:        path.Root("test"),
				ConfigValue: tc.value,
			}
			response := validator.Int32Response{}

			v.ValidateInt32(context.Background(), request, &response)

			if got := len(response.Diagnostics); got != tc.wantDiagnostics {
				t.Fatalf("ValidateInt32() diagnostics = %d, want %d (diagnostics: %v)", got, tc.wantDiagnostics, response.Diagnostics)
			}

			if tc.wantDiagnostics > 0 {
				if got, want := response.Diagnostics[0].Summary(), "Invalid Attribute Value"; got != want {
					t.Errorf("ValidateInt32() diagnostic summary = %q, want %q", got, want)
				}
				wantDetail := fmt.Sprintf("value must be a multiple of %d", tc.multipleOf)
				if !strings.Contains(response.Diagnostics[0].Detail(), wantDetail) {
					t.Errorf("ValidateInt32() diagnostic detail %q does not contain %q", response.Diagnostics[0].Detail(), wantDetail)
				}
			}
		})
	}
}

func TestMultipleOfValidator_ValidateParameterInt32(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		multipleOf int32
		value      types.Int32
		wantError  bool
	}{
		{
			name:       "exact multiple produces no error",
			multipleOf: 4,
			value:      types.Int32Value(8),
			wantError:  false,
		},
		{
			name:       "zero produces no error",
			multipleOf: 4,
			value:      types.Int32Value(0),
			wantError:  false,
		},
		{
			name:       "negative multiple produces no error",
			multipleOf: 4,
			value:      types.Int32Value(-8),
			wantError:  false,
		},
		{
			name:       "non-multiple produces error",
			multipleOf: 4,
			value:      types.Int32Value(7),
			wantError:  true,
		},
		{
			name:       "negative non-multiple produces error",
			multipleOf: 4,
			value:      types.Int32Value(-7),
			wantError:  true,
		},
		{
			name:       "null value is skipped",
			multipleOf: 4,
			value:      types.Int32Null(),
			wantError:  false,
		},
		{
			name:       "unknown value is skipped",
			multipleOf: 4,
			value:      types.Int32Unknown(),
			wantError:  false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			v := MultipleOf(tc.multipleOf)
			request := function.Int32ParameterValidatorRequest{
				ArgumentPosition: 0,
				Value:            tc.value,
			}
			response := function.Int32ParameterValidatorResponse{}

			v.ValidateParameterInt32(context.Background(), request, &response)

			if tc.wantError && response.Error == nil {
				t.Fatalf("ValidateParameterInt32() expected an error, got none")
			}
			if !tc.wantError && response.Error != nil {
				t.Fatalf("ValidateParameterInt32() unexpected error: %v", response.Error)
			}
		})
	}
}
