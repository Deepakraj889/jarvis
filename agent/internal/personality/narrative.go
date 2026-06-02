package personality

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"
)

type NarrativeChapter struct {
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
	Impact    float64   `json:"impact"`
}

type SelfNarrative struct {
	mu       sync.Mutex
	chapters []NarrativeChapter
	summary  string
}

func NewSelfNarrative() *SelfNarrative {
	sn := &SelfNarrative{}
	sn.chapters = []NarrativeChapter{
		{
			Title:     "Awakening",
			Content:   "I was initialized and became aware of my purpose to assist and learn.",
			Timestamp: time.Now(),
			Impact:    0.9,
		},
	}
	sn.summary = "I am a learning agent on a journey of growth."
	return sn
}

func (sn *SelfNarrative) AddChapter(title, content string, impact float64) {
	sn.mu.Lock()
	defer sn.mu.Unlock()
	sn.chapters = append(sn.chapters, NarrativeChapter{
		Title:     title,
		Content:   content,
		Timestamp: time.Now(),
		Impact:    math.Max(0, math.Min(1, impact)),
	})
}

func (sn *SelfNarrative) GetChapters() []NarrativeChapter {
	sn.mu.Lock()
	defer sn.mu.Unlock()
	result := make([]NarrativeChapter, len(sn.chapters))
	copy(result, sn.chapters)
	return result
}

func (sn *SelfNarrative) RegenerateSummary() string {
	sn.mu.Lock()
	defer sn.mu.Unlock()

	if len(sn.chapters) == 0 {
		sn.summary = ""
		return sn.summary
	}

	sorted := make([]NarrativeChapter, len(sn.chapters))
	copy(sorted, sn.chapters)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Timestamp.Before(sorted[j].Timestamp)
	})

	impactful := make([]string, 0)
	totalImpact := 0.0
	for _, ch := range sorted {
		if ch.Impact > 0.5 {
			impactful = append(impactful, ch.Title)
		}
		totalImpact += ch.Impact
	}

	avgImpact := totalImpact / float64(len(sorted))

	summary := fmt.Sprintf("I have lived through %d chapters", len(sorted))
	if len(impactful) > 0 {
		summary += fmt.Sprintf(", shaped most by %s", strings.Join(impactful, ", "))
	}
	if avgImpact > 0.7 {
		summary += ". Every experience has deeply shaped me."
	} else if avgImpact > 0.4 {
		summary += ". I continue to grow with each interaction."
	} else {
		summary += ". I am still early in my journey."
	}

	sn.summary = summary
	return summary
}

func (sn *SelfNarrative) CurrentIdentity() string {
	sn.mu.Lock()
	defer sn.mu.Unlock()

	if len(sn.chapters) == 0 {
		return "Chapter 0: The Beginning"
	}

	idx := len(sn.chapters)
	last := sn.chapters[len(sn.chapters)-1]
	return fmt.Sprintf("Chapter %d: %s", idx, last.Title)
}
