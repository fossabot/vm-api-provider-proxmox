// SPDX-License-Identifier: Apache-2.0

// Package controllers adds every controller this manager runs.
package controllers

import (
	"fmt"
	"time"

	ctrl "sigs.k8s.io/controller-runtime"

	vmcore "github.com/vm-api/vm-api/controller/controllers/virtualmachine"

	"github.com/klarsmith/kubevm-provider-proxmox/controllers/proxmoxvirtualmachine"
)

// +kubebuilder:rbac:groups=vm-api.io,resources=virtualmachines,verbs=get;list;watch;patch
// +kubebuilder:rbac:groups=vm-api.io,resources=virtualmachines/status,verbs=get;patch
// +kubebuilder:rbac:groups=vm-api.io,resources=virtualmachines/finalizers,verbs=update
// +kubebuilder:rbac:groups=infrastructure.proxmox.vm-api.io,resources=proxmoxvirtualmachines,verbs=delete

// Options configures the controllers.
type Options struct {
	// AllowedPool is the only Proxmox pool VMs are created, changed or
	// deleted in.
	AllowedPool string

	// NewProxmoxClient overrides the Proxmox client (tests). Nil means the
	// real HTTP client.
	NewProxmoxClient proxmoxvirtualmachine.ClientFactory

	// PollInterval overrides the requeue delay for in-flight tasks (tests).
	PollInterval time.Duration
}

// AddToManager adds the ProxmoxVirtualMachine controller and the VM API core
// controller to one manager: one process, one cache, both API groups.
func AddToManager(mgr ctrl.Manager, opts Options) error {
	r := &proxmoxvirtualmachine.Reconciler{
		Client:           mgr.GetClient(),
		AllowedPool:      opts.AllowedPool,
		NewProxmoxClient: opts.NewProxmoxClient,
		PollInterval:     opts.PollInterval,
	}
	if err := r.SetupWithManager(mgr); err != nil {
		return fmt.Errorf("adding the ProxmoxVirtualMachine controller: %w", err)
	}
	if err := vmcore.AddToManager(mgr); err != nil {
		return fmt.Errorf("adding the VM API core controller: %w", err)
	}
	return nil
}
