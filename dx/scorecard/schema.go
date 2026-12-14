package scorecard

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func LevelSchema() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Computed: true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseNonNullStateForUnknown(),
			}},
		"name":  schema.StringAttribute{Required: true},
		"color": schema.StringAttribute{Required: true},
		"rank":  schema.Int32Attribute{Required: true},
	}
}

func TagSchema() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"value": schema.StringAttribute{Required: true, Description: "The value of the tag."},
	}
}

func CheckGroupSchema() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Computed: true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseNonNullStateForUnknown(),
			}},
		"name":     schema.StringAttribute{Required: true},
		"ordering": schema.Int32Attribute{Required: true},
	}
}

func CheckSchema() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Computed: true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseNonNullStateForUnknown(),
			},
		},
		"name":               schema.StringAttribute{Required: true},
		"description":        schema.StringAttribute{Optional: true},
		"ordering":           schema.Int32Attribute{Required: true},
		"sql":                schema.StringAttribute{Required: true},
		"filter_sql":         schema.StringAttribute{Optional: true},
		"filter_message":     schema.StringAttribute{Optional: true},
		"output_enabled":     schema.BoolAttribute{Required: true},
		"output_type":        schema.StringAttribute{Optional: true},
		"output_aggregation": schema.StringAttribute{Optional: true},
		"output_custom_options": schema.SingleNestedAttribute{
			Optional: true,
			Attributes: map[string]schema.Attribute{
				"unit":     schema.StringAttribute{Required: true, Description: "The unit of the output, e.g. `widget`"},
				"decimals": schema.Int32Attribute{Optional: true, Description: "The number of decimals to display. If omitted or set to `null`, it will be interpreted as \"auto\"."},
			},
		},
		"estimated_dev_days": schema.Float32Attribute{Optional: true},
		"external_url":       schema.StringAttribute{Optional: true},
		"published":          schema.BoolAttribute{Required: true},

		// Fields for level-based scorecards
		"scorecard_level_key": schema.StringAttribute{Optional: true, Description: "The key of the level that this check belongs to (levels scorecards only). This must match that level's map key in `levels`, e.g. \"fully_compliant\" for a level declared as `levels = { fully_compliant = { ... } }`."},

		// Fields for points-based scorecards
		"scorecard_check_group_key": schema.StringAttribute{Optional: true, Description: "The key of the check group that this check belongs to (points scorecards only). This must match that check group's map key in `check_groups`, e.g. \"ai_readiness\" for a check group declared as `check_groups = { ai_readiness = { ... } }`."},
		"points":                    schema.Int32Attribute{Optional: true},
	}
}

