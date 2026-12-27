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
	"github.com/HimanshuSardana/kite/pkg/themes"
)

const (
	DefaultContentDir = "./content"
	DefaultOutputDir  = "./output"
	DefaultThemesDir  = "./themes"
	DefaultStaticDir  = "./static"
	DefaultConfigPath = "./config.yaml"
	DefaultThemeName  = "modern-light"
)

type BuildOptions struct {
	ThemeName     string
	ContentDir    string
	OutputDir     string
	ThemesDir     string
	StaticDir     string
	ConfigPath    string
	IncludeDrafts bool
}

func Build(opts BuildOptions) error {
	if opts.ThemeName == "" {
		opts.ThemeName = DefaultThemeName
	}
	if opts.ContentDir == "" {
		opts.ContentDir = DefaultContentDir
	}
	if opts.OutputDir == "" {
		opts.OutputDir = DefaultOutputDir
	}
	if opts.ThemesDir == "" {
		opts.ThemesDir = DefaultThemesDir
	}
	if opts.StaticDir == "" {
		opts.StaticDir = DefaultStaticDir
	}
	if opts.ConfigPath == "" {
		opts.ConfigPath = DefaultConfigPath
	}

	cfg, err := config.Load(opts.ConfigPath)
	if err != nil {
		log.Printf("Warning: Could not load config: %v", err)
	}

	siteURL := "https://your-site.com"
	ogTemplate := DefaultOGTemplate
	ogAuthor := ""
	ogSiteTitle := ""
	if cfg != nil {
		if cfg.SiteURL != "" {
			siteURL = cfg.SiteURL
		}
		if cfg.OGTemplate != "" {
			ogTemplate = cfg.OGTemplate
		}
		ogAuthor = cfg.AuthorName
		ogSiteTitle = cfg.SiteTitle
	}

	themePath := themes.GetThemePath(opts.ThemesDir, opts.ThemeName)

	if !themes.ThemeExists(opts.ThemesDir, opts.ThemeName) {
		return fmt.Errorf("loading theme %q: theme directory %q does not exist", opts.ThemeName, themePath)
	}

	files, err := content.ListContentFiles(opts.ContentDir)
	if err != nil {
		return fmt.Errorf("listing content files: %w", err)
	}

	summaries := make([]content.PostSummary, 0, len(files))
	skippedDrafts := 0

	for _, file := range files {
		start := time.Now()

		parsed, err := ParseMarkdown(file.Path)
		if err != nil {
			log.Printf("Error parsing %s: %v", file.Path, err)
			continue
		}

		if parsed.Frontmatter.Draft && !opts.IncludeDrafts {
			skippedDrafts++
			// Remove previously built output so drafts never leak
			// into production from an earlier --drafts build.
			if outputPath, err := content.GetOutputPath(opts.ContentDir, file.Path, opts.OutputDir); err == nil {
				os.RemoveAll(outputPath)
				os.Remove(filepath.Dir(outputPath)) // best-effort: drops the dir if now empty
			}
			continue
		}

		rawDate := parsed.Frontmatter.Date
		dateTime := ""
		if t := parsePostDate(rawDate); !t.IsZero() {
			dateTime = t.Format(time.RFC3339)
		}
		summaries = append(summaries, content.PostSummary{
			Title:    parsed.Frontmatter.Title,
			Slug:     file.Slug,
			Date:     rawDate,
			DateTime: dateTime,
			Tags:     parsed.Frontmatter.Tags,
			Topics:   parsed.Frontmatter.Topics,
			Home:     parsed.Frontmatter.ShowOnHome(false),
		})

		outputPath, err := content.GetOutputPath(opts.ContentDir, file.Path, opts.OutputDir)
		if err != nil {
			log.Printf("Error computing output path: %v", err)
			continue
		}

		tmpl, err := LoadTemplate(themePath, "layout.html")
		if err != nil {
			return fmt.Errorf("loading theme %q: %w", opts.ThemeName, err)
		}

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
		}
		if cfg != nil {
			page.SiteTitle = cfg.SiteTitle
			page.AuthorName = cfg.AuthorName
		}

		if err := RenderPage(tmpl, outputPath, page); err != nil {
			log.Printf("Error rendering page: %v", err)
		}

		elapsed := time.Since(start).Milliseconds()
		fmt.Printf("Compiling %s (%dms)\n", parsed.Frontmatter.Title, elapsed)
	}

	fmt.Println("All files processed!")
	if skippedDrafts > 0 {
		fmt.Printf("Skipped %d draft(s) (build with --drafts to include)\n", skippedDrafts)
	}

	pageSummaries, pageNames, topicPaths, err := renderPages(opts, themePath, cfg)
	if err != nil {
		log.Printf("Error rendering pages: %v", err)
	}
	if len(pageNames) > 0 {
		fmt.Printf("Pages rendered: %d\n", len(pageNames))
	}
	summaries = append(summaries, pageSummaries...)

	// The home page only lists posts whose resolved home flag is true.
	// Everything else (feeds, tags, sitemap, OG cards) still includes all posts.
	homeSummaries := make([]content.PostSummary, 0, len(summaries))
	for _, p := range summaries {
		if p.Home {
			homeSummaries = append(homeSummaries, p)
		}
	}

	// Cards are built before RenderHomePage rewrites summary dates in place.
	if n, err := GenerateOGImages(opts.OutputDir, ogTemplate, siteURL, ogAuthor, ogSiteTitle, summaries); err != nil {
		log.Printf("Error generating OG images: %v", err)
	} else if n > 0 {
		fmt.Printf("Generated %d OG image(s)\n", n)
	}

	// Collect before RenderHomePage: it reformats summary dates in place.
	tags := CollectTags(summaries)

	if err := RenderHomePage(themePath, opts.OutputDir, opts.ConfigPath, homeSummaries); err != nil {
		log.Printf("Error rendering home page: %v", err)
	}

	if err := RenderTagPages(themePath, opts.OutputDir, tags); err != nil {
		log.Printf("Error rendering tag pages: %v", err)
	}

	if n, err := InjectCodeCopy(opts.OutputDir); err != nil {
		log.Printf("Error injecting code copy buttons: %v", err)
	} else if n > 0 {
		fmt.Printf("Code copy buttons added to %d pages\n", n)
	}

	if err := GenerateRSS(opts.OutputDir, opts.ConfigPath, siteURL, summaries); err != nil {
		log.Printf("Error generating RSS feed: %v", err)
	}

	sitemapPages := append(append([]string(nil), pageNames...), topicPaths...)
	if err := GenerateSitemapWithPages(opts.OutputDir, siteURL, summaries, tagSlugs(tags), sitemapPages); err != nil {
		log.Printf("Error generating sitemap: %v", err)
	}

	feedTitle := "RSS"
	if cfg != nil && cfg.SiteTitle != "" {
		feedTitle = cfg.SiteTitle
	}
	if n, err := InjectFeedDiscovery(opts.OutputDir, siteURL, feedTitle); err != nil {
		log.Printf("Error injecting feed discovery links: %v", err)
	} else if n > 0 {
		fmt.Printf("Feed discovery link added to %d pages\n", n)
	}

	if n, err := InjectOGMeta(opts.OutputDir, siteURL, summaries); err != nil {
		log.Printf("Error injecting OG meta tags: %v", err)
	} else if n > 0 {
		fmt.Printf("OG meta tags added to %d pages\n", n)
	}

	if n, err := CopyStatic(opts.StaticDir, opts.OutputDir); err != nil {
		log.Printf("Error copying static files: %v", err)
	} else if n > 0 {
		fmt.Printf("Copied %d static files\n", n)
	}

	CopyThemeAssets(themePath, opts.OutputDir)
	return nil
}

func ListThemes(themesDir string) ([]string, error) {
	if themesDir == "" {
		themesDir = DefaultThemesDir
	}

	themeList, err := themes.List(themesDir)
	if err != nil {
		return nil, fmt.Errorf("listing themes: %w", err)
	}

	result := make([]string, len(themeList))
	for i, t := range themeList {
		result[i] = t.Name
	}
	return result, nil
}

func ShowHelpMessage() {
	fmt.Print(`
Kite — A lightweight static site generator

USAGE:
  kite <command> [options]

COMMANDS:
  build         Build the static site into the output directory
  serve         Start a local development server with live reload
  list-themes   List all available themes
  new           Create a new post with frontmatter
  new-page      Create a new page directory with index.html and content/
  check         Check built site for broken internal links
  version       Show the kite version
  update        Update kite to the latest GitHub release

OPTIONS:
  -h, --help    Show this help message
  -v, --version Show the kite version

EXAMPLES:
  kite build
  kite serve
  kite serve --port 8080
  kite list-themes
  kite version
  kite update

DESCRIPTION:
  Kite converts your content into a static website using themes and templates.
  Use 'build' for production output and 'serve' for local development.
`)
}
