package provider

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceEvent() *schema.Resource {
	return &schema.Resource{
		Description:   "Creates an OpsTrails event. Events are immutable — updates and deletes are no-ops.",
		CreateContext: resourceEventCreate,
		ReadContext:   resourceEventRead,
		DeleteContext: resourceEventDelete,
		Schema: map[string]*schema.Schema{
			"type": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Event type (e.g. deployment, rollback)",
			},
			"source": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "Event source URI (e.g. //terraform/my-infra)",
			},
			"subject": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Description: "Event subject (e.g. environment name)",
			},
			"version": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Description: "Version string",
			},
			"severity": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"LOW", "MINOR", "MAJOR", "CRITICAL"}, false),
				Description:  "Event severity: LOW, MINOR, MAJOR, or CRITICAL",
			},
			"data": {
				Type:        schema.TypeMap,
				Optional:    true,
				ForceNew:    true,
				Description: "Additional event data",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			// Computed outputs
			"event_id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The ID of the created event",
			},
			"event_time": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Server timestamp of the created event",
			},
		},
	}
}

func resourceEventCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*apiClient)

	event := cloudEvent{
		SpecVersion: "1.0",
		Type:        d.Get("type").(string),
		Source:      d.Get("source").(string),
		Time:        "NOW",
	}

	if v, ok := d.GetOk("subject"); ok {
		event.Subject = v.(string)
	}
	if v, ok := d.GetOk("version"); ok {
		event.Version = v.(string)
	}
	if v, ok := d.GetOk("severity"); ok {
		event.Severity = v.(string)
	}
	if v, ok := d.GetOk("data"); ok {
		dataMap := v.(map[string]interface{})
		event.Data = make(map[string]interface{})
		for k, val := range dataMap {
			event.Data[k] = val
		}
		// Try to parse JSON string values
		for k, val := range event.Data {
			if str, ok := val.(string); ok {
				var parsed interface{}
				if json.Unmarshal([]byte(str), &parsed) == nil {
					event.Data[k] = parsed
				}
			}
		}
	}

	resp, err := client.createEvent(ctx, event)
	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId(resp.Data.ID)
	if err := d.Set("event_id", resp.Data.ID); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("event_time", resp.Data.Time); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

// Events are immutable — Read is a no-op (the event always exists once created).
func resourceEventRead(_ context.Context, _ *schema.ResourceData, _ interface{}) diag.Diagnostics {
	return nil
}

// Events are immutable — Delete is a no-op (just removes from Terraform state).
func resourceEventDelete(_ context.Context, d *schema.ResourceData, _ interface{}) diag.Diagnostics {
	d.SetId("")
	return nil
}