func ScorecardSchema() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Computed:    true,
			Description: "The unique ID of the scorecard.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"name": schema.StringAttribute{
			Required:    true,
			Description: "The name of the scorecard.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"type": schema.StringAttribute{
			Required:    true,
			Description: "The type of scorecard. Options: 'LEVEL', 'POINTS'.",
			// Validators: []validator.String{
			// 	stringvalidator.OneOf("LEVEL", "POINTS"),
			// },
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"entity_filter_type": schema.StringAttribute{
			Required:    true,
			Description: "The filtering strategy when deciding what entities this scorecard should assess. Options: 'entity_types', 'sql'",
			// Validators: []validator.String{
			// 	stringvalidator.OneOf("entity_types", "sql"),
			// },
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"evaluation_frequency_hours": schema.Int32Attribute{
			Optional:           true,
			DeprecationMessage: "This setting no longer has any effect and will be removed in a future release. DX now schedules scorecard evaluations automatically, so any value set here is ignored. Remove this attribute from your configuration.",
			Description:        "Deprecated: this setting no longer has any effect and will be removed in a future release. DX schedules scorecard evaluations automatically.",
		},
		"tags": schema.SetNestedAttribute{
			Optional:    true,
			Description: "List of tags to apply to the scorecard.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: TagSchema(),
			},
		},

		// Conditionally required for levels-based scorecards
		"empty_level_label": schema.StringAttribute{
			Optional:    true,
			Description: "The label to display when an entity has not achieved any levels in the scorecard (levels scorecards only).",
		},
		"empty_level_color": schema.StringAttribute{
			Optional:    true,
			Description: "The color hex code to display when an entity has not achieved any levels in the scorecard (levels scorecards only).",
		},
		"levels": schema.MapNestedAttribute{
			Optional:    true,
			Description: "The levels that can be achieved in this scorecard (levels scorecards only). Each map key should be the snake-cased form of that level's `name` — e.g. `fully_compliant` for a level named \"Fully Compliant\". Names containing digits gain a separator, so a level named \"P1 Alerts\" requires the key `p_1_alerts`. Import derives keys this way. **Warning:** changing the key of an existing level, or using other keys after an import, deletes the level in DX and creates a new one. Its history is lost and cannot be recovered.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: LevelSchema(),
			},
		},

		// Conditionally required for points-based scorecards
		"check_groups": schema.MapNestedAttribute{
			Optional:    true,
			Description: "Groups of checks, to help organize the scorecard for entity owners (points scorecards only). Each map key should be the snake-cased form of that check group's `name` — e.g. `ai_readiness` for a check group named \"AI Readiness\". Names containing digits gain a separator, so a check group named \"P1 Alerts\" requires the key `p_1_alerts`. Import derives keys this way. **Warning:** changing the key of an existing check group, or using other keys after an import, deletes the check group in DX and creates a new one. Its history is lost and cannot be recovered.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: CheckGroupSchema(),
			},
		},

		// Optional metadata
		"description": schema.StringAttribute{
			Optional:    true,
			Description: "Description of the scorecard.",
		},
		"published": schema.BoolAttribute{
			Optional:    true,
			Description: "Whether the scorecard is published.",
		},
		"entity_filter_type_identifiers": schema.ListAttribute{
			Optional:    true,
			ElementType: types.StringType,
			Description: "List of entity type identifiers that the scorecard should run against.",
		},
		"entity_filter_sql": schema.StringAttribute{
			Optional:    true,
			Description: "Custom SQL used to filter entities that the scorecard should run against.",
		},

		"default_display_entity_type_identifier": schema.StringAttribute{
			Optional:    true,
			Description: "The identifier of the entity type to show by default when viewing the scorecard's results, e.g. `service`. Must reference an existing entity type. Remove the attribute to clear it.",
		},
		"default_display_grouping": schema.StringAttribute{
			Optional:    true,
			Description: "How results are grouped by default when viewing the scorecard. One of `entity`, `owner_team`, `owner_leaf`, or `relation:<relation_id>` (where `<relation_id>` is the relation's `public_id`). Relation groupings require `default_display_entity_type_identifier` to be set, and the relation must connect to that entity type and not be self-referential. Remove the attribute to clear it.",
		},

		// For now, all check field are required. This may change in the future.
		"checks": schema.MapNestedAttribute{
			Optional:    true,
			Description: "List of checks that are applied to entities in the scorecard. Each map key should be the snake-cased form of that check's `name` — e.g. `bronze_checks` for a check named \"Bronze Checks\". Names containing digits gain a separator, so a check named \"P1 Alerts\" requires the key `p_1_alerts`. Import derives keys this way. **Warning:** changing the key of an existing check, or using other keys after an import, deletes the check in DX and creates a new one. Its history is lost and cannot be recovered.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: CheckSchema(),
			},
		},
	}
}

func (r *ScorecardResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a DX Scorecard.",
		MarkdownDescription: "Manages a DX Scorecard.\n\n" +
			"~> **Warning:** Levels, check groups, and checks are matched to the existing ones in DX by their map key. " +
			"Changing a key deletes that element in DX and creates a new one, and its history is lost for good. " +
			"Import derives keys from the snake-cased `name`, so applying a configuration with other keys after an import has the same effect. " +
			"Check the plan for removed and added keys before you apply.",
		Attributes: ScorecardSchema(),
	}
}
