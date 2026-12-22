package inherited

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// The test schema has three fields governed by one use flag, like the blackout
// settings on a network: an Int64, a Bool and an Object.
var (
	objAttrTypes = map[string]attr.Type{"enable": types.BoolType}
	objTfType    = tftypes.Object{AttributeTypes: map[string]tftypes.Type{"enable": tftypes.Bool}}
	configTfType = tftypes.Object{AttributeTypes: map[string]tftypes.Type{"ttl": tftypes.Number, "flag": tftypes.Bool, "obj": objTfType}}
	ttlPath      = path.Root("ttl")
	flagPath     = path.Root("flag")
	objPath      = path.Root("obj")
	testSchema   = schema.Schema{Attributes: map[string]schema.Attribute{
		"ttl":  schema.Int64Attribute{Optional: true, Computed: true},
		"flag": schema.BoolAttribute{Optional: true, Computed: true},
		"obj": schema.SingleNestedAttribute{Optional: true, Computed: true, Attributes: map[string]schema.Attribute{
			"enable": schema.BoolAttribute{Optional: true},
		}},
	}}
	nullTtl  = tftypes.NewValue(tftypes.Number, nil)
	nullFlag = tftypes.NewValue(tftypes.Bool, nil)
	nullObj  = tftypes.NewValue(objTfType, nil)
	setObj   = tftypes.NewValue(objTfType, map[string]tftypes.Value{"enable": tftypes.NewValue(tftypes.Bool, true)})
)

func config(ttl, flag, obj tftypes.Value) tfsdk.Config {
	return tfsdk.Config{Schema: testSchema, Raw: tftypes.NewValue(configTfType, map[string]tftypes.Value{"ttl": ttl, "flag": flag, "obj": obj})}
}

func TestNullWhenUnsetInt64(t *testing.T) {
	cases := []struct {
		name     string
		config   tfsdk.Config
		wantNull bool
	}{
		{"field and siblings unset: plan null", config(nullTtl, nullFlag, nullObj), true},
		{"field set: keep plan", config(tftypes.NewValue(tftypes.Number, 300), nullFlag, nullObj), false},
		{"bool sibling set: keep plan", config(nullTtl, tftypes.NewValue(tftypes.Bool, false), nullObj), false},
		{"object sibling set: keep plan", config(nullTtl, nullFlag, setObj), false},
		{"sibling unknown: keep plan", config(nullTtl, tftypes.NewValue(tftypes.Bool, tftypes.UnknownValue), nullObj), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var cv types.Int64
			tc.config.GetAttribute(context.Background(), ttlPath, &cv)
			req := planmodifier.Int64Request{Config: tc.config, ConfigValue: cv, PlanValue: types.Int64Value(300), StateValue: types.Int64Value(300)}
			resp := &planmodifier.Int64Response{PlanValue: req.PlanValue}
			NullWhenUnsetInt64(flagPath, objPath).PlanModifyInt64(context.Background(), req, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}
			if got := resp.PlanValue.IsNull(); got != tc.wantNull {
				t.Errorf("plan null = %v, want %v (plan %s)", got, tc.wantNull, resp.PlanValue)
			}
		})
	}
}

func TestNullWhenUnsetBool(t *testing.T) {
	cases := []struct {
		name     string
		config   tfsdk.Config
		wantNull bool
	}{
		{"field and siblings unset: plan null", config(nullTtl, nullFlag, nullObj), true},
		{"field set to false: keep plan", config(nullTtl, tftypes.NewValue(tftypes.Bool, false), nullObj), false},
		{"int sibling set: keep plan", config(tftypes.NewValue(tftypes.Number, 300), nullFlag, nullObj), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var cv types.Bool
			tc.config.GetAttribute(context.Background(), flagPath, &cv)
			req := planmodifier.BoolRequest{Config: tc.config, ConfigValue: cv, PlanValue: types.BoolValue(true), StateValue: types.BoolValue(true)}
			resp := &planmodifier.BoolResponse{PlanValue: req.PlanValue}
			NullWhenUnsetBool(ttlPath, objPath).PlanModifyBool(context.Background(), req, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}
			if got := resp.PlanValue.IsNull(); got != tc.wantNull {
				t.Errorf("plan null = %v, want %v (plan %s)", got, tc.wantNull, resp.PlanValue)
			}
		})
	}
}

func TestNullWhenUnsetBoolDefault(t *testing.T) {
	unknownObj := tftypes.NewValue(objTfType, tftypes.UnknownValue)
	cases := []struct {
		name   string
		config tfsdk.Config
		want   types.Bool
	}{
		{"field and siblings unset: plan null", config(nullTtl, nullFlag, nullObj), types.BoolNull()},
		{"field set to true: keep plan", config(nullTtl, tftypes.NewValue(tftypes.Bool, true), nullObj), types.BoolValue(true)},
		{"field unset, object sibling set: plan default", config(nullTtl, nullFlag, setObj), types.BoolValue(false)},
		{"field unset, int sibling set: plan default", config(tftypes.NewValue(tftypes.Number, 300), nullFlag, nullObj), types.BoolValue(false)},
		{"field unset, sibling unknown: keep plan", config(nullTtl, nullFlag, unknownObj), types.BoolValue(true)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var cv types.Bool
			tc.config.GetAttribute(context.Background(), flagPath, &cv)
			req := planmodifier.BoolRequest{Config: tc.config, ConfigValue: cv, PlanValue: types.BoolValue(true), StateValue: types.BoolValue(true)}
			resp := &planmodifier.BoolResponse{PlanValue: req.PlanValue}
			NullWhenUnsetBoolDefault(false, ttlPath, objPath).PlanModifyBool(context.Background(), req, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}
			if !resp.PlanValue.Equal(tc.want) {
				t.Errorf("plan = %s, want %s", resp.PlanValue, tc.want)
			}
		})
	}
}

func TestNullWhenUnsetObject(t *testing.T) {
	stateObj := types.ObjectValueMust(objAttrTypes, map[string]attr.Value{"enable": types.BoolValue(true)})
	cases := []struct {
		name     string
		config   tfsdk.Config
		wantNull bool
	}{
		{"field and siblings unset: plan null", config(nullTtl, nullFlag, nullObj), true},
		{"field set: keep plan", config(nullTtl, nullFlag, setObj), false},
		{"bool sibling set: keep plan", config(nullTtl, tftypes.NewValue(tftypes.Bool, true), nullObj), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var cv types.Object
			tc.config.GetAttribute(context.Background(), objPath, &cv)
			req := planmodifier.ObjectRequest{Config: tc.config, ConfigValue: cv, PlanValue: stateObj, StateValue: stateObj}
			resp := &planmodifier.ObjectResponse{PlanValue: req.PlanValue}
			NullWhenUnsetObject(ttlPath, flagPath).PlanModifyObject(context.Background(), req, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}
			if got := resp.PlanValue.IsNull(); got != tc.wantNull {
				t.Errorf("plan null = %v, want %v (plan %s)", got, tc.wantNull, resp.PlanValue)
			}
			if tc.wantNull && !resp.PlanValue.Type(context.Background()).Equal(stateObj.Type(context.Background())) {
				t.Errorf("null plan lost its attribute types: %s", resp.PlanValue.Type(context.Background()))
			}
		})
	}
}
