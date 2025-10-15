// Unless explicitly stated otherwise all files in this repository are licensed
// under the Apache License Version 2.0.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2016-present Datadog, Inc.

package util

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseExtraTags(t *testing.T) {
	tests := []struct {
		name     string
		envValue string
		expected []string
	}{
		{
			name:     "empty environment variable",
			envValue: "",
			expected: nil,
		},
		{
			name:     "single tag",
			envValue: "env:prod",
			expected: []string{"env:prod"},
		},
		{
			name:     "multiple tags",
			envValue: "env:prod,team:backend,version:1.2.3",
			expected: []string{"env:prod", "team:backend", "version:1.2.3"},
		},
		{
			name:     "tags with spaces",
			envValue: "env:prod, team:backend , version:1.2.3",
			expected: []string{"env:prod", "team:backend", "version:1.2.3"},
		},
		{
			name:     "tags with empty values",
			envValue: "env:prod,,team:backend,",
			expected: []string{"env:prod", "team:backend"},
		},
		{
			name:     "complex tag values",
			envValue: "datacenter:us-east-1,service:web-api,build:2023.12.01-abc123",
			expected: []string{"datacenter:us-east-1", "service:web-api", "build:2023.12.01-abc123"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set the environment variable
			if tt.envValue != "" {
				os.Setenv("DD_EXTRA_TAGS", tt.envValue)
			} else {
				os.Unsetenv("DD_EXTRA_TAGS")
			}
			defer os.Unsetenv("DD_EXTRA_TAGS")

			result := ParseExtraTags()
			assert.Equal(t, tt.expected, result)
		})
	}
}
