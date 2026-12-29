package provider

import (
	"context"
	"fmt"
	"reflect"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/attr/xattr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/masslight/terraform-provider-oystehr/internal/client"
)

var _ basetypes.StringTypable = RuntimeType{}

type RuntimeType struct {
	basetypes.StringType
}

func (t RuntimeType) String() string {
	return "Runtime"
}

func (t RuntimeType) ValueType(_ context.Context) attr.Value {
	return RuntimeValue{}
}

func (t RuntimeType) ValueFromString(_ context.Context, in basetypes.StringValue) (basetypes.StringValuable, diag.Diagnostics) {
	return RuntimeValue{in}, nil
}

func (t RuntimeType) ValueFromTerraform(ct context.Context, in tftypes.Value) (attr.Value, error) {
	attrValue, err := t.StringType.ValueFromTerraform(ct, in)

	if err != nil {
		return nil, err
	}

	stringValue, ok := attrValue.(basetypes.StringValue)
	if !ok {
		return nil, fmt.Errorf("unexpected value of type %T", attrValue)
	}

	stringValuable, diags := t.ValueFromString(ct, stringValue)
	if diags.HasError() {
		return nil, fmt.Errorf("failed to convert value from string: %v", diags)
	}

	return stringValuable, nil
}

func (t RuntimeType) Equal(o attr.Type) bool {
	other, ok := o.(RuntimeType)
	if !ok {
		return false
	}
	return t.StringType.Equal(other.StringType)
}

func (t RuntimeType) GoType(_ context.Context) reflect.Type {
	return reflect.TypeOf("")
}

var _ basetypes.StringValuable = RuntimeValue{}
var _ xattr.ValidateableAttribute = RuntimeValue{}

type RuntimeValue struct {
	basetypes.StringValue
}

func (v RuntimeValue) Equal(o attr.Value) bool {
	otherVal, ok := o.(RuntimeValue)
	if !ok {
		return false
	}
	return v.StringValue.Equal(otherVal.StringValue)
}

func (v RuntimeValue) Type(ctx context.Context) attr.Type {
	return RuntimeType{}
}

func (v RuntimeValue) ValidateAttribute(ctx context.Context, req xattr.ValidateAttributeRequest, resp *xattr.ValidateAttributeResponse) {
	if v.IsNull() || v.IsUnknown() {
		return
	}

	value := v.ValueString()

	// Iterate through client.ValidRuntimes to check for value
	for _, runtime := range client.ValidRuntimes {
		if runtime == value {
			return
		}
	}
	resp.Diagnostics.AddAttributeError(
		req.Path,
		"Invalid Runtime Value",
		fmt.Sprintf("Runtime must be one of: %v.", client.ValidRuntimes),
	)
}

var _ basetypes.ListTypable = UnorderedStringListType{}

// UnorderedStringListType is a list of strings where order doesn't matter. The API can return M2M roles in a different
// order than we sent them, so two lists with the same items are treated as equal and the order from config/state is kept.
type UnorderedStringListType struct {
	basetypes.ListType
}

func NewUnorderedStringListType() UnorderedStringListType {
	return UnorderedStringListType{basetypes.ListType{ElemType: basetypes.StringType{}}}
}

func (t UnorderedStringListType) String() string {
	return "UnorderedStringList"
}

func (t UnorderedStringListType) ValueType(_ context.Context) attr.Value {
	return UnorderedStringListValue{}
}

func (t UnorderedStringListType) ValueFromList(_ context.Context, in basetypes.ListValue) (basetypes.ListValuable, diag.Diagnostics) {
	return UnorderedStringListValue{in}, nil
}

func (t UnorderedStringListType) ValueFromTerraform(ctx context.Context, in tftypes.Value) (attr.Value, error) {
	attrValue, err := t.ListType.ValueFromTerraform(ctx, in)
	if err != nil {
		return nil, err
	}

	listValue, ok := attrValue.(basetypes.ListValue)
	if !ok {
		return nil, fmt.Errorf("unexpected value of type %T", attrValue)
	}

	return UnorderedStringListValue{listValue}, nil
}

func (t UnorderedStringListType) Equal(o attr.Type) bool {
	other, ok := o.(UnorderedStringListType)
	if !ok {
		return false
	}
	return t.ListType.Equal(other.ListType)
}

var _ basetypes.ListValuableWithSemanticEquals = UnorderedStringListValue{}

type UnorderedStringListValue struct {
	basetypes.ListValue
}

func (v UnorderedStringListValue) Equal(o attr.Value) bool {
	other, ok := o.(UnorderedStringListValue)
	if !ok {
		return false
	}
	return v.ListValue.Equal(other.ListValue)
}

func (v UnorderedStringListValue) Type(_ context.Context) attr.Type {
	return NewUnorderedStringListType()
}

// ListSemanticEquals is called by the framework after create, update and read. Returning true makes it keep the prior
// value (plan or state) instead of the one returned by the API.
func (v UnorderedStringListValue) ListSemanticEquals(_ context.Context, priorValuable basetypes.ListValuable) (bool, diag.Diagnostics) {
	var diags diag.Diagnostics

	prior, ok := priorValuable.(UnorderedStringListValue)
	if !ok {
		diags.AddError("Equality Check Error", fmt.Sprintf("Expected value type %T but got %T.", v, priorValuable))
		return false, diags
	}

	if v.IsNull() || v.IsUnknown() || prior.IsNull() || prior.IsUnknown() {
		return false, diags
	}

	return sameItems(convertListToStringSlice(v.ListValue), convertListToStringSlice(prior.ListValue)), diags
}

// sameItems reports whether a and b contain the same strings the same number of times, in any order.
func sameItems(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	counts := make(map[string]int, len(a))
	for _, s := range a {
		counts[s]++
	}
	for _, s := range b {
		counts[s]--
		if counts[s] < 0 {
			return false
		}
	}
	return true
}
