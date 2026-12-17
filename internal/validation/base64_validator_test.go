package validation

import (
	"context"
	"encoding/base64"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestBase64Validator_Description(t *testing.T) {
	t.Parallel()

	v := Base64Validator{}

	if got, want := v.Description(context.Background()), "string must be a Base64 encoded value"; got != want {
		t.Errorf("Description() = %q, want %q", got, want)
	}
	if got := v.MarkdownDescription(context.Background()); got != v.Description(context.Background()) {
		t.Errorf("MarkdownDescription() = %q, want %q", got, v.Description(context.Background()))
	}
}

func TestBase64Validator_ValidateString(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name            string
		value           types.String
		wantDiagnostics int
	}{
		{
			name:            "valid base64 with padding",
			value:           types.StringValue(base64.StdEncoding.EncodeToString([]byte("hello world"))),
			wantDiagnostics: 0,
		},
		{
			name:            "valid base64 of empty input",
			value:           types.StringValue(base64.StdEncoding.EncodeToString([]byte{})),
			wantDiagnostics: 0,
		},
		{
			name:            "empty string is valid base64",
			value:           types.StringValue(""),
			wantDiagnostics: 0,
		},
		{
			name:            "null value is skipped",
			value:           types.StringNull(),
			wantDiagnostics: 0,
		},
		{
			name:            "unknown value is skipped",
			value:           types.StringUnknown(),
			wantDiagnostics: 0,
		},
		{
			name:            "invalid base64 produces diagnostic",
			value:           types.StringValue("not base64!!!"),
			wantDiagnostics: 1,
		},
		{
			name:            "string with illegal character produces diagnostic",
			value:           types.StringValue("a!!!="),
			wantDiagnostics: 1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			v := Base64Validator{}
			request := validator.StringRequest{
				Path:        path.Root("test"),
				ConfigValue: tc.value,
			}
			response := validator.StringResponse{}

			v.ValidateString(context.Background(), request, &response)

			if got := len(response.Diagnostics); got != tc.wantDiagnostics {
				t.Fatalf("ValidateString() diagnostics = %d, want %d (diagnostics: %v)", got, tc.wantDiagnostics, response.Diagnostics)
			}
		})
	}
}

func TestBase64Validator_ValidateParameterString(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		value     types.String
		wantError bool
	}{
		{
			name:      "valid base64 produces no error",
			value:     types.StringValue(base64.StdEncoding.EncodeToString([]byte("secret"))),
			wantError: false,
		},
		{
			name:      "empty string is valid base64",
			value:     types.StringValue(""),
			wantError: false,
		},
		{
			name:      "null value is skipped",
			value:     types.StringNull(),
			wantError: false,
		},
		{
			name:      "unknown value is skipped",
			value:     types.StringUnknown(),
			wantError: false,
		},
		{
			name:      "invalid base64 produces error",
			value:     types.StringValue("not base64!!!"),
			wantError: true,
		},
		{
			name:      "string with illegal character produces error",
			value:     types.StringValue("a!!!="),
			wantError: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			v := Base64Validator{}
			request := function.StringParameterValidatorRequest{
				ArgumentPosition: 0,
				Value:            tc.value,
			}
			response := function.StringParameterValidatorResponse{}

			v.ValidateParameterString(context.Background(), request, &response)

			if tc.wantError && response.Error == nil {
				t.Fatalf("ValidateParameterString() expected an error, got none")
			}
			if !tc.wantError && response.Error != nil {
				t.Fatalf("ValidateParameterString() unexpected error: %v", response.Error)
			}
		})
	}
}
