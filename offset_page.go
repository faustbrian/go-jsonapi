package jsonapi

import (
	"errors"
	"math"
	"net/url"
	"strconv"
)

// Default page family members for offset pagination. Base JSON:API reserves
// the page family but leaves its members to the server.
const (
	OffsetPageOffsetParameter = "page[offset]"
	OffsetPageSizeParameter   = "page[size]"
)

// OffsetPage describes one offset-paginated collection response for building
// its first, last, prev and next links. It reads no storage; Total is the
// application's count of all matching resources.
type OffsetPage struct {
	// URL is the request URL the links are derived from. It is not modified;
	// query parameters other than the two page members are preserved.
	URL *url.URL
	// Offset is the zero-based index of the first resource on this page.
	Offset int
	// Size is the positive page size used for this response.
	Size int
	// Total counts every matching resource and must not be negative.
	Total int
	// MaxOffset, when non-nil, is the largest offset the server accepts, such
	// as the MaxOffset of an offset pagination schema. Links never point past
	// it. nil leaves offsets unbounded.
	MaxOffset *int
	// OffsetParameter names the offset member; empty uses page[offset]. It
	// must be a page family member such as page[start].
	OffsetParameter string
	// SizeParameter names the size member; empty uses page[size]. It must be
	// a page family member such as page[limit].
	SizeParameter string
}

// Links returns the JSON:API pagination links for the page. All four keys
// are always present; JSON:API 1.1 Pagination lets an unavailable link be
// null, so clients need no existence check.
//
//   - first points at offset zero.
//   - last points at the final page on the zero-based grid of Size, that is
//     the largest multiple of Size below Total, or zero when Total is zero.
//     With MaxOffset it is capped at the largest multiple of Size not above
//     MaxOffset. The grid starts at zero even when Offset does not, so last
//     can overlap the current page.
//   - prev is null at offset zero. Otherwise it steps back by Size, clamped
//     to zero, so at an unaligned offset smaller than Size it overlaps the
//     current page. When Offset is past last, prev points at last.
//   - next is null once Offset+Size reaches Total, or when MaxOffset would
//     refuse Offset+Size.
//
// A nil URL, a negative Offset, Total or MaxOffset, a nonpositive Size,
// Offset above MaxOffset, Offset+Size overflowing int, or a parameter name
// that is not a distinct page family member return an error and nil Links.
// A malformed URL query returns a *QueryError with status 400, because the
// query is the client's request. Query keys are emitted in url.Values.Encode
// order, so the brackets are percent-encoded once.
func (page OffsetPage) Links() (Links, error) {
	if page.URL == nil {
		return nil, errors.New("offset page URL is required")
	}
	if page.Offset < 0 {
		return nil, errors.New("offset page offset must not be negative")
	}
	if page.Size < 1 {
		return nil, errors.New("offset page size must be positive")
	}
	if page.Total < 0 {
		return nil, errors.New("offset page total must not be negative")
	}
	if page.MaxOffset != nil {
		if *page.MaxOffset < 0 {
			return nil, errors.New("offset page maximum offset must not be negative")
		}
		if page.Offset > *page.MaxOffset {
			return nil, errors.New("offset page offset exceeds the maximum offset")
		}
	}
	if page.Offset > math.MaxInt-page.Size {
		return nil, errors.New("offset page offset and size overflow")
	}
	offsetParameter, err := offsetPageParameter(page.OffsetParameter, OffsetPageOffsetParameter)
	if err != nil {
		return nil, err
	}
	sizeParameter, err := offsetPageParameter(page.SizeParameter, OffsetPageSizeParameter)
	if err != nil {
		return nil, err
	}
	if offsetParameter == sizeParameter {
		return nil, errors.New("offset page parameters must differ")
	}
	query, err := url.ParseQuery(page.URL.RawQuery)
	if err != nil {
		return nil, &QueryError{
			Status:  400,
			Code:    "invalid-query",
			Message: "request query is malformed",
		}
	}

	link := func(offset int) Link {
		query.Set(offsetParameter, strconv.Itoa(offset))
		query.Set(sizeParameter, strconv.Itoa(page.Size))
		target := *page.URL
		target.RawQuery = query.Encode()
		return URI(target.String())
	}
	last := 0
	if page.Total > 0 {
		last = (page.Total - 1) / page.Size * page.Size
	}
	if page.MaxOffset != nil {
		last = min(last, *page.MaxOffset/page.Size*page.Size)
	}
	links := Links{
		"first": link(0),
		"last":  link(last),
		"prev":  NullLink(),
		"next":  NullLink(),
	}
	switch {
	case page.Offset > last:
		links["prev"] = link(last)
	case page.Offset > 0:
		links["prev"] = link(max(page.Offset-page.Size, 0))
	}
	next := page.Offset + page.Size
	if next < page.Total && (page.MaxOffset == nil || next <= *page.MaxOffset) {
		links["next"] = link(next)
	}
	return links, nil
}

// offsetPageParameter returns name, or fallback when name is empty, after
// checking that it is one member of the page family, such as page[offset].
func offsetPageParameter(name, fallback string) (string, error) {
	if name == "" {
		return fallback, nil
	}
	base, selectors, ok := parseFamilyName(name)
	if !ok || base != "page" || len(selectors) != 1 || selectors[0] == "" {
		return "", errors.New("offset page parameter must be a page family member")
	}
	return name, nil
}
