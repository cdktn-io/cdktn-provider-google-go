// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package apihubaddon


type ApihubAddonConfigAllDataAddonConfig struct {
	// If true, the addon is enabled for all data in the API hub.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/apihub_addon#enabled ApihubAddon#enabled}
	Enabled interface{} `field:"required" json:"enabled" yaml:"enabled"`
}

