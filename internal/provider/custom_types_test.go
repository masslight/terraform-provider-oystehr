package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func unorderedList(t *testing.T, values ...string) UnorderedStringListValue {
	t.Helper()
	return UnorderedStringListValue{convertStringSliceToList(context.Background(), values)}
}

func TestUnorderedStringListSemanticEquals(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name     string
		proposed UnorderedStringListValue
		prior    UnorderedStringListValue
		want     bool
	}{
		{"same order", unorderedList(t, "a", "b"), unorderedList(t, "a", "b"), true},
		{"different order", unorderedList(t, "b", "a"), unorderedList(t, "a", "b"), true},
		{"both empty", unorderedList(t), unorderedList(t), true},
		{"different elements", unorderedList(t, "a", "c"), unorderedList(t, "a", "b"), false},
		{"element added", unorderedList(t, "a", "b", "c"), unorderedList(t, "a", "b"), false},
		{"element removed", unorderedList(t, "a"), unorderedList(t, "a", "b"), false},
		{"duplicates with same multiplicity", unorderedList(t, "a", "b", "a"), unorderedList(t, "a", "a", "b"), true},
		{"duplicates with different multiplicity", unorderedList(t, "a", "a", "b"), unorderedList(t, "a", "b", "b"), false},
		{"empty vs null", unorderedList(t), UnorderedStringListValue{types.ListNull(types.StringType)}, false},
		{"unknown prior", unorderedList(t, "a"), UnorderedStringListValue{types.ListUnknown(types.StringType)}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, diags := tt.proposed.ListSemanticEquals(ctx, tt.prior)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
			if got != tt.want {
				t.Fatalf("ListSemanticEquals() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUnorderedStringListSemanticEquals_WrongTypeReturnsError(t *testing.T) {
	_, diags := unorderedList(t, "a").ListSemanticEquals(context.Background(), types.ListValueMust(types.StringType, []attr.Value{types.StringValue("a")}))
	if !diags.HasError() {
		t.Fatal("expected an error diagnostic for a value of a different type")
	}
}

func TestUnorderedStringListType_RoundTripsThroughTerraformValue(t *testing.T) {
	ctx := context.Background()
	original := unorderedList(t, "b", "a")

	tfValue, err := original.ToTerraformValue(ctx)
	if err != nil {
		t.Fatalf("ToTerraformValue: %v", err)
	}
	decoded, err := NewUnorderedStringListType().ValueFromTerraform(ctx, tfValue)
	if err != nil {
		t.Fatalf("ValueFromTerraform: %v", err)
	}
	if _, ok := decoded.(UnorderedStringListValue); !ok {
		t.Fatalf("expected UnorderedStringListValue, got %T", decoded)
	}
	if !decoded.Equal(original) {
		t.Fatalf("round trip changed the value (order must be preserved): got %v, want %v", decoded, original)
	}
}
