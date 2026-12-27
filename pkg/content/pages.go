package content

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// SitePage is a self-contained page directory at the project root:
//
//	fieldnotes/
//	  index.html   Go html/template rendered to /fieldnotes/index.html
//	  content/     Markdown posts rendered under /fieldnotes/<slug>/
//
// Pages are discovered by the presence of both index.html and content/.
type SitePage struct {
	Name       string // directory name / URL segment
	Dir        string // absolute or root-relative page directory
	ContentDir string // Dir/content
}

// reservedPageDirs are project directories that happen to contain content
// or HTML but are never site pages.
var reservedPageDirs = map[string]bool{
	"content": true,
	"output":  true,
	"themes":  true,
	"static":  true,
	".git":    true,
}

// ListPages finds site pages directly under rootDir. A directory counts only
// when it has an index.html file and a content/ directory, so unrelated
// folders (themes, static, nested sub-projects) are ignored.
func ListPages(rootDir string) ([]SitePage, error) {
	entries, err := os.ReadDir(rootDir)
	if err != nil {
		return nil, err
	}

	var pages []SitePage
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasPrefix(name, ".") || reservedPageDirs[name] {
			continue
		}
		dir := filepath.Join(rootDir, name)
		indexPath := filepath.Join(dir, "index.html")
		contentDir := filepath.Join(dir, "content")

		info, err := os.Stat(indexPath)
		if err != nil || info.IsDir() {
			continue
		}
		info, err = os.Stat(contentDir)
		if err != nil || !info.IsDir() {
			continue
		}

		pages = append(pages, SitePage{Name: name, Dir: dir, ContentDir: contentDir})
	}

	sort.Slice(pages, func(i, j int) bool { return pages[i].Name < pages[j].Name })
	return pages, nil
}
