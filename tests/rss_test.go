package tests

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/john22n/gator/internal/rssfeed"
)

func TestFetchFeed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.UserAgent() != "gator" {
			t.Errorf("got User-Agent %q, want gator", r.UserAgent())
		}
		io.WriteString(w, `<rss><channel><title>News</title>
			<item><title>Go &amp;amp; SQL</title><link>https://example.org/first</link></item>
			<item><title>Second</title><description><![CDATA[Today&#39;s news]]></description></item>
		</channel></rss>`)
	}))
	defer server.Close()

	feed, err := rssfeed.FetchFeed(t.Context(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	items := feed.Channel.Item
	if len(items) != 2 {
		t.Fatalf("got %d items, want 2", len(items))
	}
	if items[0].Title != "Go & SQL" || items[0].Link != "https://example.org/first" {
		t.Errorf("unexpected first post: %+v", items[0])
	}
	if items[1].Description != "Today's news" {
		t.Errorf("unexpected description: %q", items[1].Description)
	}
}

func TestFetchFeedRejectsTruncatedXML(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `<rss><channel><item><title>Incomplete`)
	}))
	defer server.Close()

	if _, err := rssfeed.FetchFeed(t.Context(), server.URL); err == nil {
		t.Error("accepted an incomplete feed")
	}
}
