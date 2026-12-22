package provider

import (
	"context"
	"os"
	"strconv"
	"strings"

	"github.com/blast-security/terraform-provider-blast/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ provider.Provider = &blastProvider{}

type blastProvider struct {
	version string
}

type providerModel struct {
	ClientID            types.String `tfsdk:"client_id"`
	ClientSecret        types.String `tfsdk:"client_secret"`
	APIURL              types.String `tfsdk:"api_url"`
	TokenURL            types.String `tfsdk:"token_url"`
	ProjectID           types.String `tfsdk:"project_id"`
	MaxParallelRequests types.Int64  `tfsdk:"max_parallel_requests"`
	MaxRetries          types.Int64  `tfsdk:"max_retries"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider { return &blastProvider{version: version} }
}

func (p *blastProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "blast"
	resp.Version = p.version
}

func (p *blastProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manage Blast Security exclusions, guardrail deployments and security-control changes through the Blast External API.",
		Attributes: map[string]schema.Attribute{
			"client_id": schema.StringAttribute{
				Optional:    true,
				Description: "OAuth client ID. Can also be set with BLAST_CLIENT_ID.",
			},
			"client_secret": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "OAuth client secret. Can also be set with BLAST_CLIENT_SECRET.",
			},
			"api_url": schema.StringAttribute{
				Optional:    true,
				Description: "API base URL. Defaults to https://api.blast.security (env: BLAST_API_URL).",
			},
			"token_url": schema.StringAttribute{
				Optional:    true,
				Description: "OAuth token URL. Defaults to https://auth.blast.security/auth/v1/token (env: BLAST_TOKEN_URL).",
			},
			"project_id": schema.StringAttribute{
				Optional:    true,
				Description: "Default Blast project ID sent as x-project-id. Empty means \"All Cloud Units\" (env: BLAST_PROJECT_ID). Each resource can override it.",
			},
			"max_parallel_requests": schema.Int64Attribute{
				Optional:    true,
				Description: "Most API requests the provider sends at the same time, whatever Terraform's -parallelism is. Defaults to 4 (env: BLAST_MAX_PARALLEL_REQUESTS).",
				Validators:  []validator.Int64{int64validator.Between(1, 32)},
			},
			"max_retries": schema.Int64Attribute{
				Optional: true,
				Description: "How often a request is retried, with exponential backoff, after a 429, 502, 503, 504 or network error. " +
					"502 and 504 are retried only for reads, updates and deletes. Defaults to 4; 0 turns retries off (env: BLAST_MAX_RETRIES).",
				Validators: []validator.Int64{int64validator.Between(0, 10)},
			},
		},
	}
}

// pickInt returns the configured value, else the environment variable, else 0.
func pickInt(v types.Int64, env string, p path.Path) (int, diag.Diagnostics) {
	var diags diag.Diagnostics
	if !v.IsNull() && !v.IsUnknown() {
		return int(v.ValueInt64()), diags
	}
	raw := strings.TrimSpace(os.Getenv(env))
	if raw == "" {
		return 0, diags
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		diags.AddAttributeError(p, "Invalid "+env, env+" must be a non-negative whole number.")
		return 0, diags
	}
	return n, diags
}

func pick(v types.String, env string) string {
	if !v.IsNull() && !v.IsUnknown() && v.ValueString() != "" {
		return v.ValueString()
	}
	return os.Getenv(env)
}

func (p *blastProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var cfg providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if cfg.ClientID.IsUnknown() || cfg.ClientSecret.IsUnknown() {
		resp.Diagnostics.AddWarning("Unknown credentials", "Blast credentials are not known yet; provider calls will be deferred.")
		return
	}

	c := client.Config{
		ClientID:     pick(cfg.ClientID, "BLAST_CLIENT_ID"),
		ClientSecret: pick(cfg.ClientSecret, "BLAST_CLIENT_SECRET"),
		APIURL:       pick(cfg.APIURL, "BLAST_API_URL"),
		TokenURL:     pick(cfg.TokenURL, "BLAST_TOKEN_URL"),
		ProjectID:    pick(cfg.ProjectID, "BLAST_PROJECT_ID"),
		UserAgent:    "terraform-provider-blast/" + p.version,
	}
	var d diag.Diagnostics
	c.MaxParallel, d = pickInt(cfg.MaxParallelRequests, "BLAST_MAX_PARALLEL_REQUESTS", path.Root("max_parallel_requests"))
	resp.Diagnostics.Append(d...)
	retries, d := pickInt(cfg.MaxRetries, "BLAST_MAX_RETRIES", path.Root("max_retries"))
	resp.Diagnostics.Append(d...)
	switch {
	case retries > 0:
		c.MaxRetries = retries
	case retries == 0 && (!cfg.MaxRetries.IsNull() || os.Getenv("BLAST_MAX_RETRIES") != ""):
		c.MaxRetries = -1 // explicitly off
	}
	if c.ClientID == "" {
		resp.Diagnostics.AddAttributeError(path.Root("client_id"), "Missing client_id", "Set client_id in the provider block or the BLAST_CLIENT_ID environment variable.")
	}
	if c.ClientSecret == "" {
		resp.Diagnostics.AddAttributeError(path.Root("client_secret"), "Missing client_secret", "Set client_secret in the provider block or the BLAST_CLIENT_SECRET environment variable.")
	}
	if resp.Diagnostics.HasError() {
		return
	}
	cl, err := client.New(c)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create Blast client", err.Error())
		return
	}
	resp.DataSourceData = cl
	resp.ResourceData = cl
}

func (p *blastProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewExclusionResource,
		NewGuardrailDeploymentResource,
		NewControlChangeResource,
		NewProjectResource,
		NewAutomationRuleResource,
	}
}

func (p *blastProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewExclusionDataSource,
		NewExclusionsDataSource,
		NewGuardrailDataSource,
		NewGuardrailsDataSource,
		NewSecurityControlDataSource,
		NewSecurityControlsDataSource,
		NewProjectDataSource,
		NewProjectsDataSource,
		NewCloudUnitsDataSource,
		NewAutomationRuleDataSource,
		NewAutomationRulesDataSource,
		NewGapDataSource,
		NewGapsDataSource,
		NewIntegrationDataSource,
		NewIntegrationsDataSource,
		NewWebhookDataSource,
		NewWebhooksDataSource,
	}
}
