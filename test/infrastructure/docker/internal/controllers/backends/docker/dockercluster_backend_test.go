/*
Copyright 2025 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package docker

import (
	"context"
	"testing"

	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"

	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	infrav1 "sigs.k8s.io/cluster-api/test/infrastructure/docker/api/v1beta2"
	"sigs.k8s.io/cluster-api/util/conditions"
)

var (
	ctx = context.Background()

	cluster = &clusterv1.Cluster{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-cluster",
			Namespace: "default",
		},
	}
)

func TestReconcileNormalWithLoadBalancerEnabled(t *testing.T) {
	g := NewWithT(t)

	devCluster := &infrav1.DevCluster{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-devcluster",
			Namespace: "default",
		},
		Spec: infrav1.DevClusterSpec{
			ControlPlaneEndpoint: infrav1.APIEndpoint{
				Port: 6443,
			},
			Backend: infrav1.DevClusterBackendSpec{
				Docker: &infrav1.DockerClusterBackendSpec{
					LoadBalancer: infrav1.DockerLoadBalancer{
						Enabled: ptr.To(true),
					},
				},
			},
		},
	}

	r := &ClusterBackEndReconciler{}

	_, err := r.ReconcileNormal(ctx, cluster, devCluster)

	g.Expect(err).To(HaveOccurred())
	g.Expect(conditions.Has(devCluster, infrav1.DevClusterDockerLoadBalancerAvailableCondition)).To(BeTrue())
	g.Expect(conditions.IsFalse(devCluster, infrav1.DevClusterDockerLoadBalancerAvailableCondition)).To(BeTrue())
}

func TestReconcileNormalWithLoadBalancerDisabled(t *testing.T) {
	g := NewWithT(t)

	devCluster := &infrav1.DevCluster{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-devcluster",
			Namespace: "default",
		},
		Spec: infrav1.DevClusterSpec{
			ControlPlaneEndpoint: infrav1.APIEndpoint{
				Port: 6443,
			},
			Backend: infrav1.DevClusterBackendSpec{
				Docker: &infrav1.DockerClusterBackendSpec{
					LoadBalancer: infrav1.DockerLoadBalancer{
						Enabled: ptr.To(false),
					},
				},
			},
		},
	}

	r := &ClusterBackEndReconciler{}

	_, err := r.ReconcileNormal(ctx, cluster, devCluster)

	g.Expect(err).ToNot(HaveOccurred())
	g.Expect(ptr.Deref(devCluster.Status.Initialization.Provisioned, false)).To(BeTrue())
	g.Expect(conditions.Has(devCluster, infrav1.DevClusterDockerLoadBalancerAvailableCondition)).To(BeTrue())
	g.Expect(conditions.IsTrue(devCluster, infrav1.DevClusterDockerLoadBalancerAvailableCondition)).To(BeTrue())
	g.Expect(conditions.Get(devCluster, infrav1.DevClusterDockerLoadBalancerAvailableCondition).Message).To(Equal("Load balancer disabled"))
}

func TestReconcileNormalWithLoadBalancerEnabledByDefault(t *testing.T) {
	g := NewWithT(t)

	devCluster := &infrav1.DevCluster{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-devcluster",
			Namespace: "default",
		},
		Spec: infrav1.DevClusterSpec{
			ControlPlaneEndpoint: infrav1.APIEndpoint{
				Port: 6443,
			},
			Backend: infrav1.DevClusterBackendSpec{
				Docker: &infrav1.DockerClusterBackendSpec{
					LoadBalancer: infrav1.DockerLoadBalancer{
						Enabled: nil,
					},
				},
			},
		},
	}

	r := &ClusterBackEndReconciler{}

	_, err := r.ReconcileNormal(ctx, cluster, devCluster)

	g.Expect(err).To(HaveOccurred())
	g.Expect(conditions.Has(devCluster, infrav1.DevClusterDockerLoadBalancerAvailableCondition)).To(BeTrue())
	g.Expect(conditions.IsFalse(devCluster, infrav1.DevClusterDockerLoadBalancerAvailableCondition)).To(BeTrue())
}

func TestReconcileDeleteWithLoadBalancerDisabled(t *testing.T) {
	g := NewWithT(t)

	devCluster := &infrav1.DevCluster{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-devcluster",
			Namespace: "default",
			Finalizers: []string{
				infrav1.ClusterFinalizer,
			},
		},
		Spec: infrav1.DevClusterSpec{
			ControlPlaneEndpoint: infrav1.APIEndpoint{
				Port: 6443,
			},
			Backend: infrav1.DevClusterBackendSpec{
				Docker: &infrav1.DockerClusterBackendSpec{
					LoadBalancer: infrav1.DockerLoadBalancer{
						Enabled: ptr.To(false),
					},
				},
			},
		},
	}

	r := &ClusterBackEndReconciler{}

	_, err := r.ReconcileDelete(ctx, cluster, devCluster)

	g.Expect(err).ToNot(HaveOccurred())
	g.Expect(devCluster.Finalizers).To(BeEmpty())
}

func TestReconcileDeleteWithLoadBalancerEnabled(t *testing.T) {
	g := NewWithT(t)

	devCluster := &infrav1.DevCluster{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-devcluster",
			Namespace: "default",
			Finalizers: []string{
				infrav1.ClusterFinalizer,
			},
		},
		Spec: infrav1.DevClusterSpec{
			ControlPlaneEndpoint: infrav1.APIEndpoint{
				Port: 6443,
			},
			Backend: infrav1.DevClusterBackendSpec{
				Docker: &infrav1.DockerClusterBackendSpec{
					LoadBalancer: infrav1.DockerLoadBalancer{
						Enabled: ptr.To(true),
					},
				},
			},
		},
	}

	r := &ClusterBackEndReconciler{}

	_, err := r.ReconcileDelete(ctx, cluster, devCluster)

	g.Expect(err).To(HaveOccurred())
	g.Expect(conditions.Has(devCluster, infrav1.DevClusterDockerLoadBalancerAvailableCondition)).To(BeTrue())
	g.Expect(conditions.IsFalse(devCluster, infrav1.DevClusterDockerLoadBalancerAvailableCondition)).To(BeTrue())
}
