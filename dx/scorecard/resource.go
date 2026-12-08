package scorecard

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"terraform-provider-dx/dx"
	"terraform-provider-dx/dx/dxapi"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/iancoleman/strcase"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &ScorecardResource{}
	_ resource.ResourceWithImportState = &ScorecardResource{}
)

func NewScorecardResource() resource.Resource {
	return &ScorecardResource{}
}

// scorecardResource defines the resource implementation.
type ScorecardResource struct {
	client *dxapi.Client
}

func (r *ScorecardResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_scorecard"
}

func (r *ScorecardResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*dxapi.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *http.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.client = client
	if r.client == nil {
		resp.Diagnostics.AddError("Client not configured", "The API client was not configured. This is a bug in the provider.")
		return
	}
}

func (r *ScorecardResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	tflog.Debug(ctx, "Creating scorecard resource!")

	// Retrieve values from plan
	var plan ScorecardModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		tflog.Debug(ctx, "Plan has errors, returning early")

		return
	}

	tflog.Debug(ctx, "Got plan, validating...")
	ValidateModel(plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	payload, err := modelToRequestBody(ctx, plan, false)
	if err != nil {
		resp.Diagnostics.AddError("Error converting plan to request body", err.Error())
		return
	}

	// Create Scorecard (apiResp is a struct of type APIResponse)
	apiResp, err := r.client.CreateScorecard(ctx, payload)
	if err != nil {
		resp.Diagnostics.AddError("Error creating scorecard", err.Error())
		return
	}

	// Shallow copy of plan to preserve values
	oldPlan := plan
	responseBodyToModel(ctx, apiResp, &plan, &oldPlan)

	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
}

func (r *ScorecardResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	tflog.Info(ctx, "Reading scorecard resource")

	var state ScorecardModel

	// Load existing state
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, fmt.Sprintf("Prior state, before reading from API: %v", state))

	// Extract ID
	id := state.Id.ValueString()
	if id == "" {
		resp.Diagnostics.AddError("Missing ID", "The resource ID is missing from the state")
		return
	}

	// Call the API to get the latest scorecard data
	apiResp, err := r.client.GetScorecard(ctx, id)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading scorecard",
			fmt.Sprintf("Could not read scorecard ID %s: %s", id, err.Error()),
		)
		return
	}

	// Map API response to Terraform state model
	// Shallow copy of plan to preserve values
	oldState := state
	responseBodyToModel(ctx, apiResp, &state, &oldState)

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
}

func (r *ScorecardResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan ScorecardModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...) // Get the desired state
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Got plan, validating...")
	ValidateModel(plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	payload, err := modelToRequestBody(ctx, plan, true)
	if err != nil {
		resp.Diagnostics.AddError("Error converting plan to request body", err.Error())
		return
	}

	apiResp, err := r.client.UpdateScorecard(ctx, payload)
	if err != nil {
		resp.Diagnostics.AddError("Error updating scorecard", err.Error())
		return
	}

	// Map API response to Terraform state model
	oldPlan := plan
	responseBodyToModel(ctx, apiResp, &plan, &oldPlan)

	diags := resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
}

func (r *ScorecardResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ScorecardModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...) // Get the current state
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		resp.Diagnostics.AddError("Missing ID", "The resource ID is missing from the state")
		return
	}

	success, err := r.client.DeleteScorecard(ctx, id)
	if err != nil {
		resp.Diagnostics.AddError("Error deleting scorecard", err.Error())
		return
	}
	if !success {
		resp.Diagnostics.AddError("Error deleting scorecard", "API did not confirm deletion.")
		return
	}
	// No need to set state, resource will be removed by Terraform if this method returns successfully
}

