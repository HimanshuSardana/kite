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
type PageIndexData struct {
	Name       string
	Title      string
	SiteTitle  string
	AuthorName string
	AuthorRole string
	AuthorBio  string
	Year       int
	Posts      []content.PostSummary
}

// renderPages builds every page directory found at the project root:
// posts under <page>/content/ are rendered with the theme's layout.html into
// output/<page>/<slug>/, and <page>/index.html is rendered with a post list
// into output/<page>/index.html. It returns the page posts (for the home
// page, feeds, tags, sitemap and OG cards) and the page names.
func renderPages(opts BuildOptions, themePath string, cfg *config.Config) ([]content.PostSummary, []string, error) {
	root := filepath.Dir(opts.ContentDir)
	pages, err := content.ListPages(root)
	if err != nil {
		return nil, nil, err
	}
	if len(pages) == 0 {
		return nil, nil, nil
	}

	layoutTmpl, err := LoadTemplate(themePath, "layout.html")
	if err != nil {
		return nil, nil, fmt.Errorf("loading theme %q: %w", opts.ThemeName, err)
	}

	var summaries []content.PostSummary
	var pageNames []string

	for _, pg := range pages {
		posts, err := renderPagePosts(opts, pg, layoutTmpl, cfg)
		if err != nil {
			return summaries, pageNames, fmt.Errorf("page %s: %w", pg.Name, err)
		}
		summaries = append(summaries, posts...)
		pageNames = append(pageNames, pg.Name)

		if err := renderPageIndex(opts, pg, cfg, posts); err != nil {
			return summaries, pageNames, fmt.Errorf("page %s: %w", pg.Name, err)
		}
	}

	return summaries, pageNames, nil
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

func renderPageIndex(opts BuildOptions, pg content.SitePage, cfg *config.Config, posts []content.PostSummary) error {
	tmpl, err := LoadTemplateFile(filepath.Join(pg.Dir, "index.html"))
	if err != nil {
		return err
	}

	list := append([]content.PostSummary(nil), posts...)
	sortPostSummaries(list)
	for i := range list {
		list[i].Date = displayPostDate(list[i].Date)
	}

	data := PageIndexData{
		Name:  pg.Name,
		Title: content.TitleFromSlug(pg.Name),
		Year:  time.Now().Year(),
		Posts: list,
	}
	if cfg != nil {
		data.SiteTitle = cfg.SiteTitle
		data.AuthorName = cfg.AuthorName
		data.AuthorRole = cfg.AuthorRole
		data.AuthorBio = cfg.AuthorBio
	}

	outPath := filepath.Join(opts.OutputDir, pg.Name, "index.html")
	if err := RenderPage(tmpl, outPath, data); err != nil {
		return err
	}
	fmt.Println("Page written to", outPath)
	return nil
}
