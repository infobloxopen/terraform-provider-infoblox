package flex

import (
	"context"
	"fmt"
	"maps"
	"reflect"
	"strconv"
	"strings"

	"github.com/hashicorp/go-uuid"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/infobloxopen/terraform-provider-infoblox/internal/core"
)

// TerraformInternalID is the extensible attribute key used to store TF generated UUID
// for uniquely identifying resources across imports and drift detection.
const TerraformInternalID = "Terraform Internal ID"

// AssociateInternalIDKey is the private state key used during import flow
// to signal that the resource needs a Terraform Internal ID to be associated.
const AssociateInternalIDKey = "associate_internal_id"

// SetInternalID adds a Terraform Internal ID to the ext_attrs map.
// Used during Create to associate a unique identifier with the resource.
func SetInternalID(ctx context.Context, extAttrs types.Map, diags *diag.Diagnostics) types.Map {
	elements := make(map[string]attr.Value)
	if !extAttrs.IsNull() && !extAttrs.IsUnknown() {
		elements = extAttrs.Elements()
	}

	internalID, err := uuid.GenerateUUID()
	if err != nil {
		diags.AddError("Error generating UUID", fmt.Sprintf("Unable to generate internal ID: %s", err))
		return extAttrs
	}

	elements[TerraformInternalID] = types.StringValue(internalID)
	newMap, d := types.MapValue(types.StringType, elements)
	diags.Append(d...)
	return newMap
}

// GetInternalID returns the Terraform Internal ID from an ext_attrs map, or ""
// when the map is null, unknown or has no such entry.
func GetInternalID(extAttrs types.Map) string {
	if extAttrs.IsNull() || extAttrs.IsUnknown() {
		return ""
	}
	v, ok := extAttrs.Elements()[TerraformInternalID].(types.String)
	if !ok || v.IsNull() || v.IsUnknown() {
		return ""
	}
	return v.ValueString()
}

// MergeEAs merges plan ext_attrs with state ext_attrs_all.
// Ensures inherited EAs and TF Internal ID are preserved during Update.
func MergeEAs(planExtAttrs, stateExtAttrsAll types.Map) types.Map {
	if stateExtAttrsAll.IsNull() || stateExtAttrsAll.IsUnknown() {
		return planExtAttrs
	}

	merged := make(map[string]attr.Value)
	if !planExtAttrs.IsNull() && !planExtAttrs.IsUnknown() {
		maps.Copy(merged, planExtAttrs.Elements())
	}

	// Add state ext_attrs_all entries not in plan (inherited + TF ID)
	for k, v := range stateExtAttrsAll.Elements() {
		if _, exists := merged[k]; !exists {
			merged[k] = v
		}
	}

	if len(merged) == 0 {
		return types.MapNull(types.StringType)
	}

	result, _ := types.MapValue(types.StringType, merged)
	return result
}

// FlattenEAs splits API response ext_attrs (already stringified) into:
// - ext_attrs: EAs set on the object, plus inherited ones the user specified in plan
// - ext_attrs_all: TF Internal ID + inherited (computed, read-only)
func FlattenEAs(
	planExtAttrs types.Map,
	respExtAttrs map[string]any,
) (extAttrs, extAttrsAll types.Map) {
	if len(respExtAttrs) == 0 {
		return types.MapNull(types.StringType), types.MapNull(types.StringType)
	}

	planVals := make(map[string]string)
	if !planExtAttrs.IsNull() && !planExtAttrs.IsUnknown() {
		for k, v := range planExtAttrs.Elements() {
			if s, ok := v.(types.String); ok {
				planVals[k] = s.ValueString()
			}
		}
	}

	userEAs := make(map[string]attr.Value)
	computedEAs := make(map[string]attr.Value)

	for key, val := range respExtAttrs {
		var strVal string
		inherited := false
		switch v := val.(type) {
		case core.InheritedEA:
			strVal, inherited = string(v), true
		case string:
			strVal = v
		default:
			strVal = core.StringifyEAValue(v)
		}
		planVal, inPlan := planVals[key]
		// INTEGER EAs come back normalized (e.g. "02" -> "2"); keep the configured form.
		if inPlan && isSameInteger(planVal, strVal) {
			strVal = planVal
		}
		// Lists come back as compact JSON; keep the configured form (quotes, spaces) when the items match.
		if inPlan && strings.HasPrefix(strVal, "[") && reflect.DeepEqual(core.ParseEAValue(planVal), core.ParseEAValue(strVal)) {
			strVal = planVal
		}
		attrVal := types.StringValue(strVal)

		// TF Internal ID always goes to ext_attrs_all
		if key == TerraformInternalID {
			computedEAs[key] = attrVal
			continue
		}

		// EAs set on the object go to ext_attrs, inherited EAs go there only when the user manages them.
		if inPlan || !inherited {
			userEAs[key] = attrVal
		} else {
			computedEAs[key] = attrVal
		}
	}

	if len(userEAs) > 0 {
		extAttrs, _ = types.MapValue(types.StringType, userEAs)
	} else {
		extAttrs = types.MapNull(types.StringType)
	}

	if len(computedEAs) > 0 {
		extAttrsAll, _ = types.MapValue(types.StringType, computedEAs)
	} else {
		extAttrsAll = types.MapNull(types.StringType)
	}

	return extAttrs, extAttrsAll
}

// isSameInteger reports whether two strings hold the same integer, e.g. "02" and "2".
func isSameInteger(a, b string) bool {
	x, err := strconv.ParseInt(a, 10, 64)
	if err != nil {
		return false
	}
	y, err := strconv.ParseInt(b, 10, 64)
	return err == nil && x == y
}
