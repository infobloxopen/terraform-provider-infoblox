package dns

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/infobloxopen/terraform-provider-infoblox/internal/core"
	coremodel "github.com/infobloxopen/terraform-provider-infoblox/internal/core/model/dns"
	"github.com/infobloxopen/terraform-provider-infoblox/internal/flex"
)

// fakeRecordAService returns fixed Read and List results.
type fakeRecordAService struct {
	readStatus int
	listResult []*coremodel.RecordA
}

func (f *fakeRecordAService) Create(context.Context, *coremodel.RecordA, *core.Options) (*coremodel.RecordA, *http.Response, error) {
	return nil, nil, errors.New("not implemented")
}

func (f *fakeRecordAService) Read(context.Context, string, *core.Options) (*coremodel.RecordA, *http.Response, error) {
	return nil, &http.Response{StatusCode: f.readStatus}, errors.New(http.StatusText(f.readStatus))
}

func (f *fakeRecordAService) Update(context.Context, string, *coremodel.RecordA, *core.Options) (*coremodel.RecordA, *http.Response, error) {
	return nil, nil, errors.New("not implemented")
}

func (f *fakeRecordAService) Delete(context.Context, string) (*http.Response, error) {
	return nil, errors.New("not implemented")
}

func (f *fakeRecordAService) List(context.Context, *core.ListOptions) ([]*coremodel.RecordA, *http.Response, string, error) {
	return f.listResult, &http.Response{StatusCode: http.StatusOK}, "", nil
}

func testRecordA(ref string, extAttrs map[string]any) *coremodel.RecordA {
	name, ip, view := "r.example.com", "10.0.0.200", "default"
	return &coremodel.RecordA{
		Id:   &ref,
		NIOS: &coremodel.NIOSRecordAExt{Name: &name, Ipv4addr: &ip, View: &view, ExtAttrs: extAttrs},
	}
}

// TestRecordAReadNotFound covers Read when NIOS returns 404 for the ref in state (NPA-3301).
func TestRecordAReadNotFound(t *testing.T) {
	ctx := context.Background()
	const oldRef, newRef = "record:a/old:r.example.com/default", "record:a/new:r.example.com/default"
	tfID := map[string]any{flex.TerraformInternalID: "id-1"}

	tests := []struct {
		name        string
		stateEAs    map[string]any // EAs in state; nil = imported, never applied
		readStatus  int
		listResult  []*coremodel.RecordA
		wantRemoved bool
		wantID      string
		wantError   bool
	}{
		{name: "imported, deleted in NIOS before apply", stateEAs: nil, readStatus: http.StatusNotFound, wantRemoved: true},
		{name: "deleted in NIOS", stateEAs: tfID, readStatus: http.StatusNotFound, wantRemoved: true},
		{name: "ref changed in NIOS", stateEAs: tfID, readStatus: http.StatusNotFound, listResult: []*coremodel.RecordA{testRecordA(newRef, tfID)}, wantID: newRef},
		{name: "server error is reported", stateEAs: nil, readStatus: http.StatusInternalServerError, wantError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &RecordAResource{backend: core.BackendNIOS, service: &fakeRecordAService{readStatus: tt.readStatus, listResult: tt.listResult}}

			var schemaResp resource.SchemaResponse
			r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
			var identityResp resource.IdentitySchemaResponse
			r.IdentitySchema(ctx, resource.IdentitySchemaRequest{}, &identityResp)

			var diags diag.Diagnostics
			data := RecordAModel{
				NIOS: types.ObjectNull(NIOSRecordAAttrTypes),
				UDDI: types.ObjectNull(UDDIRecordAAttrTypes),
			}
			data.Flatten(ctx, testRecordA(oldRef, tt.stateEAs), &diags)
			state := tfsdk.State{Schema: schemaResp.Schema}
			diags.Append(state.Set(ctx, &data)...)
			if diags.HasError() {
				t.Fatalf("building state: %v", diags)
			}

			identityType := identityResp.IdentitySchema.Type().TerraformType(ctx)
			resp := &resource.ReadResponse{
				State:    state,
				Identity: &tfsdk.ResourceIdentity{Schema: identityResp.IdentitySchema, Raw: tftypes.NewValue(identityType, nil)},
			}
			r.Read(ctx, resource.ReadRequest{State: state}, resp)

			if got := resp.Diagnostics.HasError(); got != tt.wantError {
				t.Fatalf("error = %v, want %v: %v", got, tt.wantError, resp.Diagnostics)
			}
			if got := resp.State.Raw.IsNull(); got != tt.wantRemoved {
				t.Fatalf("removed from state = %v, want %v", got, tt.wantRemoved)
			}
			if tt.wantID != "" {
				var got RecordAModel
				resp.State.Get(ctx, &got)
				if got.Id.ValueString() != tt.wantID {
					t.Fatalf("id = %q, want %q", got.Id.ValueString(), tt.wantID)
				}
			}
		})
	}
}

// TestDataSourceFlattenResultsEmpty checks that no match gives an empty list, not null (NPA-3098).
func TestDataSourceFlattenResultsEmpty(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics

	caa := &RecordCaaDataSourceModel{}
	caa.FlattenResults(ctx, nil, &diags)
	a := &RecordADataSourceModel{}
	a.FlattenResults(ctx, []*coremodel.RecordA{}, &diags)

	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	for name, got := range map[string]types.List{"record_caa": caa.Results, "record_a": a.Results} {
		if got.IsNull() || got.IsUnknown() || len(got.Elements()) != 0 {
			t.Errorf("%s results = %v, want empty list", name, got)
		}
	}
}
