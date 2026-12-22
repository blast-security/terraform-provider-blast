package provider

import (
	"context"
	"net/url"

	"github.com/blast-security/terraform-provider-blast/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &integrationDataSource{}

func NewIntegrationDataSource() datasource.DataSource { return &integrationDataSource{} }

type integrationDataSource struct{ client *client.Client }

type integrationDSModel struct {
	ID               types.String `tfsdk:"id"`
	ProjectID        types.String `tfsdk:"project_id"`
	Type             types.String `tfsdk:"type"`
	Name             types.String `tfsdk:"name"`
	DisplayName      types.String `tfsdk:"display_name"`
	Status           types.String `tfsdk:"status"`
	Connected        types.Bool   `tfsdk:"connected"`
	LastTestedAt     types.String `tfsdk:"last_tested_at"`
	LastErrorMessage types.String `tfsdk:"last_error_message"`
	LastErrorAt      types.String `tfsdk:"last_error_at"`
	LastEditedAt     types.String `tfsdk:"last_edited_at"`
}

func (d *integrationDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_integration"
}

func (d *integrationDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Look up a single integration by ID. Integrations are tenant-wide; project_id is accepted but ignored by the API.",
		Attributes: map[string]schema.Attribute{
			"id":                 schema.StringAttribute{Required: true, Description: "Integration ID."},
			"project_id":         schema.StringAttribute{Optional: true, Description: "Blast project ID. Overrides the provider default."},
			"type":               schema.StringAttribute{Computed: true, Description: "Integration type (SLACK, TEAMS, JIRA, GITHUB, GITLAB, BITBUCKET, WEBHOOK)."},
			"name":               schema.StringAttribute{Computed: true, Description: "Internal name of the integration."},
			"display_name":       schema.StringAttribute{Computed: true, Description: "Product display name."},
			"status":             schema.StringAttribute{Computed: true, Description: "ACTIVE: last check passed. INACTIVE: last check failed. DISABLED: turned off in Blast."},
			"connected":          schema.BoolAttribute{Computed: true, Description: "True when status is ACTIVE."},
			"last_tested_at":     schema.StringAttribute{Computed: true, Description: "Timestamp of the last connection check (UTC). Null if never checked."},
			"last_error_message": schema.StringAttribute{Computed: true, Description: "Why the last check failed. Null when no error."},
			"last_error_at":      schema.StringAttribute{Computed: true, Description: "Timestamp of the last failed check (UTC). Null when no error."},
			"last_edited_at":     schema.StringAttribute{Computed: true, Description: "Timestamp of the last configuration change (UTC). Null if never edited."},
		},
	}
}

func (d *integrationDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	c, diags := providerClient(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	d.client = c
}

func (d *integrationDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state integrationDSModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	intg, err := d.client.GetIntegration(ctx, state.ProjectID.ValueString(), state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.Diagnostics.AddError("Integration not found", "No integration with id "+url.PathEscape(state.ID.ValueString()))
			return
		}
		resp.Diagnostics.AddError("Error reading blast_integration", err.Error())
		return
	}

	state.Type = types.StringValue(intg.Type)
	state.Name = types.StringValue(intg.Name)
	state.DisplayName = types.StringValue(intg.DisplayName)
	state.Status = types.StringValue(intg.Status)
	state.Connected = types.BoolValue(intg.Connected)
	state.LastTestedAt = optString(intg.LastTestedAt)
	state.LastErrorMessage = optString(intg.LastErrorMessage)
	state.LastErrorAt = optString(intg.LastErrorAt)
	state.LastEditedAt = optString(intg.LastEditedAt)

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}
