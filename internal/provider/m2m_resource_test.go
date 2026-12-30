package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

// The API can return M2M roles in a different order than we sent them, so roles must use UnorderedStringListType.
// Without it, applies fail with "Provider produced inconsistent result after apply".
func TestM2MSchema_RolesIgnoreOrder(t *testing.T) {
	resp := &resource.SchemaResponse{}
	NewM2MResource().Schema(context.Background(), resource.SchemaRequest{}, resp)

	roles, ok := resp.Schema.Attributes["roles"].(schema.ListAttribute)
	if !ok {
		t.Fatalf("expected roles to be a ListAttribute, got %T", resp.Schema.Attributes["roles"])
	}
	if _, ok := roles.CustomType.(UnorderedStringListType); !ok {
		t.Fatalf("expected roles to use UnorderedStringListType, got %T", roles.CustomType)
	}
}
