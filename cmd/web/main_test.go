package main

import "testing"

func TestNewNegotiationServiceRequiresKeyAndModel(t *testing.T) {
	for _, test := range []struct {
		name   string
		apiKey string
		model  string
	}{
		{name: "both missing"},
		{name: "model missing", apiKey: "non-secret-test-key"},
		{name: "key missing", model: "test-model"},
		{name: "blank key", apiKey: "  ", model: "test-model"},
		{name: "blank model", apiKey: "non-secret-test-key", model: "  "},
	} {
		t.Run(test.name, func(t *testing.T) {
			if service := newNegotiationService(test.apiKey, test.model); service != nil {
				t.Fatalf("newNegotiationService() = %#v, want nil without both settings", service)
			}
		})
	}
}
