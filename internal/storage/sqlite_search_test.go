package storage

import (
	"testing"
	"time"
)

func testSearchStorage() *SQLiteStorage {
	return &SQLiteStorage{
		siteTypes: map[string]struct{}{
			"noticias": {},
			"news":     {},
		},
		platformDomains: map[string]struct{}{},
		scoringCfg: ScoringConfig{
			LanguageBoost:          3000,
			SecondaryLanguageBoost: 1500,
			SecondaryLanguage:      "en",
		},
	}
}

func TestNewsQueryIsInformationalFreshnessIntent(t *testing.T) {
	s := testSearchStorage()
	q := s.newSearchQuery("noticias uruguay")

	if q.intent != intentInformational {
		t.Fatalf("intent = %q, want %q", q.intent, intentInformational)
	}
	if !q.freshnessIntent {
		t.Fatal("freshnessIntent = false, want true")
	}
	if q.explicitDateIntent {
		t.Fatal("explicitDateIntent = true, want false")
	}
	if len(q.tokens) != 1 || q.tokens[0] != "uruguay" {
		t.Fatalf("tokens = %#v, want [uruguay]", q.tokens)
	}
}

func TestNewsQueryWithExplicitYearDoesNotForceRecencyPenalty(t *testing.T) {
	s := testSearchStorage()
	q := s.newSearchQuery("noticias uruguay 2023")

	if !q.explicitDateIntent {
		t.Fatal("explicitDateIntent = false, want true")
	}
	if got := scoreNewsRecency(time.Now().AddDate(-3, 0, 0), q.explicitDateIntent); got != 0 {
		t.Fatalf("scoreNewsRecency with explicit date = %v, want 0", got)
	}
}

func TestFreshNewsBeatsOldRecrawledNews(t *testing.T) {
	s := testSearchStorage()
	q := s.newSearchQuery("noticias uruguay")
	now := time.Now().UTC()

	fresh := searchCandidate{
		SearchResult: SearchResult{
			URL:        "https://example.com/2026/05/14/noticias-uruguay",
			Title:      "Noticias Uruguay",
			Domain:     "example.com",
			Language:   "es",
			CrawledAt:  now,
			SchemaType: "NewsArticle",
		},
		mode:            searchModeFTSExact,
		publishedAtTime: now.Add(-12 * time.Hour),
	}
	oldRecrawled := fresh
	oldRecrawled.URL = "https://example.com/2023/01/10/noticias-uruguay"
	oldRecrawled.publishedAtTime = now.AddDate(-2, 0, 0)
	oldRecrawled.CrawledAt = now

	freshScore, keep := s.scoreSearchCandidate(fresh, q, "")
	if !keep {
		t.Fatal("fresh candidate dropped")
	}
	oldScore, keep := s.scoreSearchCandidate(oldRecrawled, q, "")
	if !keep {
		t.Fatal("old candidate dropped")
	}
	if freshScore <= oldScore {
		t.Fatalf("freshScore = %v, oldScore = %v; want fresh > old", freshScore, oldScore)
	}
}
