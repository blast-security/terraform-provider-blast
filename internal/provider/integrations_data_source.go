package provider

import (
	"context"

	"github.com/blast-security/terraform-provider-blast/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &integrationsDataSource{}

func NewIntegrationsDataSource() datasource.DataSource { return &integrationsDataSource{} }

type integrationsDataSource struct{ client *client.Client }

var integrationSummaryAttrTypes = map[string]attr.Type{
	"id":                 types.StringType,
	"type":               types.StringType,
	"name":               types.StringType,
	"display_name":       types.StringType,
	"status":             types.StringType,
	"connected":          types.BoolType,
	"last_tested_at":     types.StringType,
	"last_error_message": types.StringType,
	"last_error_at":      types.StringType,
	"last_edited_at":     types.StringType,
}

type integrationsDSModel struct {
	ProjectID    types.String `tfsdk:"project_id"`
	Type         types.String `tfsdk:"type"`
	Integrations types.List   `tfsdk:"integrations"`
}

func (d *integrationsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_integrations"
}

func (d *integrationsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "List integrations, optionally filtered by type. Integrations are tenant-wide; project_id is accepted but ignored by the API.",
		Attributes: map[string]schema.Attribute{
			"project_id": schema.StringAttribute{Optional: true, Description: "Blast project ID. Overrides the provider default."},
			"type": schema.StringAttribute{
				Optional:    true,
				Description: "Filter by integration type: SLACK, TEAMS, JIRA, GITHUB, GITLAB, BITBUCKET, or WEBHOOK.",
			},
			"integrations": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of integrations matching the filter.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":                 schema.StringAttribute{Computed: true, Description: "Integration ID."},
						"type":               schema.StringAttribute{Computed: true, Description: "Integration type."},
						"name":               schema.StringAttribute{Computed: true, Description: "Internal name."},
						"display_name":       schema.StringAttribute{Computed: true, Description: "Product display name."},
						"status":             schema.StringAttribute{Computed: true, Description: "ACTIVE, INACTIVE, or DISABLED."},
						"connected":          schema.BoolAttribute{Computed: true, Description: "True when status is ACTIVE."},
						"last_tested_at":     schema.StringAttribute{Computed: true, Description: "Last connection check timestamp. Null if never checked."},
						"last_error_message": schema.StringAttribute{Computed: true, Description: "Last failure reason. Null when no error."},
						"last_error_at":      schema.StringAttribute{Computed: true, Description: "Last failure timestamp. Null when no error."},
						"last_edited_at":     schema.StringAttribute{Computed: true, Description: "Last configuration change timestamp. Null if never edited."},
					},
				},
			},
		},
	}
}

func (d *integrationsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	c, diags := providerClient(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	d.client = c
}

func (d *integrationsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var m integrationsDSModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}

	list, err := d.client.ListIntegrations(ctx, m.ProjectID.ValueString(), m.Type.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error listing blast_integrations", err.Error())
		return
	}

	objType := types.ObjectType{AttrTypes: integrationSummaryAttrTypes}
	elems := make([]attr.Value, len(list))
	for i, intg := range list {
		elems[i] = types.ObjectValueMust(integrationSummaryAttrTypes, map[string]attr.Value{
			"id":                 types.StringValue(intg.ID),
			"type":               types.StringValue(intg.Type),
			"name":               types.StringValue(intg.Name),
			"display_name":       types.StringValue(intg.DisplayName),
			"status":             types.StringValue(intg.Status),
			"connected":          types.BoolValue(intg.Connected),
			"last_tested_at":     optString(intg.LastTestedAt),
			"last_error_message": optString(intg.LastErrorMessage),
			"last_error_at":      optString(intg.LastErrorAt),
			"last_edited_at":     optString(intg.LastEditedAt),
		})
	}

	var d2 diag.Diagnostics
	m.Integrations, d2 = types.ListValue(objType, elems)
	resp.Diagnostics.Append(d2...)
	resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
}
