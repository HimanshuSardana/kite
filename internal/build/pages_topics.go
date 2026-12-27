package build

import (
	"sort"

	"github.com/HimanshuSardana/kite/pkg/content"
)

// TopicInfo is one page-scoped topic (e.g. fieldnotes/agentic-memory) and its
// posts, newest first.
type TopicInfo struct {
	Name  string
	Slug  string
	Posts []content.PostSummary
}

// CollectTopics groups a page's posts by frontmatter topics ("agentic memory"
// and "Agentic Memory" share the slug "agentic-memory"). Topics that slugify
// to nothing are skipped. Result sorted by display name; posts within each
// topic are sorted newest-first, matching the tag pages.
func CollectTopics(posts []content.PostSummary) []TopicInfo {
	bySlug := map[string]*TopicInfo{}
	for _, p := range posts {
		for _, topic := range p.Topics {
			slug := content.SlugifyTag(topic)
			if slug == "" {
				continue
			}
			t, ok := bySlug[slug]
			if !ok {
				t = &TopicInfo{Name: topic, Slug: slug}
				bySlug[slug] = t
			}
			t.Posts = append(t.Posts, p)
		}
	}

	topics := make([]TopicInfo, 0, len(bySlug))
	for _, t := range bySlug {
		sortPostSummaries(t.Posts)
		topics = append(topics, *t)
	}
	sort.Slice(topics, func(i, j int) bool {
		if topics[i].Name != topics[j].Name {
			return topics[i].Name < topics[j].Name
		}
		return topics[i].Slug < topics[j].Slug
	})
	return topics
}
