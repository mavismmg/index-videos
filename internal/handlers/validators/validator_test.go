package validators

import (
	"testing"

	"streaming/internal/handlers/dto"
)

func TestValidateJobCreate(t *testing.T) {
	cases := []struct {
		name    string
		req     dto.JobCreateRequest
		wantErr bool
	}{
		{"empty", dto.JobCreateRequest{Name: ""}, true},
		{"short", dto.JobCreateRequest{Name: "ab"}, true},
		{"ok", dto.JobCreateRequest{Name: "valid name"}, false},
	}

	for _, tc := range cases {
		err := ValidateJobCreate(&tc.req)
		if (err != nil) != tc.wantErr {
			t.Fatalf("case %s: expected err=%v got=%v", tc.name, tc.wantErr, err)
		}
	}
}

func TestValidateDownloadRequest(t *testing.T) {
	cases := []struct {
		name    string
		req     dto.DownloadRequest
		wantErr bool
	}{
		{"empty", dto.DownloadRequest{URL: ""}, true},
		{"badurl", dto.DownloadRequest{URL: "not-a-url"}, true},
		{"ok", dto.DownloadRequest{URL: "https://example.com/video"}, false},
	}

	for _, tc := range cases {
		err := ValidateDownloadRequest(&tc.req)
		if (err != nil) != tc.wantErr {
			t.Fatalf("case %s: expected err=%v got=%v", tc.name, tc.wantErr, err)
		}
	}
}
