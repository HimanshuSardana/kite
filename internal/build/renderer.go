package build

import (
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"time"

	"github.com/HimanshuSardana/kite/pkg/config"
	"github.com/HimanshuSardana/kite/pkg/content"
)

type Page struct {
	Title       string
	SiteTitle   string
	AuthorName  string
	Content     template.HTML
	TOC         []TOCItem
	Year        int
	ReadingTime int
	Date        string
	DateTime    string
	Tags        []string
	Topics      []string
	// Page and PageTitle are set for posts under a site page's content/
	// directory (e.g. "fieldnotes" and "Fieldnotes"); empty for root posts.
	Page      string
	PageTitle string
}

type HomePageData struct {
	SiteTitle    string
	AuthorName   string
	AuthorRole   string
	AuthorBio    string
	DefaultTheme string
	Year         int
	Posts        []content.PostSummary
}

func RenderPage(tmpl *template.Template, outputPath string, data any) error {
	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return fmt.Errorf("creating directories: %w", err)
	}

	outputFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("creating output file: %w", err)
	}
	defer outputFile.Close()

	if err := tmpl.Execute(outputFile, data); err != nil {
		return fmt.Errorf("executing template: %w", err)
	}

	return nil
}

func LoadTemplate(themePath, templateFile string) (*template.Template, error) {
	return LoadTemplateFile(filepath.Join(themePath, templateFile))
}

// LoadTemplateFile parses one Go html/template from an explicit path (theme
// templates and page index.html files share the same helpers).
func LoadTemplateFile(path string) (*template.Template, error) {
	tmpl, err := template.New(filepath.Base(path)).Funcs(template.FuncMap{
		"tagSlug": content.SlugifyTag,
	}).ParseFiles(path)
	if err != nil {
		return nil, fmt.Errorf("parsing template: %w", err)
	}
	return tmpl, nil
}

func RenderHomePage(themePath, outputDir, configPath string, summaries []content.PostSummary) error {
	sortPostSummaries(summaries)

	for i, p := range summaries {
		summaries[i].Date = displayPostDate(p.Date)
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	data := HomePageData{
		SiteTitle:    cfg.SiteTitle,
		AuthorName:   cfg.AuthorName,
		AuthorRole:   cfg.AuthorRole,
		AuthorBio:    cfg.AuthorBio,
		DefaultTheme: cfg.DefaultTheme,
		Year:         time.Now().Year(),
		Posts:        summaries,
	}

	tmpl, err := LoadTemplate(themePath, "home.html")
	if err != nil {
		return err
	}

	outPath := filepath.Join(outputDir, "index.html")
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return fmt.Errorf("creating output dir: %w", err)
	}
	f, err := os.Create(outPath)
	if err != nil {
		return fmt.Errorf("creating index.html: %w", err)
	}
	defer f.Close()

	if err := tmpl.Execute(f, data); err != nil {
		return fmt.Errorf("rendering home page: %w", err)
	}
	fmt.Println("Home page written to", outPath)

	return nil
}
