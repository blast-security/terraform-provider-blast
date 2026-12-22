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

var _ datasource.DataSource = &webhooksDataSource{}

func NewWebhooksDataSource() datasource.DataSource { return &webhooksDataSource{} }

type webhooksDataSource struct{ client *client.Client }

var webhookSummaryAttrTypes = map[string]attr.Type{
	"id":                    types.StringType,
	"integration_id":        types.StringType,
	"name":                  types.StringType,
	"payload_url":           types.StringType,
	"authentication_method": types.StringType,
	"additional_headers":    types.ListType{ElemType: types.StringType},
	"share_audit_logs":      types.BoolType,
}

type webhooksDSModel struct {
	ProjectID types.String `tfsdk:"project_id"`
	Webhooks  types.List   `tfsdk:"webhooks"`
}

func (d *webhooksDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_webhooks"
}

func (d *webhooksDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "List all webhooks. Authentication secrets and header values are write-only and are never returned by the API.",
		Attributes: map[string]schema.Attribute{
			"project_id": schema.StringAttribute{Optional: true, Description: "Blast project ID. Overrides the provider default."},
			"webhooks": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of all webhooks.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":                    schema.StringAttribute{Computed: true, Description: "Webhook ID."},
						"integration_id":        schema.StringAttribute{Computed: true, Description: "The WEBHOOK integration this webhook belongs to."},
						"name":                  schema.StringAttribute{Computed: true, Description: "Webhook name."},
						"payload_url":           schema.StringAttribute{Computed: true, Description: "HTTPS URL Blast posts events to."},
						"authentication_method": schema.StringAttribute{Computed: true, Description: "Authentication method: NONE, BEARER_TOKEN, BASIC_AUTH, or API_KEY."},
						"additional_headers": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "Names of the extra headers sent with every event.",
						},
						"share_audit_logs": schema.BoolAttribute{Computed: true, Description: "Whether Blast sends audit logs to this webhook."},
					},
				},
			},
		},
	}
}

func (d *webhooksDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	c, diags := providerClient(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	d.client = c
}

func (d *webhooksDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var m webhooksDSModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}

	list, err := d.client.ListWebhooks(ctx, m.ProjectID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error listing blast_webhooks", err.Error())
		return
	}

	objType := types.ObjectType{AttrTypes: webhookSummaryAttrTypes}
	elems := make([]attr.Value, len(list))
	for i, wh := range list {
		headers := make([]string, len(wh.AdditionalHeaders))
		for j, h := range wh.AdditionalHeaders {
			headers[j] = h.Name
		}
		elems[i] = types.ObjectValueMust(webhookSummaryAttrTypes, map[string]attr.Value{
			"id":                    types.StringValue(wh.ID),
			"integration_id":        types.StringValue(wh.IntegrationID),
			"name":                  types.StringValue(wh.Name),
			"payload_url":           types.StringValue(wh.PayloadURL),
			"authentication_method": types.StringValue(wh.Authentication.Method),
			"additional_headers":    toList(headers),
			"share_audit_logs":      types.BoolValue(wh.ShareAuditLogs),
		})
	}

	var d2 diag.Diagnostics
	m.Webhooks, d2 = types.ListValue(objType, elems)
	resp.Diagnostics.Append(d2...)
	resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
}
