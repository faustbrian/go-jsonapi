package jsonapi_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"testing"

	jsonapi "github.com/faustbrian/go-jsonapi/v2"
)

func offsetLinksJSON(t *testing.T, page jsonapi.OffsetPage) map[string]any {
	t.Helper()
	links, err := page.Links()
	if err != nil {
		t.Fatalf("Links() error = %v", err)
	}
	encoded, err := json.Marshal(links)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	return decoded
}

func offsetURL(offset, size int) string {
	return fmt.Sprintf("/articles?page%%5Boffset%%5D=%d&page%%5Bsize%%5D=%d", offset, size)
}

func TestOffsetPageLinks(t *testing.T) {
	t.Parallel()

	request, err := url.Parse("/articles?page[offset]=4&page[size]=2")
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name   string
		offset int
		total  int
		want   map[string]any
	}{
		{name: "first page", offset: 0, total: 5, want: map[string]any{
			"first": offsetURL(0, 2), "last": offsetURL(4, 2), "prev": nil, "next": offsetURL(2, 2),
		}},
		{name: "middle page", offset: 2, total: 5, want: map[string]any{
			"first": offsetURL(0, 2), "last": offsetURL(4, 2), "prev": offsetURL(0, 2), "next": offsetURL(4, 2),
		}},
		{name: "last partial page", offset: 4, total: 5, want: map[string]any{
			"first": offsetURL(0, 2), "last": offsetURL(4, 2), "prev": offsetURL(2, 2), "next": nil,
		}},
		{name: "last full page", offset: 4, total: 6, want: map[string]any{
			"first": offsetURL(0, 2), "last": offsetURL(4, 2), "prev": offsetURL(2, 2), "next": nil,
		}},
		{name: "unaligned offset clamps prev", offset: 1, total: 5, want: map[string]any{
			"first": offsetURL(0, 2), "last": offsetURL(4, 2), "prev": offsetURL(0, 2), "next": offsetURL(3, 2),
		}},
		{name: "empty collection", offset: 0, total: 0, want: map[string]any{
			"first": offsetURL(0, 2), "last": offsetURL(0, 2), "prev": nil, "next": nil,
		}},
		{name: "offset past total steps back to last", offset: 10, total: 5, want: map[string]any{
			"first": offsetURL(0, 2), "last": offsetURL(4, 2), "prev": offsetURL(4, 2), "next": nil,
		}},
		{name: "unaligned offset past last", offset: 5, total: 5, want: map[string]any{
			"first": offsetURL(0, 2), "last": offsetURL(4, 2), "prev": offsetURL(4, 2), "next": nil,
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got := offsetLinksJSON(t, jsonapi.OffsetPage{URL: request, Offset: test.offset, Size: 2, Total: test.total})
			if fmt.Sprint(got) != fmt.Sprint(test.want) {
				t.Fatalf("links = %v, want %v", got, test.want)
			}
		})
	}
	if request.String() != "/articles?page[offset]=4&page[size]=2" {
		t.Fatalf("Links() modified the request URL to %s", request)
	}
}

func TestOffsetPageLinksKeepOtherParametersAndCustomNames(t *testing.T) {
	t.Parallel()

	request, err := url.Parse("https://example.com/articles?filter%5Bname%5D=a%20b&sort=-created&page%5Bstart%5D=9#top")
	if err != nil {
		t.Fatal(err)
	}
	got := offsetLinksJSON(t, jsonapi.OffsetPage{
		URL: request, Offset: 3, Size: 3, Total: 7,
		OffsetParameter: "page[start]", SizeParameter: "page[limit]",
	})
	// Each name and value is escaped exactly once: %5B, never %255B.
	want := "https://example.com/articles?filter%5Bname%5D=a+b&page%5Blimit%5D=3&page%5Bstart%5D=6&sort=-created#top"
	if got["next"] != want {
		t.Fatalf("next = %v, want %s", got["next"], want)
	}
}

func TestOffsetPageLinksRespectMaxOffset(t *testing.T) {
	t.Parallel()

	request, err := url.Parse("/articles")
	if err != nil {
		t.Fatal(err)
	}
	maxOffset := func(value int) *int { return &value }
	for _, test := range []struct {
		name      string
		offset    int
		total     int
		maxOffset int
		want      map[string]any
	}{
		{name: "max off the size grid caps last", offset: 0, total: 100, maxOffset: 9, want: map[string]any{
			"first": offsetURL(0, 2), "last": offsetURL(8, 2), "prev": nil, "next": offsetURL(2, 2),
		}},
		{name: "next allowed up to max", offset: 6, total: 100, maxOffset: 9, want: map[string]any{
			"first": offsetURL(0, 2), "last": offsetURL(8, 2), "prev": offsetURL(4, 2), "next": offsetURL(8, 2),
		}},
		{name: "next refused past max", offset: 8, total: 100, maxOffset: 9, want: map[string]any{
			"first": offsetURL(0, 2), "last": offsetURL(8, 2), "prev": offsetURL(6, 2), "next": nil,
		}},
		{name: "unaligned offset at max", offset: 9, total: 100, maxOffset: 9, want: map[string]any{
			"first": offsetURL(0, 2), "last": offsetURL(8, 2), "prev": offsetURL(8, 2), "next": nil,
		}},
		{name: "max above the total keeps the total's last", offset: 0, total: 5, maxOffset: 50, want: map[string]any{
			"first": offsetURL(0, 2), "last": offsetURL(4, 2), "prev": nil, "next": offsetURL(2, 2),
		}},
		{name: "max zero allows only the first page", offset: 0, total: 5, maxOffset: 0, want: map[string]any{
			"first": offsetURL(0, 2), "last": offsetURL(0, 2), "prev": nil, "next": nil,
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got := offsetLinksJSON(t, jsonapi.OffsetPage{
				URL: request, Offset: test.offset, Size: 2, Total: test.total, MaxOffset: maxOffset(test.maxOffset),
			})
			if fmt.Sprint(got) != fmt.Sprint(test.want) {
				t.Fatalf("links = %v, want %v", got, test.want)
			}
		})
	}
}

