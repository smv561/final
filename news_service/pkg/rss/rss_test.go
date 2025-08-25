package rss

import (
	"testing"
)

func TestParse(t *testing.T) {
	feed, err := Parse("https://www.f1news.ru/export/news.xml")
	if err != nil {
		t.Fatal(err)
	}
	if len(feed) == 0 {
		t.Fatal("данные не ракодированы")
	}
	t.Logf("получено %d новостей\n%+v", len(feed), feed)
}
