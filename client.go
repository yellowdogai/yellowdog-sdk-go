package yellowdog

import (
	"github.com/yellowdogai/yellowdog-sdk-go/account"
	"github.com/yellowdogai/yellowdog-sdk-go/cloudinfo"
	"github.com/yellowdogai/yellowdog-sdk-go/compute"
	"github.com/yellowdogai/yellowdog-sdk-go/images"
	"github.com/yellowdogai/yellowdog-sdk-go/internal"
	"github.com/yellowdogai/yellowdog-sdk-go/scheduler"
	"github.com/yellowdogai/yellowdog-sdk-go/usage"
)

// PlatformClient is the main entry point for the YellowDog SDK.
// It provides access to all YellowDog Platform services.
type PlatformClient struct {
	config *Config

	Compute     *compute.ComputeClient
	Work        *scheduler.WorkClient
	WorkerPool  *scheduler.WorkerPoolClient
	Keyring     *account.KeyringClient
	Images      *images.ImagesClient
	Allowances  *usage.AllowancesClient
	CloudInfo   *cloudinfo.CloudInfoClient
	Account     *account.AccountClient
	Application *account.ApplicationClient
	Namespaces  *account.NamespacesClient
}

// NewClient creates a new YellowDog Platform Client.
func NewClient(config *Config) (*PlatformClient, error) {
	if config == nil {
		return nil, &ConfigError{Field: "Config", Message: "config is required"}
	}

	if err := config.Validate(); err != nil {
		return nil, err
	}

	userAgent := baseUserAgent() + config.userAgentSuffix()

	httpClient := internal.NewHTTPClient(&internal.HTTPConfig{
		BaseURL:    config.ServicesSchema.DefaultURL,
		APIKey:     config.APIKey.ID,
		APISecret:  string(config.APIKey.Secret),
		HTTPClient: config.HTTPClient,
		Timeout:    config.Timeout,
		UserAgent:  userAgent,
		Logger:     config.Logger,
		Retry: internal.Retry{
			MaxAttempts:     config.Retry.MaxAttempts,
			InitialInterval: config.Retry.InitialInterval.ToDuration(),
			MaxInterval:     config.Retry.MaxInterval.ToDuration(),
		},
	})

	schema := config.ServicesSchema
	accountHTTPClient := httpClient.WithBaseURL(schema.accountServiceURLOrDefault())
	computeHTTPClient := httpClient.WithBaseURL(schema.computeServiceURLOrDefault())
	schedulerHTTPClient := httpClient.WithBaseURL(schema.schedulerServiceURLOrDefault())
	imagesHTTPClient := httpClient.WithBaseURL(schema.imagesServiceURLOrDefault())
	usageHTTPClient := httpClient.WithBaseURL(schema.usageServiceURLOrDefault())
	cloudInfoHTTPClient := httpClient.WithBaseURL(schema.cloudInfoServiceURLOrDefault())

	return &PlatformClient{
		config:      config,
		Compute:     compute.NewComputeClient(computeHTTPClient),
		Work:        scheduler.NewWorkClient(schedulerHTTPClient),
		WorkerPool:  scheduler.NewWorkerPoolClient(schedulerHTTPClient),
		Keyring:     account.NewKeyringClient(accountHTTPClient),
		Images:      images.NewImagesClient(imagesHTTPClient),
		Allowances:  usage.NewAllowancesClient(usageHTTPClient),
		CloudInfo:   cloudinfo.NewCloudInfoClient(cloudInfoHTTPClient),
		Account:     account.NewAccountClient(accountHTTPClient),
		Application: account.NewApplicationClient(accountHTTPClient),
		Namespaces:  account.NewNamespacesClient(accountHTTPClient),
	}, nil
}

// Close ends the client's subscriptions to live updates, without notifying their listeners. It
// always returns nil.
func (c *PlatformClient) Close() error {
	c.Compute.Close()
	c.Work.Close()
	c.WorkerPool.Close()
	return nil
}
