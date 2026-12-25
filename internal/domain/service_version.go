package domain

import (
	"regexp"
	"strings"
)

var serviceVersionPattern = regexp.MustCompile(`\d+(?:\.\d+){1,3}`)

// InferServiceVersionFromMetadata extracts a dotted version from service
// names or install paths, for example "Elasticsearch 7.15.0" or
// "mysql-9.1.0-winx64". It is only used as a fallback for discovered services.
func InferServiceVersionFromMetadata(values ...string) string {
	for _, value := range values {
		if version := serviceVersionPattern.FindString(value); version != "" {
			return version
		}
	}
	return ""
}

// VersionFromDockerImage extracts the tag from an image reference such as
// "redis:7.2" or "ghcr.io/example/app:v1.2.3@sha256:...".
func VersionFromDockerImage(image string) string {
	image = strings.TrimSpace(image)
	if index := strings.IndexByte(image, '@'); index >= 0 {
		image = image[:index]
	}
	if index := strings.LastIndexByte(image, '/'); index >= 0 {
		image = image[index+1:]
	}
	if index := strings.LastIndexByte(image, ':'); index >= 0 {
		return strings.TrimSpace(image[index+1:])
	}
	return ""
}
