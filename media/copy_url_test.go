package media

import (
	"context"
	"testing"

	"github.com/qor5/x/v3/oss/filesystem"

	"github.com/qor5/admin/v3/media/oss"
)

// endpointStorage is a storage whose endpoint is configurable, standing in for
// an S3 client configured with or without an explicit endpoint.
type endpointStorage struct {
	*filesystem.FileSystem
	endpoint string
}

func (s endpointStorage) GetEndpoint(context.Context) string { return s.endpoint }

func TestCopyURLExpr(t *testing.T) {
	cases := []struct {
		name     string
		endpoint string
		src      string
		want     string
	}{
		{
			name:     "scheme-relative URL, https endpoint",
			endpoint: "https://cdn.example.test",
			src:      "//cdn.example.test/system/media_libraries/1/file.jpg",
			want:     `"https://cdn.example.test/system/media_libraries/1/file.jpg"`,
		},
		{
			name:     "scheme-relative URL, http endpoint",
			endpoint: "http://localhost:9000",
			src:      "//localhost:9000/system/media_libraries/1/file.jpg",
			want:     `"http://localhost:9000/system/media_libraries/1/file.jpg"`,
		},
		{
			name:     "scheme-relative URL, endpoint without scheme",
			endpoint: "bucket.s3.ap-northeast-1.amazonaws.com",
			src:      "//bucket.s3.ap-northeast-1.amazonaws.com/system/media_libraries/1/file.jpg",
			want:     `"https://bucket.s3.ap-northeast-1.amazonaws.com/system/media_libraries/1/file.jpg"`,
		},
		{
			name:     "root-relative URL takes the admin page origin",
			endpoint: "/",
			src:      "/system/media_libraries/1/file.jpg",
			want:     `$event.view.window.location.origin+"/system/media_libraries/1/file.jpg"`,
		},
		{
			name:     "absolute https URL is copied as is",
			endpoint: "http://localhost:9000",
			src:      "https://cdn.example.test/a.jpg",
			want:     `"https://cdn.example.test/a.jpg"`,
		},
		{
			name:     "absolute http URL is copied as is",
			endpoint: "https://cdn.example.test",
			src:      "http://cdn.example.test/a.jpg",
			want:     `"http://cdn.example.test/a.jpg"`,
		},
	}
	prev := oss.Storage
	t.Cleanup(func() { oss.Storage = prev })
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			oss.Storage = endpointStorage{FileSystem: filesystem.New(t.TempDir()), endpoint: c.endpoint}
			if got := copyURLExpr(c.src); got != c.want {
				t.Errorf("copyURLExpr(%q) with endpoint %q = %s, want %s", c.src, c.endpoint, got, c.want)
			}
		})
	}
}
