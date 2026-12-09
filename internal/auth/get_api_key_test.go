package auth

import (
	"net/http"
	"testing"
)

func TestGetAPIKey(t *testing.T) {
	tests := []struct {
		name       string
		headers    http.Header
		wantAPIKey string
		wantErr    string
	}{
		{
			name: "valid API key",
			headers: http.Header{
				"Authorization": []string{"ApiKey valid-key"},
			},
			wantAPIKey: "valid-key",
		},
		{
			name:    "missing authorization header",
			headers: http.Header{},
			wantErr: ErrNoAuthHeaderIncluded.Error(),
		},
		{
			name: "malformed authorization header",
			headers: http.Header{
				"Authorization": []string{"Bearer token"},
			},
			wantErr: "malformed authorization header",
		},
		{
			name: "missing API key",
			headers: http.Header{
				"Authorization": []string{"ApiKey"},
			},
			wantErr: "malformed authorization header",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotAPIKey, gotErr := GetAPIKey(tt.headers)

			if gotAPIKey != tt.wantAPIKey {
				t.Errorf("GetAPIKey() API key = %q, want %q", gotAPIKey, tt.wantAPIKey)
			}

			if tt.wantErr == "" {
				if gotErr != nil {
					t.Errorf("GetAPIKey() unexpected error: %v", gotErr)
				}
				return
			}

			if gotErr == nil {
				t.Fatalf("GetAPIKey() error = nil, want %q", tt.wantErr)
			}
			if gotErr.Error() != tt.wantErr {
				t.Errorf("GetAPIKey() error = %q, want %q", gotErr.Error(), tt.wantErr)
			}
		})
	}
}
