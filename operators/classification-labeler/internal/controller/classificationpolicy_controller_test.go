// Copyright The ZTA Core Distro Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package controller

import (
	"testing"

	v1alpha1 "github.com/ztacore-distro/ztacore-distro/operators/classification-labeler/api/v1alpha1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestClassificationPolicy_Apply(t *testing.T) {
	policy := &v1alpha1.ClassificationPolicy{
		Spec: v1alpha1.ClassificationPolicySpec{
			DefaultClassification: "CUI",
			NamespaceSelectors: []metav1.LabelSelector{
				{MatchLabels: map[string]string{"classification": "SECRET"}},
			},
		},
	}

	ns := &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{
			Name:   "test-ns",
			Labels: map[string]string{"classification": "SECRET"},
		},
	}

	result := applyClassification(policy, ns)
	if result != "SECRET" {
		t.Errorf("expected classification SECRET, got %s", result)
	}
}
