// Unless explicitly stated otherwise all files in this repository are licensed
// under the Apache License Version 2.0.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2016-present Datadog, Inc.

package message

import (
	"os"
	"testing"

	"github.com/DataDog/datadog-agent/comp/logs/agent/config"
	"github.com/DataDog/datadog-agent/pkg/logs/sources"
	"github.com/stretchr/testify/assert"
)

func TestOriginWithExtraTags(t *testing.T) {
	tests := []struct {
		name           string
		extraTags      string
		configTags     []string
		processingTags []string
		expectedTags   []string
	}{
		{
			name:           "no extra tags",
			extraTags:      "",
			configTags:     []string{"config:tag1"},
			processingTags: []string{"processing:tag1"},
			expectedTags:   []string{"config:tag1", "processing:tag1"},
		},
		{
			name:           "with extra tags",
			extraTags:      "env:prod,team:backend",
			configTags:     []string{"config:tag1"},
			processingTags: []string{"processing:tag1"},
			expectedTags:   []string{"config:tag1", "processing:tag1", "env:prod", "team:backend"},
		},
		{
			name:           "only extra tags",
			extraTags:      "datacenter:us-east-1,version:1.2.3",
			configTags:     []string{},
			processingTags: []string{},
			expectedTags:   []string{"datacenter:us-east-1", "version:1.2.3"},
		},
		{
			name:           "extra tags with spaces",
			extraTags:      "env:prod, team:backend , version:1.2.3",
			configTags:     []string{"service:web"},
			processingTags: []string{},
			expectedTags:   []string{"service:web", "env:prod", "team:backend", "version:1.2.3"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set up environment variable
			if tt.extraTags != "" {
				os.Setenv("DD_EXTRA_TAGS", tt.extraTags)
			} else {
				os.Unsetenv("DD_EXTRA_TAGS")
			}
			defer os.Unsetenv("DD_EXTRA_TAGS")

			// Create a log source with config tags
			logSource := &sources.LogSource{
				Config: &config.LogsConfig{
					Tags: tt.configTags,
				},
			}

			// Create origin
			origin := NewOrigin(logSource)

			// Test Tags method
			tags := origin.Tags(tt.processingTags)
			assert.Equal(t, tt.expectedTags, tags)

			// Test TagsToString method
			tagsString := origin.TagsToString(tt.processingTags)
			if len(tt.expectedTags) > 0 {
				expectedString := ""
				for i, tag := range tt.expectedTags {
					if i > 0 {
						expectedString += ","
					}
					expectedString += tag
				}
				assert.Equal(t, expectedString, tagsString)
			} else {
				assert.Equal(t, "", tagsString)
			}
		})
	}
}

func TestOriginTagsPayloadWithExtraTags(t *testing.T) {
	// Set up environment variable
	os.Setenv("DD_EXTRA_TAGS", "env:prod,team:backend")
	defer os.Unsetenv("DD_EXTRA_TAGS")

	// Create a log source
	logSource := &sources.LogSource{
		Config: &config.LogsConfig{
			Source: "test-source",
			Tags:   []string{"config:tag1"},
		},
	}

	// Create origin
	origin := NewOrigin(logSource)

	// Test TagsPayload method
	payload := origin.TagsPayload([]string{"processing:tag1"})
	payloadString := string(payload)

	// Should contain source, config tags, processing tags, and extra tags
	assert.Contains(t, payloadString, `[dd ddsource="test-source"]`)
	assert.Contains(t, payloadString, `[dd ddtags="config:tag1,processing:tag1,env:prod,team:backend"]`)
}
