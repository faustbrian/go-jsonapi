package jsonapi

import (
	"encoding/json"
	"net/url"
	"reflect"
	"strconv"
	"testing"
	"unicode/utf8"
)

// FuzzUnmarshal drives untrusted core bytes through bounded decoding and checks
// that every accepted value can be encoded and decoded again; it is not an
// independent JSON:API compliance oracle.
func FuzzUnmarshal(f *testing.F) {
	seeds := [][]byte{
		[]byte(`{"data":null}`),
		[]byte(`{"data":[]}`),
		[]byte(`{"data":{"type":"articles","id":"1"}}`),
		[]byte(`{"data":{"type":"articles","id":null}}`),
		[]byte(`{"errors":[{"status":"400","title":"Bad request"}]}`),
		[]byte(`{"data":null,"data":[]}`),
		[]byte(`{"data":`),
		{'{', '"', 'm', 'e', 't', 'a', '"', ':', '{', '"', 'x', '"', ':', '"', 0xff, '"', '}', '}'},
	}
	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, payload []byte) {
		document, err := Unmarshal(payload)
		if err != nil {
			return
		}
		canonical, err := Marshal(document)
		if err != nil {
			t.Fatalf("accepted document cannot be marshaled: %v", err)
		}
		if _, err := Unmarshal(canonical); err != nil {
			t.Fatalf("canonical document cannot be decoded: %v", err)
		}
	})
}

// FuzzUnmarshalAtomic drives hostile Atomic bytes through bounded decoding and
// accepted-value round trips; it does not execute any mutation or transaction.
func FuzzUnmarshalAtomic(f *testing.F) {
	seeds := [][]byte{
		[]byte(`{"atomic:operations":[{"op":"remove","href":"/articles/1"}]}`),
		[]byte(`{"atomic:operations":[{"op":"remove","ref":{"type":"articles","id":null}}]}`),
		[]byte(`{"atomic:results":[{}]}`),
		[]byte(`{"errors":[{"status":"409"}]}`),
		[]byte(`{"data":null}`),
		[]byte(`{"atomic:operations":[{"op":"add"}]}`),
		{'{', '"', 'm', 'e', 't', 'a', '"', ':', '{', '"', 'x', '"', ':', '"', 0xff, '"', '}', '}'},
	}
	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, payload []byte) {
		document, err := UnmarshalAtomic(payload)
		if err != nil {
			return
		}
		canonical, err := MarshalAtomic(document)
		if err != nil {
			t.Fatalf("accepted Atomic document cannot be marshaled: %v", err)
		}
		if _, err := UnmarshalAtomic(canonical); err != nil {
			t.Fatalf("canonical Atomic document cannot be decoded: %v", err)
		}
	})
}

// FuzzParseQuery separates URL decoding from the JSON:API family parser and
// checks repeatability for accepted decoded values, not backend semantics.
func FuzzParseQuery(f *testing.F) {
	seeds := []string{
		"include=author.comments&fields%5Barticles%5D=title,body&sort=-createdAt",
		"page%5Bsize%5D=25&page%5Bafter%5D=opaque&filter%5Bstatus%5D=published",
		"include=%",
		"fields%5B%5D=title",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, rawQuery string) {
		values, err := url.ParseQuery(rawQuery)
		if err != nil {
			return
		}
		first, err := ParseQuery(values)
		if err != nil {
			return
		}
		second, err := ParseQuery(values)
		if err != nil {
			t.Fatalf("accepted query cannot be parsed again: %v", err)
		}
		if !reflect.DeepEqual(first, second) {
			t.Fatalf("query parsing is not deterministic: %#v != %#v", first, second)
		}
	})
}

// FuzzCursorPaginationQuery exercises decoded page input against a fixed
// positive maximum; no cursor authentication or storage ordering is provided.
func FuzzCursorPaginationQuery(f *testing.F) {
	pagination, err := NewCursorPagination(CursorPaginationConfig{
		DefaultSize: 20,
		MaxSize:     100,
		AllowRange:  true,
	})
	if err != nil {
		f.Fatal(err)
	}
	seeds := []string{
		"page%5Bsize%5D=25&page%5Bafter%5D=opaque",
		"page%5Bbefore%5D=older",
		"page%5Bafter%5D=a&page%5Bbefore%5D=b",
		"page%5Bsize%5D=-1",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, rawQuery string) {
		values, err := url.ParseQuery(rawQuery)
		if err != nil {
			return
		}
		query, err := ParseQuery(values)
		if err != nil {
			return
		}
		request, err := pagination.ParseQuery(query)
		if err != nil {
			return
		}
		if request.Size < 1 || request.Size > 100 {
			t.Fatalf("accepted page size is outside configured bounds: %d", request.Size)
		}
	})
}

