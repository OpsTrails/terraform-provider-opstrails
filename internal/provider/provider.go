// Package provider implements the OpsTrails Terraform provider.
package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type apiClient struct {
	apiKey  string
	baseURL string
	http    *http.Client
}

// New returns the OpsTrails provider.
func New() *schema.Provider {
	return &schema.Provider{
		Schema: map[string]*schema.Schema{
			"api_key": {
				Type:        schema.TypeString,
				Required:    true,
				Sensitive:   true,
				DefaultFunc: schema.EnvDefaultFunc("OPSTRAILS_API_KEY", nil),
				Description: "OpsTrails API key (starts with ot_ or otr_)",
			},
			"api_url": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("OPSTRAILS_API_URL", "https://api.opstrails.dev"),
				Description: "OpsTrails API URL",
			},
		},
		ResourcesMap: map[string]*schema.Resource{
			"opstrails_event": resourceEvent(),
		},
		ConfigureContextFunc: configure,
	}
}

func configure(_ context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
	apiKey := d.Get("api_key").(string)
	baseURL := d.Get("api_url").(string)

	return &apiClient{
		apiKey:  apiKey,
		baseURL: baseURL,
		http: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

type cloudEvent struct {
	SpecVersion string                 `json:"specversion"`
	Type        string                 `json:"type"`
	Source      string                 `json:"source"`
	Time        string                 `json:"time"`
	Subject     string                 `json:"subject,omitempty"`
	Severity    string                 `json:"severity,omitempty"`
	Version     string                 `json:"version,omitempty"`
	Data        map[string]interface{} `json:"data,omitempty"`
}

type apiResponse struct {
	Success bool `json:"success"`
	Data    struct {
		ID   string `json:"id"`
		Time string `json:"time"`
	} `json:"data"`
	Error string `json:"error"`
	Code  string `json:"code"`
}

func (c *apiClient) createEvent(ctx context.Context, event cloudEvent) (*apiResponse, error) {
	body, err := json.Marshal(event)
	if err != nil {
		return nil, fmt.Errorf("marshal event: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/v1/events", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var apiResp apiResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	if !apiResp.Success {
		return nil, fmt.Errorf("API error [%s]: %s", apiResp.Code, apiResp.Error)
	}

	return &apiResp, nil
}
