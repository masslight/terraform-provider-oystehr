package provider

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const testM2MID = "m2m-1"

// fakeM2MAPI serves the M2M endpoints and always returns apiRoles, in that order, as the M2M's roles.
type fakeM2MAPI struct {
	apiRoles []string
}

func (f *fakeM2MAPI) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Path != "/v1/m2m/"+testM2MID || (req.Method != http.MethodGet && req.Method != http.MethodPatch) {
		return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(strings.NewReader("{}")), Request: req}, nil
	}
	roles := make([]map[string]string, len(f.apiRoles))
	for i, id := range f.apiRoles {
		roles[i] = map[string]string{"id": id, "name": "role-" + id}
	}
	body, _ := json.Marshal(map[string]any{
		"id":           testM2MID,
		"clientId":     "client-1",
		"profile":      "Device/1",
		"name":         "E2E_M2M_CLIENT",
		"accessPolicy": map[string]any{"rule": []any{}},
		"roles":        roles,
	})
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(string(body))),
		Request:    req,
	}, nil
}

// newTestProviderServer returns a configured provider server whose HTTP calls are answered by api.
func newTestProviderServer(t *testing.T, api http.RoundTripper) (tfprotov6.ProviderServer, tftypes.Object) {
	t.Helper()
	ctx := context.Background()

	original := http.DefaultTransport
	http.DefaultTransport = api
	t.Cleanup(func() { http.DefaultTransport = original })

	server, err := providerserver.NewProtocol6WithError(New("test")())()
	if err != nil {
		t.Fatalf("creating provider server: %v", err)
	}

	schemaResp, err := server.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
	if err != nil || hasErrorDiagnostics(schemaResp.Diagnostics) {
		t.Fatalf("GetProviderSchema: %v %v", err, schemaResp.Diagnostics)
	}

	providerType := schemaResp.Provider.ValueType().(tftypes.Object)
	providerConfig := objectWithNulls(providerType, map[string]tftypes.Value{
		"project_id":   tftypes.NewValue(tftypes.String, "project-1"),
		"access_token": tftypes.NewValue(tftypes.String, "token"),
	})
	configResp, err := server.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{Config: dynamicValue(t, providerType, providerConfig)})
	if err != nil || hasErrorDiagnostics(configResp.Diagnostics) {
		t.Fatalf("ConfigureProvider: %v %v", err, configResp.Diagnostics)
	}

	return server, schemaResp.ResourceSchemas["oystehr_m2m"].ValueType().(tftypes.Object)
}

func objectWithNulls(objType tftypes.Object, values map[string]tftypes.Value) tftypes.Value {
	attrs := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		if v, ok := values[name]; ok {
			attrs[name] = v
		} else {
			attrs[name] = tftypes.NewValue(attrType, nil)
		}
	}
	return tftypes.NewValue(objType, attrs)
}

func dynamicValue(t *testing.T, objType tftypes.Object, value tftypes.Value) *tfprotov6.DynamicValue {
	t.Helper()
	dv, err := tfprotov6.NewDynamicValue(objType, value)
	if err != nil {
		t.Fatalf("NewDynamicValue: %v", err)
	}
	return &dv
}

func hasErrorDiagnostics(diags []*tfprotov6.Diagnostic) bool {
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			return true
		}
	}
	return false
}

func m2mStateValue(objType tftypes.Object, roles []string) tftypes.Value {
	roleValues := make([]tftypes.Value, len(roles))
	for i, r := range roles {
		roleValues[i] = tftypes.NewValue(tftypes.String, r)
	}
	accessPolicyType := objType.AttributeTypes["access_policy"].(tftypes.Object)
	ruleType := accessPolicyType.AttributeTypes["rule"].(tftypes.List)
	return objectWithNulls(objType, map[string]tftypes.Value{
		"id":                    tftypes.NewValue(tftypes.String, testM2MID),
		"client_id":             tftypes.NewValue(tftypes.String, "client-1"),
		"client_secret":         tftypes.NewValue(tftypes.String, "secret"),
		"client_secret_version": tftypes.NewValue(tftypes.Number, 0),
		"profile":               tftypes.NewValue(tftypes.String, "Device/1"),
		"name":                  tftypes.NewValue(tftypes.String, "E2E_M2M_CLIENT"),
		"access_policy": tftypes.NewValue(accessPolicyType, map[string]tftypes.Value{
			"rule": tftypes.NewValue(ruleType, []tftypes.Value{}),
		}),
		"roles": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, roleValues),
	})
}