// FuzzNegotiation checks canonical reacceptance for one fixed capability set,
// keeping header parsing separate from actually applying extension semantics.
func FuzzNegotiation(f *testing.F) {
	const extension = "https://example.com/extensions/version"
	const profile = "https://example.com/profiles/timestamps"
	negotiator, err := NewNegotiator([]string{extension}, []string{profile})
	if err != nil {
		f.Fatal(err)
	}
	seeds := []string{
		MediaTypeJSONAPI,
		MediaTypeJSONAPI + `;ext="` + extension + `"`,
		MediaTypeJSONAPI + `;profile="` + profile + `"`,
		"application/json, */*;q=0.5",
		MediaTypeJSONAPI + ";q=0, */*;q=1",
		"not a media type",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, header string) {
		if mediaType, err := negotiator.CheckContentType(header); err == nil {
			if _, err := negotiator.CheckContentType(mediaType.String()); err != nil {
				t.Fatalf("canonical accepted content type was rejected: %v", err)
			}
		}
		if selected, err := negotiator.NegotiateAccept(header); err == nil {
			if _, err := negotiator.CheckContentType(selected.ContentType); err != nil {
				t.Fatalf("negotiated content type was rejected: %v", err)
			}
		}
	})
}

// FuzzConstructedDocumentValidation checks acceptance repeatability on small
// string-valued constructed models; it is not a budget for arbitrary Go objects.
func FuzzConstructedDocumentValidation(f *testing.F) {
	f.Add("articles", "1", "title", "Hello")
	f.Add("@type", "", "bad/name", "\x00")

	f.Fuzz(func(t *testing.T, resourceType, id, field, value string) {
		document := Document{Data: ResourceData(ResourceObject{
			Type:       resourceType,
			ID:         id,
			Attributes: Attributes{field: value},
		})}
		first := document.Validate()
		second := document.Validate()
		if (first == nil) != (second == nil) {
			t.Fatalf("constructed validation is not deterministic: %v != %v", first, second)
		}
	})
}

// FuzzMemberRegistry exercises namespace/name admission and scoped member
// round trips using JSON-derived values, not trusted callback execution.
func FuzzMemberRegistry(f *testing.F) {
	f.Add("version", "id", `"1"`)
	f.Add("bad:name", "@value", `{}`)

	f.Fuzz(func(t *testing.T, namespace, suffix, rawValue string) {
		var value any
		if err := json.Unmarshal([]byte(rawValue), &value); err != nil {
			return
		}
		name := namespace + ":" + suffix
		codec, err := NewCodec(CodecOptions{Extensions: []ExtensionDefinition{{
			URI:       "https://example.com/extensions/fuzz",
			Namespace: namespace,
			Members: []MemberDefinition{{
				Scope: ResourceMemberScope,
				Name:  name,
			}},
		}}})
		if err != nil {
			return
		}
		document := Document{
			JSONAPI: &JSONAPI{Ext: []string{"https://example.com/extensions/fuzz"}},
			Data: ResourceData(ResourceObject{
				Type:              "articles",
				ID:                "1",
				AdditionalMembers: Members{name: value},
			}),
		}
		payload, err := codec.Marshal(document)
		if err != nil {
			return
		}
		if _, err := codec.Unmarshal(payload); err != nil {
			t.Fatalf("registered member did not round trip: %v", err)
		}
	})
}

// FuzzCursorMetadata checks alias, count, presence and cursor round trips with
// primitive values; it does not establish authenticity or a backend total.
func FuzzCursorMetadata(f *testing.F) {
	f.Add("page", int64(0), int64(1), true, "opaque")
	f.Add("customPage", int64(-1), int64(0), false, "")

	f.Fuzz(func(t *testing.T, member string, total, estimate int64, truncated bool, cursor string) {
		metadata := CursorPageMeta{
			RangeTruncated: &truncated,
			Total:          &total,
			EstimatedTotal: &CursorEstimatedTotal{BestGuess: &estimate},
		}
		meta, err := metadata.MetaAs(member)
		if err == nil {
			decoded, present, parseErr := ParseCursorPageMetaAs(meta, member)
			if parseErr != nil || !present || !reflect.DeepEqual(decoded, metadata) {
				t.Fatalf("page metadata did not round trip: %#v present=%v err=%v", decoded, present, parseErr)
			}
		}
		item, err := CursorItemMetaAs(member, cursor)
		if err != nil {
			return
		}
		decodedCursor, present, err := ParseCursorItemMetaAs(item, member)
		if err != nil || !present || decodedCursor != cursor {
			t.Fatalf("item cursor did not round trip: %q present=%v err=%v", decodedCursor, present, err)
		}
	})
}

