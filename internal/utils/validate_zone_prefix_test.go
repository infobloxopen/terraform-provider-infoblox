package utils_test

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"

	internaltypes "github.com/infobloxopen/terraform-provider-infoblox/internal/types"
	"github.com/infobloxopen/terraform-provider-infoblox/internal/utils"
)

func TestValidateZonePrefixConfig(t *testing.T) {
	null := internaltypes.NewCaseInsensitiveStringValueNull()
	prefix := internaltypes.NewCaseInsensitiveStringValue

	tests := []struct {
		name       string
		fqdn       types.String
		zoneFormat types.String
		prefix     attr.Value
		wantError  string
		wantWarn   string
	}{
		{name: "classless without prefix", fqdn: types.StringValue("10.44.0.0/29"), zoneFormat: types.StringValue("IPV4"), prefix: null,
			wantError: `prefix = "0/29" creates the zone 0/29.0.44.10.in-addr.arpa`},
		{name: "classless /25 without prefix", fqdn: types.StringValue("10.44.0.128/25"), zoneFormat: types.StringValue("IPV4"), prefix: null,
			wantError: `prefix = "128/25" creates the zone 128/25.0.44.10.in-addr.arpa`},
		{name: "classless /31 without prefix", fqdn: types.StringValue("10.44.0.200/31"), zoneFormat: types.StringValue("IPV4"), prefix: null,
			wantError: `prefix = "200/31"`},
		{name: "classless with prefix", fqdn: types.StringValue("10.44.0.0/29"), zoneFormat: types.StringValue("IPV4"), prefix: prefix("0/29")},
		{name: "classless with named prefix", fqdn: types.StringValue("10.44.0.8/29"), zoneFormat: types.StringValue("IPV4"), prefix: prefix("sub-B")},
		{name: "/24 with prefix", fqdn: types.StringValue("10.44.0.0/24"), zoneFormat: types.StringValue("IPV4"), prefix: prefix("0/29"), wantWarn: "Prefix Is Ignored"},
		{name: "/24 without prefix", fqdn: types.StringValue("10.44.0.0/24"), zoneFormat: types.StringValue("IPV4"), prefix: null},
		{name: "IPv6 /68 without prefix", fqdn: types.StringValue("2001:db8::/68"), zoneFormat: types.StringValue("IPV6"), prefix: null},
		{name: "IPv6 /68 with prefix", fqdn: types.StringValue("2001:db8::/68"), zoneFormat: types.StringValue("IPV6"), prefix: prefix("0/68"), wantWarn: "Prefix Is Ignored"},
		{name: "forward zone without prefix", fqdn: types.StringValue("example.com"), zoneFormat: types.StringNull(), prefix: null},
		{name: "forward zone with prefix", fqdn: types.StringValue("example.com"), zoneFormat: types.StringNull(), prefix: prefix("128/26"), wantWarn: "Prefix Is Ignored"},
		{name: "classless CIDR without zone_format", fqdn: types.StringValue("10.44.0.0/29"), zoneFormat: types.StringNull(), prefix: prefix("0/29"),
			wantWarn: `For a reverse zone, set zone_format = "IPV4" and prefix = "0/29"`},
		{name: "classless /25 without zone_format or prefix", fqdn: types.StringValue("10.44.0.128/25"), zoneFormat: types.StringNull(), prefix: null,
			wantWarn: `set zone_format = "IPV4" and prefix = "128/25"`},
		{name: "classless /31 with FORWARD zone_format", fqdn: types.StringValue("10.44.0.200/31"), zoneFormat: types.StringValue("FORWARD"), prefix: null,
			wantWarn: `set zone_format = "IPV4" and prefix = "200/31"`},
		{name: "/24 without zone_format", fqdn: types.StringValue("10.44.0.0/24"), zoneFormat: types.StringNull(), prefix: null,
			wantWarn: `set zone_format = "IPV4".`},
		{name: "IPv6 CIDR without zone_format", fqdn: types.StringValue("2001:db8::/64"), zoneFormat: types.StringNull(), prefix: null,
			wantWarn: `set zone_format = "IPV6".`},
		{name: "zone_format lower case", fqdn: types.StringValue("10.44.0.0/29"), zoneFormat: types.StringValue("ipv4"), prefix: null, wantError: `prefix = "0/29"`},
		{name: "unknown fqdn", fqdn: types.StringUnknown(), zoneFormat: types.StringValue("IPV4"), prefix: null},
		{name: "unknown zone_format", fqdn: types.StringValue("10.44.0.0/29"), zoneFormat: types.StringUnknown(), prefix: null},
		{name: "unknown prefix", fqdn: types.StringValue("10.44.0.0/29"), zoneFormat: types.StringValue("IPV4"), prefix: internaltypes.NewCaseInsensitiveStringValueUnknown()},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var diags diag.Diagnostics
			utils.ValidateZonePrefixConfig(tt.fqdn, tt.zoneFormat, tt.prefix, path.Root("nios").AtName("prefix"), &diags)

			errs, warns := diags.Errors(), diags.Warnings()
			switch {
			case tt.wantError != "":
				if len(errs) != 1 || !strings.Contains(errs[0].Detail(), tt.wantError) {
					t.Fatalf("want one error containing %q, got %v", tt.wantError, diags)
				}
			case len(errs) != 0:
				t.Fatalf("want no error, got %v", errs)
			}
			switch {
			case tt.wantWarn == "" && len(warns) != 0:
				t.Fatalf("want no warning, got %v", warns)
			case tt.wantWarn != "" && (len(warns) != 1 || !strings.Contains(warns[0].Summary()+": "+warns[0].Detail(), tt.wantWarn)):
				t.Fatalf("want one warning containing %q, got %v", tt.wantWarn, warns)
			}
		})
	}
}
