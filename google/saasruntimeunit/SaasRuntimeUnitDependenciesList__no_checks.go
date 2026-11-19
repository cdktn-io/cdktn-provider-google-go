// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

//go:build no_runtime_type_checking

package saasruntimeunit

// Building without runtime type checking enabled, so all the below just return nil

func (s *jsiiProxy_SaasRuntimeUnitDependenciesList) validateAllWithMapKeyParameters(mapKeyAttributeName *string) error {
	return nil
}

func (s *jsiiProxy_SaasRuntimeUnitDependenciesList) validateGetParameters(index *float64) error {
	return nil
}

func (s *jsiiProxy_SaasRuntimeUnitDependenciesList) validateResolveParameters(context cdktn.IResolveContext) error {
	return nil
}

func (j *jsiiProxy_SaasRuntimeUnitDependenciesList) validateSetTerraformAttributeParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_SaasRuntimeUnitDependenciesList) validateSetTerraformResourceParameters(val cdktn.IInterpolatingParent) error {
	return nil
}

func (j *jsiiProxy_SaasRuntimeUnitDependenciesList) validateSetWrapsSetParameters(val *bool) error {
	return nil
}

func validateNewSaasRuntimeUnitDependenciesListParameters(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, wrapsSet *bool) error {
	return nil
}

