// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package identityplatformtenantoauthidpconfig


type IdentityPlatformTenantOauthIdpConfigResponseType struct {
	// If true, authorization code is returned from IdP's authorization endpoint.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/identity_platform_tenant_oauth_idp_config#code IdentityPlatformTenantOauthIdpConfig#code}
	Code interface{} `field:"optional" json:"code" yaml:"code"`
	// If true, ID token is returned from IdP's authorization endpoint.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/identity_platform_tenant_oauth_idp_config#id_token IdentityPlatformTenantOauthIdpConfig#id_token}
	IdToken interface{} `field:"optional" json:"idToken" yaml:"idToken"`
}

