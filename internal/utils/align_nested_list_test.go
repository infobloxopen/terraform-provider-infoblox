package utils_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/infobloxopen/terraform-provider-infoblox/internal/utils"
)

var serverAttrTypes = map[string]attr.Type{
	"name":     types.StringType,
	"address":  types.StringType,
	"tsig_key": types.StringType,
	"stealth":  types.BoolType,
}

func server(name, address string, tsigKey types.String, stealth types.Bool) attr.Value {
	return types.ObjectValueMust(serverAttrTypes, map[string]attr.Value{
		"name":     types.StringValue(name),
		"address":  types.StringValue(address),
		"tsig_key": tsigKey,
		"stealth":  stealth,
	})
}

func serverList(elems ...attr.Value) types.List {
	return types.ListValueMust(types.ObjectType{AttrTypes: serverAttrTypes}, elems)
}

func TestAlignNestedListToPlan(t *testing.T) {
	ctx := context.Background()
	keys := []string{"name", "address"}
	writeOnly := []string{"tsig_key", "stealth"}
	noKey, noStealth := types.StringNull(), types.BoolNull()
	key := types.StringValue("abc==")
	stealth := types.BoolValue(true)

	tests := []struct {
		name    string
		planned types.List
		resp    types.List
		want    types.List
	}{
		{
			name:    "order follows the plan",
			planned: serverList(server("v4", "2.3.3.4", noKey, noStealth), server("v6", "2001:db8::1", noKey, noStealth)),
			resp:    serverList(server("v6", "2001:db8::1", noKey, noStealth), server("v4", "2.3.3.4", noKey, noStealth)),
			want:    serverList(server("v4", "2.3.3.4", noKey, noStealth), server("v6", "2001:db8::1", noKey, noStealth)),
		},
		{
			name:    "write-only fields come from the plan",
			planned: serverList(server("ns1", "10.0.0.1", key, stealth)),
			resp:    serverList(server("ns1", "10.0.0.1", noKey, noStealth)),
			want:    serverList(server("ns1", "10.0.0.1", key, stealth)),
		},
		{
			name:    "same name, two addresses",
			planned: serverList(server("ns1", "10.0.0.1", key, noStealth), server("ns1", "2001:db8::1", noKey, stealth)),
			resp:    serverList(server("ns1", "2001:DB8::1", noKey, noStealth), server("ns1", "10.0.0.1", noKey, noStealth)),
			want:    serverList(server("ns1", "10.0.0.1", key, noStealth), server("ns1", "2001:DB8::1", noKey, stealth)),
		},
		{
			name:    "server added outside Terraform is kept, last",
			planned: serverList(server("ns1", "10.0.0.1", key, noStealth)),
			resp:    serverList(server("ns2", "10.0.0.2", noKey, noStealth), server("ns1", "10.0.0.1", noKey, noStealth)),
			want:    serverList(server("ns1", "10.0.0.1", key, noStealth), server("ns2", "10.0.0.2", noKey, noStealth)),
		},
		{
			name:    "server removed outside Terraform is not added back",
			planned: serverList(server("ns1", "10.0.0.1", key, noStealth), server("ns2", "10.0.0.2", noKey, noStealth)),
			resp:    serverList(server("ns2", "10.0.0.2", noKey, noStealth)),
			want:    serverList(server("ns2", "10.0.0.2", noKey, noStealth)),
		},
		{
			name:    "null plan (import) returns the response",
			planned: types.ListNull(types.ObjectType{AttrTypes: serverAttrTypes}),
			resp:    serverList(server("ns1", "10.0.0.1", noKey, noStealth)),
			want:    serverList(server("ns1", "10.0.0.1", noKey, noStealth)),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, diags := utils.AlignNestedListToPlan(ctx, tt.planned, tt.resp, keys, writeOnly)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
			if !got.Equal(tt.want) {
				t.Fatalf("got %v\nwant %v", got, tt.want)
			}
		})
	}
}
