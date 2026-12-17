package media

import "testing"

func TestCopyURLExpr(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "scheme-relative URL takes the admin page scheme",
			src:  "//cdn.example.test/system/media_libraries/1/file.jpg",
			want: `$event.view.window.location.protocol+"//cdn.example.test/system/media_libraries/1/file.jpg"`,
		},
		{
			name: "root-relative URL takes the admin page origin",
			src:  "/system/media_libraries/1/file.jpg",
			want: `$event.view.window.location.origin+"/system/media_libraries/1/file.jpg"`,
		},
		{
			name: "absolute https URL is copied as is",
			src:  "https://cdn.example.test/a.jpg",
			want: `"https://cdn.example.test/a.jpg"`,
		},
		{
			name: "absolute http URL is copied as is",
			src:  "http://cdn.example.test/a.jpg",
			want: `"http://cdn.example.test/a.jpg"`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := copyURLExpr(c.src); got != c.want {
				t.Errorf("copyURLExpr(%q) = %s, want %s", c.src, got, c.want)
			}
		})
	}
}
