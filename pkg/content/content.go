package content

import (
	"io/fs"
	"path/filepath"
	"strings"
	"unicode"
)

type Frontmatter struct {
	Title  string   `yaml:"title"`
	Date   string   `yaml:"date"`
	Tags   []string `yaml:"tags"`
	Topics []string `yaml:"topics"`
	Draft  bool     `yaml:"draft"`
	// Home controls whether the post is listed on the home page. Unset means
	// true for root content/ posts and false for site-page content/ posts.
	Home *bool `yaml:"home"`
}

type PostSummary struct {
	Title    string
	Slug     string
	Date     string
	DateTime string
	Tags     []string
	Topics   []string
	// Home is the resolved home-page listing flag (frontmatter home, with
	// root posts defaulting true and page posts defaulting false).
	Home bool
}

// ShowOnHome resolves the home-page listing flag for a post. Root posts are
// listed by default; posts under a site page's content/ are not, unless
// frontmatter explicitly sets home: true/false.
func (f Frontmatter) ShowOnHome(pagePost bool) bool {
	if f.Home != nil {
		return *f.Home
	}
	return !pagePost
}

// SlugifyTag maps a display tag ("My Tag") to its URL slug ("my-tag").
// The same function backs generated /tag/ URLs and the tagSlug template
// helper, so pills and pages can never disagree.
func SlugifyTag(tag string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(tag) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			prevDash = false
		case r == ' ' || r == '-' || r == '_':
			if !prevDash && b.Len() > 0 {
				b.WriteByte('-')
				prevDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

type ContentFile struct {
	Path        string
	Slug        string
	Frontmatter Frontmatter
}

func ListContentFiles(contentDir string) ([]ContentFile, error) {
	var files []ContentFile

	err := filepath.WalkDir(contentDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		if strings.HasSuffix(d.Name(), ".md") {
			rel, err := filepath.Rel(contentDir, path)
			if err != nil {
				return err
			}
			slug := filepath.ToSlash(strings.TrimSuffix(rel, ".md"))
			files = append(files, ContentFile{
				Path: path,
				Slug: slug,
			})
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return files, nil
}

func GetOutputPath(contentDir, contentPath, outputDir string) (string, error) {
	relPath, err := filepath.Rel(contentDir, contentPath)
	if err != nil {
		return "", err
	}

	trimmed := strings.TrimSuffix(relPath, ".md")
	outputFilePath := filepath.Join(outputDir, trimmed, "index.html")
	return outputFilePath, nil
}

// TitleFromSlug turns a slug or directory name ("field-notes", "hello_world")
// into a human title ("Field Notes", "Hello World").
func TitleFromSlug(slug string) string {
	words := strings.FieldsFunc(slug, func(r rune) bool {
		return r == '-' || r == '_' || r == ' '
	})
	for i, w := range words {
		runes := []rune(w)
		if len(runes) > 0 {
			runes[0] = unicode.ToUpper(runes[0])
			words[i] = string(runes)
		}
	}
	if len(words) == 0 {
		return "Untitled"
	}
	return strings.Join(words, " ")
}
