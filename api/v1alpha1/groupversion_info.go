// SPDX-License-Identifier: Apache-2.0

// Package v1alpha1 contains the ProxmoxVirtualMachine API, the Proxmox VE half of a
// VM API VirtualMachine.
//
// +kubebuilder:object:generate=true
// +groupName=infrastructure.proxmox.vm-api.io
package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// GroupName follows the VM API convention for provider groups:
// infrastructure.<provider>.vm-api.io.
const GroupName = "infrastructure.proxmox.vm-api.io"

var (
	// GroupVersion is the group version used to register these objects.
	GroupVersion = schema.GroupVersion{Group: GroupName, Version: "v1alpha1"}

	// SchemeBuilder adds the types in this package to a scheme. Plain
	// apimachinery, not controller-runtime's builder, so importing the API
	// does not pull in controller-runtime.
	SchemeBuilder = runtime.NewSchemeBuilder(addKnownTypes)

	// AddToScheme adds the types in this group-version to a scheme.
	AddToScheme = SchemeBuilder.AddToScheme
)

func addKnownTypes(s *runtime.Scheme) error {
	s.AddKnownTypes(GroupVersion, &ProxmoxVirtualMachine{}, &ProxmoxVirtualMachineList{})
	metav1.AddToGroupVersion(s, GroupVersion)
	return nil
}