// FuzzMarshalUnmarshalRoundTrip checks canonical bytes for accepted UTF-8
// constructed data; custom JSON methods and application side effects are absent.
func FuzzMarshalUnmarshalRoundTrip(f *testing.F) {
	f.Add("articles", "1", "Hello", "opaque")
	f.Add("invalid/type", "", "\x00", "")

	f.Fuzz(func(t *testing.T, resourceType, id, title, cursor string) {
		if !utf8.ValidString(resourceType) || !utf8.ValidString(id) ||
			!utf8.ValidString(title) || !utf8.ValidString(cursor) {
			return
		}
		document := Document{Data: ResourceData(ResourceObject{
			Type:       resourceType,
			ID:         id,
			Attributes: Attributes{"title": title},
			Meta:       CursorItemMeta(cursor),
		})}
		payload, err := Marshal(document)
		if err != nil {
			return
		}
		decoded, err := Unmarshal(payload)
		if err != nil {
			t.Fatalf("constructed document could not be decoded: %v", err)
		}
		canonical, err := Marshal(decoded)
		if err != nil {
			t.Fatalf("decoded document could not be marshaled: %v", err)
		}
		if !reflect.DeepEqual(payload, canonical) {
			t.Fatalf("round trip changed canonical bytes: %q != %q", payload, canonical)
		}
	})
}

// FuzzOffsetPageLinks drives untrusted request queries, page positions and
// an optional maximum offset through OffsetPage.Links. Accepted input must
// match an independent model of first, last, prev and next exactly, carry the
// page size, and keep every other query parameter unchanged.
func FuzzOffsetPageLinks(f *testing.F) {
	f.Add("sort=-created&page%5Boffset%5D=4", 4, 2, 5, -1)
	f.Add("page%zz=1", 0, 1, 0, -1)
	f.Add("", 0, 0, -1, 3)
	f.Add("a=1&a=2", 1<<62, 1<<62, 1, -1)
	f.Add("", 9, 2, 100, 9)
	f.Add("", 10, 2, 5, 50)

	f.Fuzz(func(t *testing.T, rawQuery string, offset, size, total, maxOffset int) {
		request := &url.URL{Path: "/articles", RawQuery: rawQuery}
		page := OffsetPage{URL: request, Offset: offset, Size: size, Total: total}
		// A negative fuzzed maximum means no bound; the error path for a
		// negative MaxOffset is covered by the table tests.
		if maxOffset >= 0 {
			page.MaxOffset = &maxOffset
		}
		links, err := page.Links()
		if err != nil {
			if links != nil {
				t.Fatalf("failed Links() returned %v", links)
			}
			return
		}
		original, _ := url.ParseQuery(rawQuery)
		original.Del(OffsetPageOffsetParameter)
		original.Del(OffsetPageSizeParameter)

		last := 0
		if total > 0 {
			last = (total - 1) / size * size
		}
		if maxOffset >= 0 && maxOffset/size*size < last {
			last = maxOffset / size * size
		}
		want := map[string]int{"first": 0, "last": last, "prev": -1, "next": -1}
		if offset > last {
			want["prev"] = last
		} else if offset > 0 {
			want["prev"] = max(offset-size, 0)
		}
		if offset+size < total && (maxOffset < 0 || offset+size <= maxOffset) {
			want["next"] = offset + size
		}
		if len(links) != 4 {
			t.Fatalf("Links() = %v, want four pagination links", links)
		}
		for name, wantOffset := range want {
			link := links[name]
			if wantOffset < 0 {
				if !link.null {
					t.Fatalf("%s = %q, want null", name, link.href)
				}
				continue
			}
			if link.null {
				t.Fatalf("%s is null, want offset %d", name, wantOffset)
			}
			target, parseErr := url.Parse(link.href)
			if parseErr != nil {
				t.Fatalf("%s href %q does not parse: %v", name, link.href, parseErr)
			}
			query := target.Query()
			if query.Get(OffsetPageOffsetParameter) != strconv.Itoa(wantOffset) ||
				query.Get(OffsetPageSizeParameter) != strconv.Itoa(size) {
				t.Fatalf("%s href %q, want offset %d and size %d", name, link.href, wantOffset, size)
			}
			query.Del(OffsetPageOffsetParameter)
			query.Del(OffsetPageSizeParameter)
			if !reflect.DeepEqual(query, original) {
				t.Fatalf("%s href %q changed other parameters %v", name, link.href, original)
			}
		}
	})
}
