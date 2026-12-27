package build

import (
	"fmt"
	"html/template"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/HimanshuSardana/kite/pkg/config"
	"github.com/HimanshuSardana/kite/pkg/content"
)

// PageIndexData is handed to a site page's index.html template
// (e.g. fieldnotes/index.html). Posts are only the posts stored in that
// page's content/ directory, newest first, with slugs prefixed by the page
// name ("fieldnotes/my-note") so links like href="/{{ .Slug }}/" work from
// anywhere.
//
// The same template renders page-scoped topic pages at
// /<page>/topic/<topic-slug>/: Topic is the display name there, TopicSlug its
// URL slug, and Posts is narrowed to that topic's posts (still newest first).
type PageIndexData struct {
	Name       string
	Title      string
	Topic      string
	TopicSlug  string
	Topics     []TopicInfo
	SiteTitle  string
	AuthorName string
	AuthorRole string
	AuthorBio  string
	Year       int
	Posts      []content.PostSummary
}

// renderPages builds every page directory found at the project root:
// posts under <page>/content/ are rendered with the theme's layout.html into
// output/<page>/<slug>/, <page>/index.html is rendered with a post list into
// output/<page>/index.html, and each page-scoped topic gets
// output/<page>/topic/<slug>/index.html. It returns the page posts (for the
// home page, feeds, tags, sitemap and OG cards), page names and topic paths.
func renderPages(opts BuildOptions, themePath string, cfg *config.Config) ([]content.PostSummary, []string, []string, error) {
	root := filepath.Dir(opts.ContentDir)
	pages, err := content.ListPages(root)
	if err != nil {
		return nil, nil, nil, err
	}
	if len(pages) == 0 {
		return nil, nil, nil, nil
	}

	layoutTmpl, err := LoadTemplate(themePath, "layout.html")
	if err != nil {
		return nil, nil, nil, fmt.Errorf("loading theme %q: %w", opts.ThemeName, err)
	}

	var summaries []content.PostSummary
	var pageNames []string
	var topicPaths []string

	for _, pg := range pages {
		posts, err := renderPagePosts(opts, pg, layoutTmpl, cfg)
		if err != nil {
			return summaries, pageNames, topicPaths, fmt.Errorf("page %s: %w", pg.Name, err)
		}
		summaries = append(summaries, posts...)
		pageNames = append(pageNames, pg.Name)

		paths, err := renderPageIndex(opts, pg, cfg, posts)
		if err != nil {
			return summaries, pageNames, topicPaths, fmt.Errorf("page %s: %w", pg.Name, err)
		}
		topicPaths = append(topicPaths, paths...)
	}

	return summaries, pageNames, topicPaths, nil
}

func renderPagePosts(opts BuildOptions, pg content.SitePage, layoutTmpl *template.Template, cfg *config.Config) ([]content.PostSummary, error) {
	files, err := content.ListContentFiles(pg.ContentDir)
	if err != nil {
		return nil, fmt.Errorf("listing content: %w", err)
	}

	var summaries []content.PostSummary
	skippedDrafts := 0

	for _, file := range files {
		start := time.Now()

		parsed, err := ParseMarkdown(file.Path)
		if err != nil {
			log.Printf("Error parsing %s: %v", file.Path, err)
			continue
		}

		relSlug := filepath.ToSlash(file.Slug)
		slug := pg.Name + "/" + relSlug

		if parsed.Frontmatter.Draft && !opts.IncludeDrafts {
			skippedDrafts++
			// Remove previously built output so drafts never leak from a
			// previous --drafts build.
			os.RemoveAll(filepath.Join(opts.OutputDir, pg.Name, filepath.FromSlash(relSlug)))
			continue
		}

		rawDate := parsed.Frontmatter.Date
		dateTime := ""
		if t := parsePostDate(rawDate); !t.IsZero() {
			dateTime = t.Format(time.RFC3339)
		}
		summaries = append(summaries, content.PostSummary{
			Title:    parsed.Frontmatter.Title,
			Slug:     slug,
			Date:     rawDate,
			DateTime: dateTime,
			Tags:     parsed.Frontmatter.Tags,
			Topics:   parsed.Frontmatter.Topics,
			Home:     parsed.Frontmatter.ShowOnHome(true),
		})

		outputPath := filepath.Join(opts.OutputDir, pg.Name, filepath.FromSlash(relSlug), "index.html")
		page := Page{
			Title:       parsed.Frontmatter.Title,
			Content:     template.HTML(parsed.Content),
			TOC:         parsed.TOC,
			Year:        time.Now().Year(),
			ReadingTime: parsed.ReadingTime,
			Date:        rawDate,
			DateTime:    dateTime,
			Tags:        parsed.Frontmatter.Tags,
			Topics:      parsed.Frontmatter.Topics,
			Page:        pg.Name,
			PageTitle:   content.TitleFromSlug(pg.Name),
		}
		if cfg != nil {
			page.SiteTitle = cfg.SiteTitle
			page.AuthorName = cfg.AuthorName
		}
		if err := RenderPage(layoutTmpl, outputPath, page); err != nil {
			log.Printf("Error rendering page: %v", err)
			continue
		}

		elapsed := time.Since(start).Milliseconds()
		fmt.Printf("Compiling %s (%dms)\n", parsed.Frontmatter.Title, elapsed)
	}

	if skippedDrafts > 0 {
		fmt.Printf("Skipped %d draft(s) in %s (build with --drafts to include)\n", skippedDrafts, pg.Name)
	}
	return summaries, nil
}

