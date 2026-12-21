// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package designcenterapplication


type DesignCenterApplicationAttributesEnvironment struct {
	// Environment type. Possible values are 'PRODUCTION', 'STAGING', 'TEST' and 'DEVELOPMENT'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_application#type DesignCenterApplication#type}
	Type *string `field:"required" json:"type" yaml:"type"`
}

