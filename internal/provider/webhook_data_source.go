package provider

import (
	"context"
	"net/url"

	"github.com/blast-security/terraform-provider-blast/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &webhookDataSource{}

func NewWebhookDataSource() datasource.DataSource { return &webhookDataSource{} }

type webhookDataSource struct{ client *client.Client }

var webhookAuthAttrTypes = map[string]attr.Type{
	"method":      types.StringType,
	"username":    types.StringType,
	"header_name": types.StringType,
}

type webhookDSModel struct {
	ID                types.String `tfsdk:"id"`
	ProjectID         types.String `tfsdk:"project_id"`
	IntegrationID     types.String `tfsdk:"integration_id"`
	Name              types.String `tfsdk:"name"`
	PayloadURL        types.String `tfsdk:"payload_url"`
	Authentication    types.Object `tfsdk:"authentication"`
	AdditionalHeaders types.List   `tfsdk:"additional_headers"`
	ShareAuditLogs    types.Bool   `tfsdk:"share_audit_logs"`
}

func (d *webhookDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_webhook"
}

func (d *webhookDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Look up a single webhook by ID. Authentication secrets (token, password, header value) and additional-header values are write-only and are never returned by the API.",
		Attributes: map[string]schema.Attribute{
			"id":             schema.StringAttribute{Required: true, Description: "Webhook ID."},
			"project_id":     schema.StringAttribute{Optional: true, Description: "Blast project ID. Overrides the provider default."},
			"integration_id": schema.StringAttribute{Computed: true, Description: "The WEBHOOK integration this webhook belongs to."},
			"name":           schema.StringAttribute{Computed: true, Description: "Webhook name, unique among your webhooks."},
			"payload_url":    schema.StringAttribute{Computed: true, Description: "HTTPS URL Blast posts events to."},
			"authentication": schema.SingleNestedAttribute{
				Computed:    true,
				Description: "Authentication method. Secrets are write-only and are never returned.",
				Attributes: map[string]schema.Attribute{
					"method":      schema.StringAttribute{Computed: true, Description: "NONE, BEARER_TOKEN, BASIC_AUTH, or API_KEY."},
					"username":    schema.StringAttribute{Computed: true, Description: "BASIC_AUTH user name. Null for other methods."},
					"header_name": schema.StringAttribute{Computed: true, Description: "API_KEY header name. Null for other methods."},
				},
			},
			"additional_headers": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "Names of the extra headers sent with every event. Header values are write-only and never returned.",
			},
			"share_audit_logs": schema.BoolAttribute{Computed: true, Description: "Whether Blast sends audit logs to this webhook."},
		},
	}
}

func (d *webhookDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	c, diags := providerClient(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	d.client = c
}

func (d *webhookDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state webhookDSModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	wh, err := d.client.GetWebhook(ctx, state.ProjectID.ValueString(), state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.Diagnostics.AddError("Webhook not found", "No webhook with id "+url.PathEscape(state.ID.ValueString()))
			return
		}
		resp.Diagnostics.AddError("Error reading blast_webhook", err.Error())
		return
	}

	state.IntegrationID = types.StringValue(wh.IntegrationID)
	state.Name = types.StringValue(wh.Name)
	state.PayloadURL = types.StringValue(wh.PayloadURL)
	state.ShareAuditLogs = types.BoolValue(wh.ShareAuditLogs)

	state.Authentication = types.ObjectValueMust(webhookAuthAttrTypes, map[string]attr.Value{
		"method":      types.StringValue(wh.Authentication.Method),
		"username":    optString(wh.Authentication.Username),
		"header_name": optString(wh.Authentication.HeaderName),
	})

	headers := make([]string, len(wh.AdditionalHeaders))
	for i, h := range wh.AdditionalHeaders {
		headers[i] = h.Name
	}
	state.AdditionalHeaders = toList(headers)

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}