func TestOffsetPageLinksRejectMalformedQueryAsBadRequest(t *testing.T) {
	t.Parallel()

	links, err := jsonapi.OffsetPage{
		URL: &url.URL{Path: "/articles", RawQuery: "page%zz=1"}, Size: 2,
	}.Links()
	var queryErr *jsonapi.QueryError
	if !errors.As(err, &queryErr) || queryErr.Status != 400 || links != nil {
		t.Fatalf("Links() = %v, %v; want nil links and a 400 *QueryError", links, err)
	}
}

func TestOffsetPageLinksFormAValidCollectionDocument(t *testing.T) {
	t.Parallel()

	request, err := url.Parse("/articles")
	if err != nil {
		t.Fatal(err)
	}
	links, err := jsonapi.OffsetPage{URL: request, Offset: 2, Size: 2, Total: 3}.Links()
	if err != nil {
		t.Fatal(err)
	}
	document := jsonapi.Document{
		Data:  jsonapi.ResourceCollection(jsonapi.ResourceObject{Type: "articles", ID: "3"}),
		Links: links,
	}
	if _, err := jsonapi.Marshal(document); err != nil {
		t.Fatalf("Marshal(collection with offset links) error = %v", err)
	}
}

func TestOffsetPageLinksRejectInvalidInput(t *testing.T) {
	t.Parallel()

	request, err := url.Parse("/articles")
	if err != nil {
		t.Fatal(err)
	}
	negative, nine := -1, 9
	for _, test := range []struct {
		name string
		page jsonapi.OffsetPage
		want string
	}{
		{name: "nil URL", page: jsonapi.OffsetPage{Size: 2}, want: "offset page URL is required"},
		{name: "negative offset", page: jsonapi.OffsetPage{URL: request, Offset: -1, Size: 2},
			want: "offset page offset must not be negative"},
		{name: "zero size", page: jsonapi.OffsetPage{URL: request}, want: "offset page size must be positive"},
		{name: "negative total", page: jsonapi.OffsetPage{URL: request, Size: 2, Total: -1},
			want: "offset page total must not be negative"},
		{name: "overflow", page: jsonapi.OffsetPage{URL: request, Offset: math.MaxInt - 1, Size: 2},
			want: "offset page offset and size overflow"},
		{name: "same parameter names", page: jsonapi.OffsetPage{URL: request, Size: 2,
			OffsetParameter: "page[size]"}, want: "offset page parameters must differ"},
		{name: "negative max offset", page: jsonapi.OffsetPage{URL: request, Size: 2, MaxOffset: &negative},
			want: "offset page maximum offset must not be negative"},
		{name: "offset above max", page: jsonapi.OffsetPage{URL: request, Offset: 10, Size: 2, MaxOffset: &nine},
			want: "offset page offset exceeds the maximum offset"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			links, err := test.page.Links()
			if err == nil || err.Error() != test.want || links != nil {
				t.Fatalf("Links() = %v, %v; want nil links and %q", links, err, test.want)
			}
		})
	}
}

func TestOffsetPageLinksRequirePageFamilyParameters(t *testing.T) {
	t.Parallel()

	request, err := url.Parse("/articles")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"offset", "page", "page[]", "page[a][b]", "filter[offset]", "page[a", "[offset]"} {
		for _, page := range []jsonapi.OffsetPage{
			{URL: request, Size: 2, OffsetParameter: name},
			{URL: request, Size: 2, SizeParameter: name},
		} {
			links, err := page.Links()
			if err == nil || err.Error() != "offset page parameter must be a page family member" || links != nil {
				t.Fatalf("Links(parameter %q) = %v, %v; want a page family error", name, links, err)
			}
		}
	}
}

func ExampleOffsetPage() {
	request, _ := url.Parse("/articles?sort=-created&page[offset]=20&page[size]=10")
	links, err := jsonapi.OffsetPage{URL: request, Offset: 20, Size: 10, Total: 35}.Links()
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, name := range []string{"first", "prev", "next", "last"} {
		encoded, _ := json.Marshal(links[name])
		var href string
		_ = json.Unmarshal(encoded, &href)
		fmt.Println(name, href)
	}
	// Output:
	// first /articles?page%5Boffset%5D=0&page%5Bsize%5D=10&sort=-created
	// prev /articles?page%5Boffset%5D=10&page%5Bsize%5D=10&sort=-created
	// next /articles?page%5Boffset%5D=30&page%5Bsize%5D=10&sort=-created
	// last /articles?page%5Boffset%5D=30&page%5Bsize%5D=10&sort=-created
}
