package list

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func Test_gitlabNextPage(t *testing.T) {
	base := "https://gitlab.com/api/v4/projects/1/releases?id=1&order_by=released_at"

	tests := []struct {
		name string
		link string
		want int
	}{
		{name: "no header", link: "", want: 0},
		{
			name: "page followed by other parameters",
			link: "<" + base + `&page=2&per_page=20&sort=desc>; rel="next", ` +
				"<" + base + `&page=1&per_page=20&sort=desc>; rel="first", ` +
				"<" + base + `&page=9&per_page=20&sort=desc>; rel="last"`,
			want: 2,
		},
		{
			name: "next is not the first link",
			link: "<" + base + `&page=2&per_page=20&sort=desc>; rel="prev", ` +
				"<" + base + `&page=4&per_page=20&sort=desc>; rel="next", ` +
				"<" + base + `&page=1&per_page=20&sort=desc>; rel="first"`,
			want: 4,
		},
		{
			name: "page is the last parameter",
			link: `<https://gitlab.example.org/api/v4/projects/1/releases?page=3>; rel="next"`,
			want: 3,
		},
		{
			name: "last page has no next link",
			link: "<" + base + `&page=8&per_page=20&sort=desc>; rel="prev", ` +
				"<" + base + `&page=1&per_page=20&sort=desc>; rel="first", ` +
				"<" + base + `&page=9&per_page=20&sort=desc>; rel="last"`,
			want: 0,
		},
		{
			name: "per_page alone is not a page number",
			link: "<" + base + `&per_page=20>; rel="next"`,
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := gitlabNextPage(tt.link); got != tt.want {
				t.Errorf("gitlabNextPage() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGitlabRelease_Get_followsPagination(t *testing.T) {
	t.Setenv("GITLAB_TOKEN", "")

	pages := map[string]string{
		"1": `[{"tag_name":"v1.3.0","name":"v1.3.0"},{"tag_name":"v1.2.0","name":"v1.2.0"}]`,
		"2": `[{"tag_name":"v1.1.0","name":"v1.1.0"},{"tag_name":"v1.0.0","name":"v1.0.0"}]`,
		"3": `[{"tag_name":"v0.9.0","name":"v0.9.0"}]`,
	}

	const linkFmt = `<%s/releases?id=1&page=%d&per_page=2&sort=desc>; rel="%s"`

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		link := func(p int, rel string) string {
			return fmt.Sprintf(linkFmt, srv.URL, p, rel)
		}

		var links []string
		switch page {
		case "1":
			links = []string{link(2, "next")}
		case "2":
			links = []string{link(1, "prev"), link(3, "next")}
		case "3":
			links = []string{link(2, "prev")}
		default:
			http.NotFound(w, r)
			return
		}
		links = append(links, link(1, "first"), link(3, "last"))

		w.Header().Set("Link", strings.Join(links, ", "))
		fmt.Fprint(w, pages[page])
	}))
	defer srv.Close()

	g := GitlabRelease{url: srv.URL + "/releases", exclude: `^v0\.`}

	got, err := g.Get(context.Background())
	if err != nil {
		t.Fatalf("GitlabRelease.Get() error = %v", err)
	}

	want := []string{"v1.3.0", "v1.2.0", "v1.1.0", "v1.0.0"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("GitlabRelease.Get() = %v, want %v", got, want)
	}
}
