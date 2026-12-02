// Copyright SAP SE
// SPDX-License-Identifier: Apache-2.0

package resources

import (
	"net/url"
	"slices"
	"strings"

	corev1 "k8s.io/api/core/v1"
)

const s3DownloadImage = "public.ecr.aws/aws-cli/aws-cli:2.43.2"

// s3DefaultRegion is the fallback region for endpoints that do not encode one.
const s3DefaultRegion = "us-east-1"

// s3Container returns a downloader that anonymously fetches weights from a public S3 bucket.
func s3Container(source, outputDir string) corev1.Container {
	location := parseS3URI(source)
	// TODO: fail the download when the prefix matches no objects; s3 sync
	// succeeds silently on an empty result.
	return corev1.Container{
		Image: s3DownloadImage,
		Args: slices.Concat(
			[]string{
				"s3", "sync",
				"s3://" + location.Bucket + "/" + location.Prefix,
				outputDir,
				"--no-sign-request",
				"--endpoint-url", "https://" + location.Endpoint,
				"--region", location.Region(),
				"--exclude", "*", // sync includes everything by default
			},
			patternArgs("--include"),
		),
		VolumeMounts: []corev1.VolumeMount{modelVolumeMount()},
	}
}

// s3Location is a parsed s3:// model source URI.
type s3Location struct {
	Endpoint string // S3 endpoint host with an optional port.
	Bucket   string // First path segment after the endpoint host.
	Prefix   string // Object key prefix under the bucket.
}

// parseS3URI parses an s3://<endpoint>/<bucket>/<prefix> URL. CEL admission
// enforces the grammar, so parsing is structural and never fails.
func parseS3URI(uri string) (location s3Location) {
	rest, ok := strings.CutPrefix(uri, "s3://")
	if !ok {
		return location
	}
	host, path, _ := strings.Cut(rest, "/")
	location.Endpoint = host
	bucket, prefix, _ := strings.Cut(path, "/")
	location.Bucket = unescapeOrRaw(bucket)
	location.Prefix = strings.TrimSuffix(unescapeOrRaw(prefix), "/")
	return location
}

// unescapeOrRaw percent-decodes s and falls back to the raw string on invalid escapes.
func unescapeOrRaw(s string) string {
	if decoded, err := url.PathUnescape(s); err == nil {
		return decoded
	}
	return s
}

// Region returns the endpoint's AWS region and defaults to us-east-1.
func (l s3Location) Region() string {
	if label, ok := strings.CutSuffix(l.Endpoint, ".amazonaws.com"); ok && strings.Contains(label, ".") {
		return label[strings.LastIndex(label, ".")+1:]
	}
	return s3DefaultRegion
}