func (r *ScorecardResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	tflog.Info(ctx, "Importing scorecard state")

	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func ValidateModel(plan ScorecardModel, diags *diag.Diagnostics) {
	// Validate required fields for CREATE endpoint
	if plan.Name.IsNull() || plan.Name.IsUnknown() {
		diags.AddError("Missing required field", "The 'name' field must be specified.")
		return
	}
	if plan.Type.IsNull() || plan.Type.IsUnknown() {
		diags.AddError("Missing required field", "The 'type' field must be specified.")
		return
	}
	if plan.EntityFilterType.IsNull() || plan.EntityFilterType.IsUnknown() {
		diags.AddError("Missing required field", "The 'entity_filter_type' field must be specified.")
		return
	}

	if strings.HasPrefix(plan.DefaultDisplayGrouping.ValueString(), "relation:") &&
		(plan.DefaultDisplayEntityTypeIdentifier.IsNull() || plan.DefaultDisplayEntityTypeIdentifier.ValueString() == "") {
		diags.AddError("Missing required field", "The 'default_display_entity_type_identifier' field must be specified when 'default_display_grouping' is a relation grouping.")
		return
	}

	// Validate tags
	if len(plan.Tags) > 0 {
		for _, tag := range plan.Tags {
			if tag.Value.IsNull() || tag.Value.IsUnknown() {
				diags.AddError("Missing required field", "The 'tags.value' field must be specified.")
				return
			}
		}
	}

	// Validate required fields based on scorecard type
	scorecardType := plan.Type.ValueString()
	switch scorecardType {
	case "LEVEL":
		if plan.EmptyLevelLabel.IsNull() || plan.EmptyLevelLabel.IsUnknown() {
			diags.AddError("Missing required field", "The 'empty_level_label' field must be specified for LEVEL scorecards.")
		}
		if plan.EmptyLevelColor.IsNull() || plan.EmptyLevelColor.IsUnknown() {
			diags.AddError("Missing required field", "The 'empty_level_color' field must be specified for LEVEL scorecards.")
		}
		if len(plan.Levels) == 0 {
			diags.AddError("Missing required field", "At least one 'level' must be specified for LEVEL scorecards.")
		}

		levelKeys := make(map[string]bool)
		for levelKey := range plan.Levels {
			levelKeys[levelKey] = true
		}

		for _, check := range plan.Checks {
			if check.ScorecardLevelKey.IsNull() {
				diags.AddError("Missing required field", "The 'scorecard_level_key' field must be specified for checks in LEVEL scorecards.")
			}

			levelKey := check.ScorecardLevelKey.ValueString()
			if !levelKeys[levelKey] {
				diags.AddError("Invalid value", fmt.Sprintf("The 'scorecard_level_key' field value of `%s` does not match any level keys", levelKey))
			}
		}

		// Validate that there are no duplicate ordering values for checks within the same level
		validateNoDuplicateOrdering(plan.Checks, func(check CheckModel) string {
			if !check.ScorecardLevelKey.IsNull() {
				return check.ScorecardLevelKey.ValueString()
			}
			return ""
		}, "Level", diags)

	case "POINTS":
		if len(plan.CheckGroups) == 0 {
			diags.AddError("Missing required field", "At least one 'check_group' must be specified for POINTS scorecards.")
		}

		checkGroupKeys := make(map[string]bool)
		for checkGroupKey := range plan.CheckGroups {
			checkGroupKeys[checkGroupKey] = true
		}

		for _, check := range plan.Checks {
			if check.ScorecardCheckGroupKey.IsNull() {
				diags.AddError("Missing required field", "The 'scorecard_check_group_key' field must be specified for checks in POINTS scorecards.")
			}

			checkGroupKey := check.ScorecardCheckGroupKey.ValueString()
			if !checkGroupKeys[checkGroupKey] {
				diags.AddError("Invalid value", fmt.Sprintf("The 'scorecard_check_group_key' field value of `%s` does not match any check group keys", checkGroupKey))
			}
		}

		// Validate that there are no duplicate ordering values for checks within the same check group
		validateNoDuplicateOrdering(plan.Checks, func(check CheckModel) string {
			if !check.ScorecardCheckGroupKey.IsNull() {
				return check.ScorecardCheckGroupKey.ValueString()
			}
			return ""
		}, "Check group", diags)
	default:
		diags.AddError("Invalid scorecard type", fmt.Sprintf("Unsupported scorecard type: %s", scorecardType))
	}
}

// Validates that there are no duplicate ordering values for checks within the same container (level or check group).
func validateNoDuplicateOrdering(checks map[string]CheckModel, getContainerKey func(CheckModel) string, containerType string, diags *diag.Diagnostics) {
	containerOrderingMap := make(map[string]map[int32][]string) // containerKey -> ordering -> []checkKey

	for checkKey, check := range checks {
		if !check.Ordering.IsNull() {
			containerKey := getContainerKey(check)
			if containerKey != "" {
				ordering := check.Ordering.ValueInt32()

				if containerOrderingMap[containerKey] == nil {
					containerOrderingMap[containerKey] = make(map[int32][]string)
				}

				containerOrderingMap[containerKey][ordering] = append(containerOrderingMap[containerKey][ordering], checkKey)
			}
		}
	}

	// Check for duplicates and report errors
	for containerKey, orderingMap := range containerOrderingMap {
		for ordering, checkKeys := range orderingMap {
			if len(checkKeys) > 1 {
				// Sort check keys for consistent error messages
				sort.Strings(checkKeys)

				// Create a comma-separated list of check keys with backticks
				var formattedCheckKeys []string
				for _, key := range checkKeys {
					formattedCheckKeys = append(formattedCheckKeys, fmt.Sprintf("`%s`", key))
				}

				// Join the check keys with ", "
				checkKeysStr := ""
				for i, key := range formattedCheckKeys {
					if i > 0 {
						checkKeysStr += ", "
					}
					checkKeysStr += key
				}

				errorMsg := fmt.Sprintf("%s `%s`: the following checks have a duplicate ordering of %d: %s",
					containerType, containerKey, ordering, checkKeysStr)

				diags.AddError("Duplicate check ordering", errorMsg)
			}
		}
	}
}

func modelToRequestBody(ctx context.Context, plan ScorecardModel, setIds bool) (map[string]interface{}, error) {
	tflog.Debug(ctx, "Converting plan to request body")

	scorecardType := plan.Type.ValueString()

	// Construct API request payload
	// Note: `evaluation_frequency_hours` is deliberately not sent. The API ignores it —
	// DX schedules evaluations automatically — and always reports a fixed value back.
	payload := map[string]interface{}{
		// Required fields
		"name":               plan.Name.ValueString(),
		"type":               scorecardType,
		"entity_filter_type": plan.EntityFilterType.ValueString(),
	}

	if len(plan.Tags) > 0 {
		tags := []map[string]interface{}{}
		for _, tag := range plan.Tags {
			tags = append(tags, map[string]interface{}{"value": tag.Value.ValueString()})
		}
		payload["tags"] = tags
	}

	if setIds {
		payload["id"] = plan.Id.ValueString()
	}

	// Add LEVEL-specific required fields
	if scorecardType == "LEVEL" {
		payload["empty_level_label"] = plan.EmptyLevelLabel.ValueString()
		payload["empty_level_color"] = plan.EmptyLevelColor.ValueString()

		levels := []map[string]interface{}{}
		for planLevelKey, planLevel := range plan.Levels {
			level := map[string]interface{}{
				"key":   planLevelKey,
				"name":  planLevel.Name.ValueString(),
				"color": planLevel.Color.ValueString(),
				"rank":  planLevel.Rank.ValueInt32(),
			}
			if setIds {
				level["id"] = planLevel.Id.ValueString()
			}
			levels = append(levels, level)
		}
		payload["levels"] = levels
	}

	// Add POINTS-specific required fields
	if scorecardType == "POINTS" {
		checkGroups := []map[string]interface{}{}
		for planCheckGroupKey, planCheckGroup := range plan.CheckGroups {
			checkGroup := map[string]interface{}{
				"key":      planCheckGroupKey,
				"name":     planCheckGroup.Name.ValueString(),
				"ordering": planCheckGroup.Ordering.ValueInt32(),
			}
			if setIds {
				checkGroup["id"] = planCheckGroup.Id.ValueString()
			}
			checkGroups = append(checkGroups, checkGroup)
		}
		payload["check_groups"] = checkGroups
	}

	// Add optional fields if they're present
	if !plan.Description.IsNull() && !plan.Description.IsUnknown() {
		payload["description"] = plan.Description.ValueString()
	}
	if !plan.Published.IsNull() && !plan.Published.IsUnknown() {
		payload["published"] = plan.Published.ValueBool()
	}
	if len(plan.EntityFilterTypeIdentifiers) > 0 {
		identifiers := make([]string, 0, len(plan.EntityFilterTypeIdentifiers))
		for _, id := range plan.EntityFilterTypeIdentifiers {
			if !id.IsNull() && !id.IsUnknown() {
				identifiers = append(identifiers, id.ValueString())
			}
		}
		payload["entity_filter_type_identifiers"] = identifiers
	}
	if !plan.EntityFilterSql.IsUnknown() {
		payload["entity_filter_sql"] = plan.EntityFilterSql.ValueString()
	}

	// On update, send an explicit null when unset so removing the attribute clears it on the server.
	setOptionalString(payload, "default_display_entity_type_identifier", plan.DefaultDisplayEntityTypeIdentifier, setIds)
	setOptionalString(payload, "default_display_grouping", plan.DefaultDisplayGrouping, setIds)

	// Add checks
	checks := []map[string]interface{}{}
	for _, planCheck := range plan.Checks {
		var estimatedDevDaysValue interface{}
		if planCheck.EstimatedDevDays.IsNull() || planCheck.EstimatedDevDays.IsUnknown() {
			estimatedDevDaysValue = nil
		} else {
			estimatedDevDaysValue = planCheck.EstimatedDevDays.ValueFloat32()
		}

		checkPayload := map[string]interface{}{
			"name":               planCheck.Name.ValueString(),
			"description":        planCheck.Description.ValueString(),
			"ordering":           planCheck.Ordering.ValueInt32(),
			"sql":                planCheck.Sql.ValueString(),
			"filter_sql":         planCheck.FilterSql.ValueString(),
			"filter_message":     planCheck.FilterMessage.ValueString(),
			"output_enabled":     planCheck.OutputEnabled.ValueBool(),
			"output_type":        nil,
			"output_aggregation": nil,
			"estimated_dev_days": estimatedDevDaysValue,
			"external_url":       planCheck.ExternalUrl.ValueString(),
			"published":          planCheck.Published.ValueBool(),
		}

		if setIds {
			checkPayload["id"] = planCheck.Id.ValueString()
		}

		if checkPayload["output_enabled"] == true {
			checkPayload["output_type"] = planCheck.OutputType.ValueString()
			if !planCheck.OutputAggregation.IsNull() {
				checkPayload["output_aggregation"] = planCheck.OutputAggregation.ValueString()
			}
		}

		if planCheck.OutputType.ValueString() == "custom" {
			planCustomOptions := planCheck.OutputCustomOptions
			if planCustomOptions == nil {
				return nil, fmt.Errorf("output_custom_options is required when output_type is `custom`")
			}

			planCustomOptionsVal := *planCustomOptions
			customOptionsPayload := map[string]interface{}{
				"unit":     planCustomOptionsVal.Unit.ValueString(),
				"decimals": "auto",
			}
			if !planCustomOptionsVal.Decimals.IsNull() {
				customOptionsPayload["decimals"] = planCustomOptionsVal.Decimals.ValueInt32()
			}

			checkPayload["output_custom_options"] = customOptionsPayload
		}

		// Add LEVEL-specific check fields
		if scorecardType == "LEVEL" {
			checkPayload["scorecard_level_key"] = planCheck.ScorecardLevelKey.ValueString()
		}

		// Add POINTS-specific check fields
		if scorecardType == "POINTS" {
			checkPayload["scorecard_check_group_key"] = planCheck.ScorecardCheckGroupKey.ValueString()
			checkPayload["points"] = planCheck.Points.ValueInt32()
		}

		checks = append(checks, checkPayload)
	}
	payload["checks"] = checks

	return payload, nil
}

func responseBodyToModel(ctx context.Context, apiResp *dxapi.APIResponse, state *ScorecardModel, oldPlan *ScorecardModel) {
	tflog.Debug(ctx, "Mapping API response to Terraform model")

	// ************** Required fields **************
	state.Id = types.StringValue(apiResp.Scorecard.Id)
	state.Name = types.StringValue(apiResp.Scorecard.Name)
	state.Type = types.StringValue(apiResp.Scorecard.Type)
	state.EntityFilterType = types.StringValue(apiResp.Scorecard.EntityFilterType)

	// Deprecated and ignored by the API, which always reports a fixed value regardless of
	// what was sent. Echo back the configured value so it stays consistent with the plan.
	state.EvaluationFrequency = oldPlan.EvaluationFrequency

	// ************** Conditionally required fields for levels based scorecards **************
	state.EmptyLevelLabel = dx.StringOrNull(apiResp.Scorecard.EmptyLevelLabel)
	state.EmptyLevelColor = dx.StringOrNull(apiResp.Scorecard.EmptyLevelColor)

	// If there are levels in the API response, update the plan.Levels
	if len(apiResp.Scorecard.Levels) > 0 {
		state.Levels = make(map[string]LevelModel)

		// Build ID-to-key lookup from old plan for stable matching
		levelIdToKey := make(map[string]string)
		newLevelNameToKey := make(map[string]string)
		for key, level := range oldPlan.Levels {
			if level.Id.IsNull() || level.Id.IsUnknown() {
				newLevelNameToKey[level.Name.ValueString()] = key
			} else {
				levelIdToKey[level.Id.ValueString()] = key
			}
		}

		for _, lvl := range apiResp.Scorecard.Levels {
			levelName := *lvl.Name
			levelKey := nameToKey(ctx, levelName)

			if key, ok := levelIdToKey[*lvl.Id]; ok {
				levelKey = key
			} else if key, ok := newLevelNameToKey[levelName]; ok {
				levelKey = key
			}

			state.Levels[levelKey] = LevelModel{
				Id:    types.StringValue(*lvl.Id),
				Name:  types.StringValue(levelName),
				Color: types.StringValue(*lvl.Color),
				Rank:  types.Int32Value(*lvl.Rank),
			}
		}
	} else {
		state.Levels = oldPlan.Levels
	}

	// ************** Conditionally required fields for points based scorecards **************

	// If there are check groups in the API response, update the state.CheckGroups
	if len(apiResp.Scorecard.CheckGroups) > 0 {
		state.CheckGroups = make(map[string]CheckGroupModel)

		// Build ID-to-key lookup from old plan for stable matching
		checkGroupIdToKey := make(map[string]string)
		newGroupNameToKey := make(map[string]string)
		for key, group := range oldPlan.CheckGroups {
			if group.Id.IsNull() || group.Id.IsUnknown() {
				newGroupNameToKey[group.Name.ValueString()] = key
			} else {
				checkGroupIdToKey[group.Id.ValueString()] = key
			}
		}

		for _, grp := range apiResp.Scorecard.CheckGroups {
			groupName := *grp.Name
			groupKey := nameToKey(ctx, groupName)

			if key, ok := checkGroupIdToKey[*grp.Id]; ok {
				groupKey = key
			} else if key, ok := newGroupNameToKey[groupName]; ok {
				groupKey = key
			}

			state.CheckGroups[groupKey] = CheckGroupModel{
				Id:       types.StringValue(*grp.Id),
				Name:     types.StringValue(groupName),
				Ordering: types.Int32Value(*grp.Ordering),
			}
		}
	} else {
		state.CheckGroups = oldPlan.CheckGroups
	}

	// ************** Optional fields **************
	state.Description = dx.StringOrNull(apiResp.Scorecard.Description)
	state.EntityFilterSql = dx.StringOrNullConvertEmpty(apiResp.Scorecard.EntityFilterSql)
	state.Published = dx.BoolApiToTF(apiResp.Scorecard.Published, state.Published)

	// If there are entity filter type identifiers, update the state.EntityFilterTypeIdentifiers
	if len(apiResp.Scorecard.EntityFilterTypeIdentifiers) > 0 {
		identifiers := make([]types.String, len(apiResp.Scorecard.EntityFilterTypeIdentifiers))
		for i, id := range apiResp.Scorecard.EntityFilterTypeIdentifiers {
			identifiers[i] = dx.StringOrNull(id)
		}
		// The API does not preserve the configured order, so keep the plan's order when only the order differs.
		if sameElements(identifiers, oldPlan.EntityFilterTypeIdentifiers) {
			identifiers = oldPlan.EntityFilterTypeIdentifiers
		}
		state.EntityFilterTypeIdentifiers = identifiers
	} else {
		state.EntityFilterTypeIdentifiers = oldPlan.EntityFilterTypeIdentifiers
	}

	state.DefaultDisplayEntityTypeIdentifier = dx.StringOrNullConvertEmpty(apiResp.Scorecard.DefaultDisplayEntityTypeIdentifier)
	state.DefaultDisplayGrouping = dx.StringOrNullConvertEmpty(apiResp.Scorecard.DefaultDisplayGrouping)

	// Update the state.Checks
	// Build ID-to-key lookup from old plan for stable matching
	checkIdToKey := make(map[string]string)
	newCheckNameToKey := make(map[string]string)
	for key, check := range oldPlan.Checks {
		if check.Id.IsNull() || check.Id.IsUnknown() {
			newCheckNameToKey[check.Name.ValueString()] = key
		} else {
			checkIdToKey[check.Id.ValueString()] = key
		}
	}

	state.Checks = make(map[string]CheckModel)
	for _, chk := range apiResp.Scorecard.Checks {
		var levelKey *string = nil
		var checkGroupKey *string = nil

		// Find the previous check by matching on ID, then new checks by name
		var prevCheck *CheckModel
		checkKey := nameToKey(ctx, *chk.Name)
		if key, ok := newCheckNameToKey[*chk.Name]; ok {
			checkKey = key
		}
		if chk.Id != nil {
			if key, ok := checkIdToKey[*chk.Id]; ok {
				checkKey = key
				foundPrevCheck := oldPlan.Checks[checkKey]
				prevCheck = &foundPrevCheck
			}
		}
		if prevCheck == nil {
			if foundPrevCheck, ok := oldPlan.Checks[checkKey]; ok {
				prevCheck = &foundPrevCheck
			}
		}

		if prevCheck != nil {
			// Grouping keys are not returned by the API, but we have found previous values to fallback to
			var prevLevelKey *string = nil
			if !prevCheck.ScorecardLevelKey.IsNull() {
				prevLevelKeyVal := prevCheck.ScorecardLevelKey.ValueString()
				prevLevelKey = &prevLevelKeyVal
			}
			levelKey = prevLevelKey

			var prevCheckGroupKey *string = nil
			if !prevCheck.ScorecardCheckGroupKey.IsNull() {
				prevCheckGroupKeyVal := prevCheck.ScorecardCheckGroupKey.ValueString()
				prevCheckGroupKey = &prevCheckGroupKeyVal
			}
			checkGroupKey = prevCheckGroupKey

			tflog.Info(
				ctx,
				fmt.Sprintf(
					"Response check with ID `%s` matched to key `%s` (name `%s`)",
					*chk.Id,
					checkKey,
					prevCheck.Name.ValueString(),
				),
			)
		}

		var outputCustomOptions *OutputCustomOptionsModel = nil
		if chk.OutputCustomOptions != nil {
			decimals := chk.OutputCustomOptions.Decimals
			if decimals.IsAuto {
				outputCustomOptions = &OutputCustomOptionsModel{
					Unit:     types.StringValue(chk.OutputCustomOptions.Unit),
					Decimals: types.Int32Null(),
				}
			} else {
				decimalsValue := *decimals.FixedValue
				outputCustomOptions = &OutputCustomOptionsModel{
					Unit:     types.StringValue(chk.OutputCustomOptions.Unit),
					Decimals: types.Int32Value(decimalsValue),
				}
			}
		}

		state.Checks[checkKey] = CheckModel{
			Id:                  dx.StringOrNull(chk.Id),
			Name:                dx.StringOrNull(chk.Name),
			Description:         dx.StringOrNullConvertEmpty(chk.Description),
			Ordering:            types.Int32Value(chk.Ordering),
			Sql:                 dx.StringOrNull(chk.Sql),
			FilterSql:           dx.StringOrNullConvertEmpty(chk.FilterSql),
			FilterMessage:       dx.StringOrNullConvertEmpty(chk.FilterMessage),
			OutputEnabled:       types.BoolValue(chk.OutputEnabled),
			OutputType:          dx.StringOrNull(chk.OutputType),
			OutputAggregation:   dx.StringOrNull(chk.OutputAggregation),
			OutputCustomOptions: outputCustomOptions,
			EstimatedDevDays:    dx.Float32OrNull(chk.EstimatedDevDays),
			ExternalUrl:         dx.StringOrNullConvertEmpty(chk.ExternalUrl),
			Published:           types.BoolValue(chk.Published),
			Points:              dx.Int32OrNull(chk.Points),

			ScorecardLevelKey:      dx.StringOrNull(levelKey),
			ScorecardCheckGroupKey: dx.StringOrNull(checkGroupKey),
		}
	}
}

// Sets an optional string field on the payload. Null values are omitted on create, or sent as an
// explicit null on update so that removing the attribute from config clears it on the server.
// Unknown values are always omitted.
func setOptionalString(payload map[string]interface{}, key string, value types.String, clearOnNull bool) {
	switch {
	case value.IsUnknown():
	case value.IsNull():
		if clearOnNull {
			payload[key] = nil
		}
	default:
		payload[key] = value.ValueString()
	}
}

// Convert a level/check-group/check name to a key.
func nameToKey(ctx context.Context, name string) string {
	result := strcase.ToSnake(name)
	tflog.Info(ctx, fmt.Sprintf("Converted name `%s` to key `%s`", name, result))
	return result
}

// Reports whether two lists hold the same values with the same counts, ignoring order.
func sameElements(a, b []types.String) bool {
	if len(a) != len(b) {
		return false
	}
	counts := make(map[types.String]int, len(a))
	for _, v := range a {
		counts[v]++
	}
	for _, v := range b {
		if counts[v] == 0 {
			return false
		}
		counts[v]--
	}
	return true
}
