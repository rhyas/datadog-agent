// Unless explicitly stated otherwise all files in this repository are licensed
// under the Apache License Version 2.0.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2016-present Datadog, Inc.

package util

import (
	"os"
	"strings"
)

// ParseExtraTags parses the DD_EXTRA_TAGS environment variable and returns a slice of tags.
// The format is comma-separated tag:value pairs, e.g., "env:prod,team:backend,version:1.2.3"
func ParseExtraTags() []string {
	extraTags := os.Getenv("DD_EXTRA_TAGS")
	if extraTags == "" {
		return nil
	}

	// Split by comma and clean up whitespace
	tags := strings.Split(extraTags, ",")
	var result []string
	
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag != "" {
			result = append(result, tag)
		}
	}
	
	return result
}
