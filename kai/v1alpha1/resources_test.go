// Copyright 2026 NVIDIA CORPORATION
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/xhit/go-str2duration/v2"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"sigs.k8s.io/yaml"
)

// queueMinRuntimePatterns returns the patterns of the queue minRuntime fields in the CRD as it ships.
func queueMinRuntimePatterns(path string) map[string]*regexp.Regexp {
	data, err := os.ReadFile(filepath.Clean(path))
	Expect(err).NotTo(HaveOccurred())

	var crd apiextensionsv1.CustomResourceDefinition
	Expect(yaml.Unmarshal(data, &crd)).To(Succeed())
	Expect(crd.Spec.Versions).To(HaveLen(1))

	queue := crd.Spec.Versions[0].Schema.OpenAPIV3Schema.Properties["spec"].Properties["queues"].Items.Schema
	patterns := map[string]*regexp.Regexp{}
	for name, field := range queue.Properties["minRuntime"].Properties {
		patterns[name] = regexp.MustCompile(field.Pattern)
	}
	Expect(patterns).To(HaveKey("preemptMinRuntime"))
	Expect(patterns).To(HaveKey("reclaimMinRuntime"))
	return patterns
}

var _ = Describe("Queue minRuntime", func() {
	for _, crd := range []string{
		"../../config/crd/kai.resources_projects.yaml",
		"../../config/crd/kai.resources_departments.yaml",
	} {
		DescribeTable(filepath.Base(crd),
			func(value string, accepted bool) {
				for name, pattern := range queueMinRuntimePatterns(crd) {
					Expect(pattern.MatchString(value)).To(Equal(accepted), name)
				}
				if accepted {
					// Consumers parse these values with str2duration, so every value the schema
					// accepts must parse.
					_, err := str2duration.ParseDuration(value)
					Expect(err).NotTo(HaveOccurred())
				}
			},
			Entry("accepts minutes", "5m", true),
			Entry("accepts combined units", "1h30m", true),
			Entry("accepts a fraction", "1.5h", true),
			Entry("accepts zero", "0", true),
			Entry("accepts days", "2d", true),
			Entry("accepts weeks", "1w", true),
			Entry("rejects an unknown unit", "1y", false),
			Entry("rejects a negative duration", "-5m", false),
			Entry("rejects words", "5 minutes", false),
		)
	}
})

var _ = Describe("Queue resource quota descriptions", func() {
	for _, crd := range []string{
		"../../config/crd/kai.resources_projects.yaml",
		"../../config/crd/kai.resources_departments.yaml",
	} {
		It(filepath.Base(crd)+" describes every quota field and its special values", func() {
			data, err := os.ReadFile(filepath.Clean(crd))
			Expect(err).NotTo(HaveOccurred())

			var def apiextensionsv1.CustomResourceDefinition
			Expect(yaml.Unmarshal(data, &def)).To(Succeed())
			Expect(def.Spec.Versions).To(HaveLen(1))

			queue := def.Spec.Versions[0].Schema.OpenAPIV3Schema.Properties["spec"].Properties["queues"].Items.Schema
			resources := queue.Properties["resources"].Properties
			for _, resource := range []string{"gpu", "cpu", "memory"} {
				fields := resources[resource].Properties
				Expect(fields).To(HaveLen(3), resource)

				// kubectl explain shows only these descriptions, so each must state what
				// -1 and the default 0 mean. Joining on single spaces keeps the assertions
				// independent of how the GoDoc wraps.
				description := map[string]string{}
				for name, field := range fields {
					description[name] = strings.Join(strings.Fields(field.Description), " ")
					Expect(description[name]).To(ContainSubstring("0, the default"), resource+"."+name)
				}
				Expect(description["deserved"]).To(ContainSubstring("-1 means unlimited"), resource)
				Expect(description["limit"]).To(ContainSubstring("-1 means no ceiling"), resource)
				Expect(description["overQuotaWeight"]).To(ContainSubstring("never borrows"), resource)
			}
		})
	}
})
