// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package agentidentityauthprovider


type AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderCustomIssuer struct {
	// Required. The token endpoint of the target OAuth authorization server to retrieve resource tokens.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agent_identity_auth_provider#token_url AgentIdentityAuthProvider#token_url}
	TokenUrl *string `field:"required" json:"tokenUrl" yaml:"tokenUrl"`
	// Optional. The issuer identifier of the target Authorization Server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/agent_identity_auth_provider#issuer AgentIdentityAuthProvider#issuer}
	Issuer *string `field:"optional" json:"issuer" yaml:"issuer"`
}

