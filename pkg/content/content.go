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
}

type PostSummary struct {
	Title    string
	Slug     string
	Date     string
	DateTime string
	Tags     []string
	Topics   []string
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
