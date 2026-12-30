package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestUnorderedStringListSemanticEquals(t *testing.T) {
	ctx := context.Background()
	list := func(values ...string) UnorderedStringListValue {
		return UnorderedStringListValue{convertStringSliceToList(ctx, values)}
	}

	tests := []struct {
		name  string
		a, b  UnorderedStringListValue
		equal bool
	}{
		{"different order", list("b", "a"), list("a", "b"), true},
		{"different items", list("a", "c"), list("a", "b"), false},
		{"item added", list("a", "b", "c"), list("a", "b"), false},
		{"duplicates counted", list("a", "a", "b"), list("a", "b", "b"), false},
		{"null is not equal to empty", list(), UnorderedStringListValue{types.ListNull(types.StringType)}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, diags := tt.a.ListSemanticEquals(ctx, tt.b)
			if diags.HasError() || got != tt.equal {
				t.Fatalf("ListSemanticEquals() = %v (%v), want %v", got, diags, tt.equal)
			}
		})
	}
}
