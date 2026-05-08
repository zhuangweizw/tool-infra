package imageutils

import (
	"testing"
)

func TestIsNetworkImage(t *testing.T) {
	testCases := []struct {
		name     string
		imageURL string
		want     bool
	}{
		{
			name:     "Valid HTTP URL",
			imageURL: "http://example.com/image.jpg",
			want:     true,
		},
		{
			name:     "Valid HTTPS URL",
			imageURL: "https://example.com/image.jpg",
			want:     true,
		},
		{
			name:     "Invalid URL",
			imageURL: "example.com/image.jpg",
			want:     false,
		},
		{
			name:     "Local File Path",
			imageURL: "/path/to/image.jpg",
			want:     false,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := IsNetworkImage(tc.imageURL)
			if got != tc.want {
				t.Errorf("IsNetworkImage(%q) = %t, want %t", tc.imageURL, got, tc.want)
			}
		})
	}
}

func TestExtractImagePath(t *testing.T) {
	testCases := []struct {
		name     string
		imageURL string
		want     string
		wantErr  bool
	}{
		{
			name:     "Valid HTTP URL",
			imageURL: "http://example.com/image.jpg",
			want:     "/image.jpg",
			wantErr:  false,
		},
		{
			name:     "Valid HTTPS URL",
			imageURL: "https://example.com/image.jpg",
			want:     "/image.jpg",
			wantErr:  false,
		},
		{
			name:     "Invalid URL",
			imageURL: "example.com/image.jpg",
			want:     "example.com/image.jpg",
			wantErr:  false,
		},
		{
			name:     "Local File Path",
			imageURL: "/path/to/image.jpg",
			want:     "/path/to/image.jpg",
			wantErr:  false,
		},
		{
			name:     "Invalid URL",
			imageURL: "https://frlcms1.oss-cn-shanghai.aliyuncs.com/activityPhoto/1743674872602tcl1hpjw4",
			want:     "/activityPhoto/1743674872602tcl1hpjw4",
			wantErr:  false,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ExtractImagePath(tc.imageURL)
			if (err != nil) != tc.wantErr {
				t.Errorf("ExtractImagePath(%q) error = %v, wantErr %v", tc.imageURL, err, tc.wantErr)
				return
			}
			if got != tc.want {
				t.Errorf("ExtractImagePath(%q) = %q, want %q", tc.imageURL, got, tc.want)
			}
		})
	}
}