func renderPageIndex(opts BuildOptions, pg content.SitePage, cfg *config.Config, posts []content.PostSummary) ([]string, error) {
	tmpl, err := LoadTemplateFile(filepath.Join(pg.Dir, "index.html"))
	if err != nil {
		return nil, err
	}

	topics := CollectTopics(posts)

	indexData := pageIndexData(pg, cfg, topics, formatPostSummaries(posts))
	outPath := filepath.Join(opts.OutputDir, pg.Name, "index.html")
	if err := RenderPage(tmpl, outPath, indexData); err != nil {
		return nil, err
	}
	fmt.Println("Page written to", outPath)

	var topicPaths []string
	for _, topic := range topics {
		data := pageIndexData(pg, cfg, topics, formatPostSummaries(topic.Posts))
		data.Topic = topic.Name
		data.TopicSlug = topic.Slug

		relPath := filepath.ToSlash(filepath.Join(pg.Name, "topic", topic.Slug))
		topicOut := filepath.Join(opts.OutputDir, pg.Name, "topic", topic.Slug, "index.html")
		if err := RenderPage(tmpl, topicOut, data); err != nil {
			return topicPaths, fmt.Errorf("rendering topic %q: %w", topic.Name, err)
		}
		topicPaths = append(topicPaths, relPath)
		fmt.Println("Topic page written to", topicOut)
	}

	return topicPaths, nil
}

func pageIndexData(pg content.SitePage, cfg *config.Config, topics []TopicInfo, posts []content.PostSummary) PageIndexData {
	data := PageIndexData{
		Name:   pg.Name,
		Title:  content.TitleFromSlug(pg.Name),
		Topics: formatTopics(topics),
		Year:   time.Now().Year(),
		Posts:  posts,
	}
	if cfg != nil {
		data.SiteTitle = cfg.SiteTitle
		data.AuthorName = cfg.AuthorName
		data.AuthorRole = cfg.AuthorRole
		data.AuthorBio = cfg.AuthorBio
	}
	return data
}

// formatPostSummaries returns a sorted copy with dates formatted like the
// home page (relative while fresh), leaving the caller's raw summaries intact
// for feeds, sitemap and OG cards.
func formatPostSummaries(posts []content.PostSummary) []content.PostSummary {
	list := append([]content.PostSummary(nil), posts...)
	sortPostSummaries(list)
	for i := range list {
		list[i].Date = displayPostDate(list[i].Date)
	}
	return list
}

// formatTopics copies topics with their posts sorted and formatted the same
// way, so templates can use len .Posts and .Date without mutating build data.
func formatTopics(topics []TopicInfo) []TopicInfo {
	out := make([]TopicInfo, len(topics))
	for i, t := range topics {
		out[i] = TopicInfo{Name: t.Name, Slug: t.Slug, Posts: formatPostSummaries(t.Posts)}
	}
	return out
}
