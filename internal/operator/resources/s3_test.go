// Copyright SAP SE
// SPDX-License-Identifier: Apache-2.0

package resources

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/cobaltcore-dev/thalamus/api/v1alpha1"
	"github.com/cobaltcore-dev/thalamus/internal/operator/testutil"
)

const s3FixtureBase = "s3://s3.us-west-2.amazonaws.com/air-example-data/rayllm-ossci/qwen3-0.6b"

// celS3Pattern extracts the s3 grammar from the spec.base CEL rule in the api source.
func celS3Pattern(t *testing.T) string {
	t.Helper()
	source, err := os.ReadFile("../../../api/v1alpha1/modelartifact_types.go")
	if err != nil {
		t.Fatalf("read modelartifact_types.go: %v", err)
	}
	for _, match := range regexp.MustCompile(`rule="([^"]+)"`).FindAllSubmatch(source, -1) {
		for _, operand := range regexp.MustCompile(`matches\('([^']+)'\)`).FindAllStringSubmatch(string(match[1]), -1) {
			if pattern := operand[1]; strings.HasPrefix(pattern, "^s3") {
				return pattern
			}
		}
	}
	t.Fatal("no s3 grammar found in the spec.base XValidation rule")
	return ""
}

func TestParseS3URI(t *testing.T) {
	// Valid locations must also pass CEL admission.
	cel := regexp.MustCompile(celS3Pattern(t))
	for _, tt := range []struct {
		name, uri, endpoint, bucket, prefix string
	}{
		{
			name:     "aws regional endpoint",
			uri:      "s3://s3.us-west-2.amazonaws.com/air-example-data/rayllm-ossci/qwen3-0.6b",
			endpoint: "s3.us-west-2.amazonaws.com", bucket: "air-example-data",
			prefix: "rayllm-ossci/qwen3-0.6b",
		},
		{
			name:     "custom endpoint with port",
			uri:      "s3://minio.example.org:9000/models/smollm2-135m",
			endpoint: "minio.example.org:9000", bucket: "models", prefix: "smollm2-135m",
		},
		{
			name:     "trailing slash is trimmed",
			uri:      "s3://s3.amazonaws.com/b/p/",
			endpoint: "s3.amazonaws.com", bucket: "b", prefix: "p",
		},
		{
			name:     "percent-encoded prefix is decoded",
			uri:      "s3://s3.amazonaws.com/b/keys/a%3Fb",
			endpoint: "s3.amazonaws.com", bucket: "b", prefix: "keys/a?b",
		},
		{
			name: "non-s3 URI leaves everything empty",
			uri:  "hf://arnir0/Tiny-LLM",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := parseS3URI(tt.uri)
			if got.Endpoint != tt.endpoint || got.Bucket != tt.bucket || got.Prefix != tt.prefix {
				t.Errorf("parseS3URI(%q):\ngot:  %+v\nwant: endpoint=%q bucket=%q prefix=%q",
					tt.uri, got, tt.endpoint, tt.bucket, tt.prefix)
			}
			if tt.bucket != "" && !cel.MatchString(tt.uri) {
				t.Errorf("%s: parser accepts %q but the CEL rule rejects it", tt.name, tt.uri)
			}
		})
	}
}

func TestS3LocationRegion(t *testing.T) {
	for _, tt := range []struct{ name, endpoint, want string }{
		{"regional", "s3.us-west-2.amazonaws.com", "us-west-2"},
		{"dualstack", "s3.dualstack.eu-west-1.amazonaws.com", "eu-west-1"},
		{"fips", "s3-fips.us-gov-west-1.amazonaws.com", "us-gov-west-1"},
		{"global", "s3.amazonaws.com", "us-east-1"},
		{"custom endpoint", "minio.example.org:9000", "us-east-1"},
		{"empty endpoint", "", "us-east-1"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := (s3Location{Endpoint: tt.endpoint}).Region(); got != tt.want {
				t.Errorf("Region() of %q:\ngot:  %q\nwant: %q", tt.endpoint, got, tt.want)
			}
		})
	}
}

func TestBuildArtifactDownloadJob_S3(t *testing.T) {
	_, artifact := testutil.Fixture("tiny-llm", "default").Base(s3FixtureBase).Build()
	artifact.Spec.Volume = &v1alpha1.ModelArtifactVolume{ClaimName: "model-data"}

	job := BuildArtifactDownloadJob(artifact, artifact.DownloadJobName())
	c := job.Spec.Template.Spec.Containers[0]

	if c.Image != s3DownloadImage {
		t.Errorf("image:\ngot:  %q\nwant: %q", c.Image, s3DownloadImage)
	}
	wantArgs := slices.Concat([]string{
		"s3", "sync",
		"s3://air-example-data/rayllm-ossci/qwen3-0.6b",
		baseModelPath,
		"--no-sign-request",
		"--endpoint-url", "https://s3.us-west-2.amazonaws.com",
		"--region", "us-west-2",
		"--exclude", "*",
	}, patternArgs("--include"))
	if !slices.Equal(c.Args, wantArgs) {
		t.Errorf("args:\ngot:  %v\nwant: %v", c.Args, wantArgs)
	}
	checkHardenedContainerSecurityContext(t, c.Name, c.SecurityContext, distrolessNobody)
}

func TestBuildEngineDeployment_MixedProtocols(t *testing.T) {
	model, artifact := testutil.Fixture("tiny-llm", "default").
		Base("s3://minio.example.org:9000/models/base-model").
		Draft("hf://arnir0/Tiny-Draft").Build()

	dep, err := BuildEngineDeployment(model, artifact)
	if err != nil {
		t.Fatalf("BuildEngineDeployment: %v", err)
	}
	init := dep.Spec.Template.Spec.InitContainers
	if len(init) != 2 {
		t.Fatalf("init containers:\ngot:  %d\nwant: 2", len(init))
	}

	// Base and draft resolve their protocols independently.
	base, draft := init[0], init[1]
	if base.Image != s3DownloadImage {
		t.Errorf("base container image:\ngot:  %q\nwant: %q", base.Image, s3DownloadImage)
	}
	if !slices.Contains(base.Args, "https://minio.example.org:9000") ||
		!slices.Contains(base.Args, "s3://models/base-model") {
		t.Errorf("base container args:\ngot:  %v", base.Args)
	}
	if draft.Image != modelDownloadImage {
		t.Errorf("draft container image:\ngot:  %q\nwant: %q", draft.Image, modelDownloadImage)
	}
	if !slices.Contains(draft.Args, "arnir0/Tiny-Draft") {
		t.Errorf("draft container args:\ngot:  %v", draft.Args)
	}
}
