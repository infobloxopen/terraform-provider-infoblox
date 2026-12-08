package dns

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/infobloxopen/terraform-provider-infoblox/internal/flex"
	"github.com/infobloxopen/terraform-provider-infoblox/internal/utils"
)

// ValidateZoneDelegated validates the ZoneDelegated configuration.
func ValidateZoneDelegated(ctx context.Context, data ZoneDelegatedModel, resp *resource.ValidateConfigResponse) {
	if nios := flex.ExpandNestedObject[NIOSZoneDelegatedModel](ctx, data.NIOS, &resp.Diagnostics); nios != nil {
		validateZoneDelegatedNIOSConfig(ctx, nios, resp)
	}
	if uddi := flex.ExpandNestedObject[UDDIZoneDelegatedModel](ctx, data.UDDI, &resp.Diagnostics); uddi != nil {
		validateZoneDelegatedUDDIConfig(ctx, uddi, resp)
	}
}

func validateZoneDelegatedNIOSConfig(ctx context.Context, m *NIOSZoneDelegatedModel, resp *resource.ValidateConfigResponse) {

	if m.DelegateTo.IsUnknown() || m.NsGroup.IsUnknown() {
		return
	}

	if m.DelegateTo.IsNull() && m.NsGroup.IsNull() {
		resp.Diagnostics.AddError(
			"Missing Required Configuration",
			"Either 'delegate_to' or 'ns_group' must be specified.",
		)
	}

}

func validateZoneDelegatedUDDIConfig(ctx context.Context, m *UDDIZoneDelegatedModel, resp *resource.ValidateConfigResponse) {
}

// delegateToWriteOnlyFields are delegate_to fields that NIOS accepts but never returns.
var delegateToWriteOnlyFields = []string{"stealth", "tsig_key", "tsig_key_alg", "tsig_key_name", "use_tsig_key_name"}

func PostFlattenZoneDelegatedNIOS(ctx context.Context, planned, flattened *NIOSZoneDelegatedModel, diags *diag.Diagnostics) {
	if planned == nil || flattened == nil {
		return
	}

	// NIOS returns delegate_to in its own order and without the write-only fields.
	delegateTo, d := utils.AlignNestedListToPlan(ctx, planned.DelegateTo, flattened.DelegateTo, []string{"name", "address"}, delegateToWriteOnlyFields)
	diags.Append(d...)
	flattened.DelegateTo = delegateTo
}
