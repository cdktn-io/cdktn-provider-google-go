// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

//go:build no_runtime_type_checking

package saasruntimeunit

// Building without runtime type checking enabled, so all the below just return nil

func (s *jsiiProxy_SaasRuntimeUnitDependentsList) validateAllWithMapKeyParameters(mapKeyAttributeName *string) error {
	return nil
}

func (s *jsiiProxy_SaasRuntimeUnitDependentsList) validateGetParameters(index *float64) error {
	return nil
}

func (s *jsiiProxy_SaasRuntimeUnitDependentsList) validateResolveParameters(context cdktn.IResolveContext) error {
	return nil
}

func (j *jsiiProxy_SaasRuntimeUnitDependentsList) validateSetTerraformAttributeParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_SaasRuntimeUnitDependentsList) validateSetTerraformResourceParameters(val cdktn.IInterpolatingParent) error {
	return nil
}

func (j *jsiiProxy_SaasRuntimeUnitDependentsList) validateSetWrapsSetParameters(val *bool) error {
	return nil
}

func validateNewSaasRuntimeUnitDependentsListParameters(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, wrapsSet *bool) error {
	return nil
}

