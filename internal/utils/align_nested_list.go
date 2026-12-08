package utils

import (
	"context"
	"net/netip"
	"sort"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// AlignNestedListToPlan matches each element of the response list to a planned element
// with the same key fields, then:
//   - orders the matched elements as in the plan, because NIOS returns some lists in its
//     own order (existing entries first, new entries appended);
//   - copies writeOnlyFields from the planned element, because NIOS accepts those fields
//     but never returns them.
//
// Response elements with no planned match are kept, after the matched ones, so drift made
// outside Terraform still shows in the plan. Planned elements missing from the response
// are not added back. Key fields are compared case-insensitively, and IP addresses in
// their canonical form.
func AlignNestedListToPlan(ctx context.Context, planned, resp types.List, keyFields, writeOnlyFields []string) (types.List, diag.Diagnostics) {
	var diags diag.Diagnostics
	if planned.IsNull() || planned.IsUnknown() || resp.IsNull() || resp.IsUnknown() {
		return resp, diags
	}

	plannedIdx := map[string][]int{}
	for i, elem := range planned.Elements() {
		if obj, ok := elem.(types.Object); ok {
			if key, ok := nestedListKey(ctx, obj, keyFields); ok {
				plannedIdx[key] = append(plannedIdx[key], i)
			}
		}
	}

	type match struct {
		plan int
		elem attr.Value
	}
	var matched []match
	var unmatched []attr.Value
	for _, elem := range resp.Elements() {
		obj, ok := elem.(types.Object)
		key, hasKey := "", false
		if ok {
			key, hasKey = nestedListKey(ctx, obj, keyFields)
		}
		if !hasKey || len(plannedIdx[key]) == 0 {
			unmatched = append(unmatched, elem)
			continue
		}
		i := plannedIdx[key][0]
		plannedIdx[key] = plannedIdx[key][1:]

		attrs := make(map[string]attr.Value, len(obj.Attributes()))
		for k, v := range obj.Attributes() {
			attrs[k] = v
		}
		planAttrs := planned.Elements()[i].(types.Object).Attributes()
		for _, f := range writeOnlyFields {
			if v, ok := planAttrs[f]; ok && !v.IsNull() && !v.IsUnknown() {
				attrs[f] = v
			}
		}
		newObj, d := types.ObjectValue(obj.AttributeTypes(ctx), attrs)
		diags.Append(d...)
		if d.HasError() {
			return resp, diags
		}
		matched = append(matched, match{plan: i, elem: newObj})
	}

	sort.SliceStable(matched, func(a, b int) bool { return matched[a].plan < matched[b].plan })
	elems := make([]attr.Value, 0, len(matched)+len(unmatched))
	for _, m := range matched {
		elems = append(elems, m.elem)
	}
	elems = append(elems, unmatched...)

	result, d := types.ListValue(resp.ElementType(ctx), elems)
	diags.Append(d...)
	if d.HasError() {
		return resp, diags
	}
	return result, diags
}

// nestedListKey builds the match key of a list element from its key fields. It reports
// false when a key field is missing, null, unknown or not a string.
func nestedListKey(ctx context.Context, obj types.Object, keyFields []string) (string, bool) {
	parts := make([]string, 0, len(keyFields))
	for _, f := range keyFields {
		v, ok := obj.Attributes()[f]
		if !ok || v.IsNull() || v.IsUnknown() {
			return "", false
		}
		sv, ok := v.(basetypes.StringValuable)
		if !ok {
			return "", false
		}
		s, d := sv.ToStringValue(ctx)
		if d.HasError() {
			return "", false
		}
		value := s.ValueString()
		if addr, err := netip.ParseAddr(value); err == nil {
			value = addr.String()
		}
		parts = append(parts, strings.ToLower(value))
	}
	return strings.Join(parts, "\x00"), true
}
