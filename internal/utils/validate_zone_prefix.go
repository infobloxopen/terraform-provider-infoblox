package utils

import (
	"fmt"
	"net/netip"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ValidateZonePrefixConfig checks the RFC 2317 prefix of a NIOS zone. NIOS rejects an IPv4
// reverse zone with a 25-31 bit netmask (a classless zone) that has no prefix, and ignores the
// prefix on every other zone: fqdn "10.0.0.0/24" with prefix "0/29" still creates the /24 zone.
func ValidateZonePrefixConfig(fqdn, zoneFormat types.String, prefix attr.Value, prefixPath path.Path, diagnostics *diag.Diagnostics) {
	if !isSet(fqdn) || zoneFormat.IsUnknown() || prefix == nil || prefix.IsUnknown() {
		return
	}

	network, err := netip.ParsePrefix(fqdn.ValueString())
	isCIDR := err == nil
	isClasslessIPv4 := isCIDR && network.Addr().Is4() && network.Bits() > 24 && network.Bits() < 32

	// zone_format defaults to FORWARD. NIOS then accepts an address/cidr fqdn as the literal name of a
	// forward zone ("10.0.0.0/25"), so no reverse zone is created and the prefix check never applies.
	if isCIDR && (zoneFormat.IsNull() || strings.EqualFold(zoneFormat.ValueString(), "FORWARD")) {
		want := `zone_format = "IPV6"`
		if network.Addr().Is4() {
			want = `zone_format = "IPV4"`
		}
		if isClasslessIPv4 {
			octets := network.Addr().As4()
			want += fmt.Sprintf(` and prefix = "%d/%d"`, octets[3], network.Bits())
		}
		diagnostics.AddAttributeWarning(
			prefixPath.ParentPath().AtName("zone_format"),
			"Reverse Zone Address With FORWARD zone_format",
			fmt.Sprintf("fqdn %q is in address/cidr format, but zone_format is \"FORWARD\" (the default). "+
				"NIOS creates a forward zone with that literal name, not a reverse zone. For a reverse zone, set %s.",
				fqdn.ValueString(), want),
		)
		return
	}

	classless := isClasslessIPv4 && strings.EqualFold(zoneFormat.ValueString(), "IPV4")

	switch {
	case classless && prefix.IsNull():
		octets := network.Addr().As4()
		example := fmt.Sprintf("%d/%d", octets[3], network.Bits())
		diagnostics.AddAttributeError(
			prefixPath,
			"Missing RFC 2317 Prefix",
			fmt.Sprintf("'prefix' must be set for the classless reverse zone %q (an IPv4 netmask between 25 and 31 bits). "+
				"For example, prefix = %q creates the zone %s.%d.%d.%d.in-addr.arpa.",
				fqdn.ValueString(), example, example, octets[2], octets[1], octets[0]),
		)
	case !classless && !prefix.IsNull():
		diagnostics.AddAttributeWarning(
			prefixPath,
			"Prefix Is Ignored",
			fmt.Sprintf("'prefix' is only used for a classless reverse zone: zone_format = \"IPV4\" and an fqdn with a netmask "+
				"between 25 and 31 bits, such as \"10.0.0.0/29\". NIOS creates the zone %q without it and only stores the value.",
				fqdn.ValueString()),
		)
	}
}