func rolesFromState(t *testing.T, objType tftypes.Object, state *tfprotov6.DynamicValue) []string {
	t.Helper()
	value, err := state.Unmarshal(objType)
	if err != nil {
		t.Fatalf("unmarshal state: %v", err)
	}
	var attrs map[string]tftypes.Value
	if err := value.As(&attrs); err != nil {
		t.Fatalf("state as object: %v", err)
	}
	var roleValues []tftypes.Value
	if err := attrs["roles"].As(&roleValues); err != nil {
		t.Fatalf("roles as list: %v", err)
	}
	roles := make([]string, len(roleValues))
	for i, v := range roleValues {
		if err := v.As(&roles[i]); err != nil {
			t.Fatalf("role as string: %v", err)
		}
	}
	return roles
}

func assertRoles(t *testing.T, got, want []string) {
	t.Helper()
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("roles = %v, want %v", got, want)
	}
}

// Reproduces the CI failure: the plan adds a second role and the API returns both roles in the opposite order. The new state must keep the planned
// order, otherwise Terraform reports "Provider produced inconsistent result after apply".
func TestM2MApply_RolesReturnedInDifferentOrder_KeepsPlannedOrder(t *testing.T) {
	server, objType := newTestProviderServer(t, &fakeM2MAPI{apiRoles: []string{"role-b", "role-a"}})

	prior := m2mStateValue(objType, []string{"role-a"})
	planned := m2mStateValue(objType, []string{"role-a", "role-b"})

	resp, err := server.ApplyResourceChange(context.Background(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName:     "oystehr_m2m",
		PriorState:   dynamicValue(t, objType, prior),
		PlannedState: dynamicValue(t, objType, planned),
		Config:       dynamicValue(t, objType, planned),
	})
	if err != nil || hasErrorDiagnostics(resp.Diagnostics) {
		t.Fatalf("ApplyResourceChange: %v %v", err, resp.Diagnostics)
	}

	assertRoles(t, rolesFromState(t, objType, resp.NewState), []string{"role-a", "role-b"})
}

// A real difference in the set of roles must still come from the API, so Terraform can detect it.
func TestM2MApply_RolesReturnedDifferent_UsesAPIValue(t *testing.T) {
	server, objType := newTestProviderServer(t, &fakeM2MAPI{apiRoles: []string{"role-c", "role-a"}})

	prior := m2mStateValue(objType, []string{"role-a"})
	planned := m2mStateValue(objType, []string{"role-a", "role-b"})

	resp, err := server.ApplyResourceChange(context.Background(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName:     "oystehr_m2m",
		PriorState:   dynamicValue(t, objType, prior),
		PlannedState: dynamicValue(t, objType, planned),
		Config:       dynamicValue(t, objType, planned),
	})
	if err != nil || hasErrorDiagnostics(resp.Diagnostics) {
		t.Fatalf("ApplyResourceChange: %v %v", err, resp.Diagnostics)
	}

	assertRoles(t, rolesFromState(t, objType, resp.NewState), []string{"role-c", "role-a"})
}

// Refresh must not turn an order-only difference into drift, otherwise every plan shows a reorder that fails on apply.
func TestM2MRead_RolesReturnedInDifferentOrder_KeepsStateOrder(t *testing.T) {
	server, objType := newTestProviderServer(t, &fakeM2MAPI{apiRoles: []string{"role-b", "role-a"}})

	resp, err := server.ReadResource(context.Background(), &tfprotov6.ReadResourceRequest{
		TypeName:     "oystehr_m2m",
		CurrentState: dynamicValue(t, objType, m2mStateValue(objType, []string{"role-a", "role-b"})),
	})
	if err != nil || hasErrorDiagnostics(resp.Diagnostics) {
		t.Fatalf("ReadResource: %v %v", err, resp.Diagnostics)
	}

	assertRoles(t, rolesFromState(t, objType, resp.NewState), []string{"role-a", "role-b"})
}

// Real drift (a role removed outside Terraform) must still be reported on refresh.
func TestM2MRead_RoleRemovedRemotely_UsesAPIValue(t *testing.T) {
	server, objType := newTestProviderServer(t, &fakeM2MAPI{apiRoles: []string{"role-a"}})

	resp, err := server.ReadResource(context.Background(), &tfprotov6.ReadResourceRequest{
		TypeName:     "oystehr_m2m",
		CurrentState: dynamicValue(t, objType, m2mStateValue(objType, []string{"role-a", "role-b"})),
	})
	if err != nil || hasErrorDiagnostics(resp.Diagnostics) {
		t.Fatalf("ReadResource: %v %v", err, resp.Diagnostics)
	}

	assertRoles(t, rolesFromState(t, objType, resp.NewState), []string{"role-a"})
}
