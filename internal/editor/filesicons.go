package editor

import (
	"embed"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// The icons of the files sidebar are Google's Material Icons (Apache-2.0, see
// icons/LICENSE.txt). They are filled shapes so Fyne can recolour them from the
// active theme: folders in the accent colour, files in the muted foreground.

//go:embed icons/*.svg
var iconFiles embed.FS

// fileIconKind names what an entry is, which decides its icon.
type fileIconKind int

const (
	iconFile fileIconKind = iota
	iconFolder
	iconCode
	iconText
	iconData
	iconTerminal
	iconImage
	iconTable
	iconBuild
)

// iconNames maps each kind to its SVG and the theme colour it is drawn in.
var iconNames = map[fileIconKind]struct {
	file  string
	color fyne.ThemeColorName
}{
	iconFile:     {"file", theme.ColorNamePlaceHolder},
	iconFolder:   {"folder", theme.ColorNamePrimary},
	iconCode:     {"code", theme.ColorNamePlaceHolder},
	iconText:     {"text", theme.ColorNamePlaceHolder},
	iconData:     {"data", theme.ColorNamePlaceHolder},
	iconTerminal: {"terminal", theme.ColorNamePlaceHolder},
	iconImage:    {"image", theme.ColorNamePlaceHolder},
	iconTable:    {"table", theme.ColorNamePlaceHolder},
	iconBuild:    {"build", theme.ColorNamePlaceHolder},
}

// iconResources caches the themed resource of each kind, so every row shares one
// and Fyne's SVG cache is hit instead of parsed again.
var iconResources = map[fileIconKind]fyne.Resource{}

// filesIconResource returns the themed resource for a kind of entry.
func filesIconResource(kind fileIconKind) fyne.Resource {
	if r, ok := iconResources[kind]; ok {
		return r
	}
	def, ok := iconNames[kind]
	if !ok {
		def = iconNames[iconFile]
	}
	data, err := iconFiles.ReadFile("icons/" + def.file + ".svg")
	if err != nil {
		return theme.FileIcon()
	}
	r := theme.NewColoredResource(fyne.NewStaticResource(def.file+".svg", data), def.color)
	iconResources[kind] = r
	return r
}

// filesIconKind decides which icon a tree node gets: a folder, or a file by its
// name and extension.
func filesIconKind(uid string) fileIconKind {
	path := filesNodePath(uid)
	if path == "" {
		return iconFile
	}
	if strings.HasPrefix(uid, filesDirNode) {
		return iconFolder
	}
	return fileIconForName(filepath.Base(path))
}

// fileIconForName classifies a file by its name, then by its extension.
func fileIconForName(name string) fileIconKind {
	lower := strings.ToLower(name)
	switch lower {
	case "makefile", "gnumakefile", "bsdmakefile", "dockerfile", "containerfile",
		"justfile", "rakefile", "gemfile", "procfile":
		return iconBuild
	case "license", "licence", "readme", "changelog", "changes", "authors", "notice", "todo":
		return iconText
	}
	if lower == "cmakelists.txt" || lower == ".editorconfig" || lower == ".gitignore" {
		return iconBuild
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".sh", ".bash", ".zsh", ".fish", ".ksh", ".ps1", ".bat", ".cmd":
		return iconTerminal
	case ".go", ".py", ".pyw", ".js", ".mjs", ".cjs", ".jsx", ".ts", ".tsx",
		".rs", ".c", ".h", ".cc", ".cpp", ".cxx", ".hh", ".hpp", ".m", ".mm",
		".java", ".kt", ".kts", ".scala", ".swift", ".cs", ".vb", ".fs",
		".rb", ".php", ".lua", ".pl", ".r", ".sql", ".dart", ".zig", ".nim",
		".clj", ".cljs", ".ex", ".exs", ".erl", ".hs", ".ml", ".asm", ".s",
		".html", ".htm", ".css", ".scss", ".sass", ".less", ".vue", ".svelte":
		return iconCode
	case ".json", ".jsonc", ".yaml", ".yml", ".toml", ".xml", ".ini", ".cfg",
		".conf", ".properties", ".plist", ".env", ".mod", ".sum", ".lock":
		return iconData
	case ".md", ".markdown", ".txt", ".rst", ".adoc", ".org", ".log", ".tex":
		return iconText
	case ".csv", ".tsv":
		return iconTable
	case ".png", ".jpg", ".jpeg", ".gif", ".bmp", ".webp", ".svg", ".ico",
		".tif", ".tiff", ".avif", ".heic":
		return iconImage
	case ".mk", ".cmake", ".gradle", ".bzl", ".bazel", ".dockerfile":
		return iconBuild
	}
	return iconFile
}

// filesNodePath is the path a tree node id stands for, or "".
func filesNodePath(uid string) string {
	switch {
	case strings.HasPrefix(uid, filesDirNode):
		return strings.TrimPrefix(uid, filesDirNode)
	case strings.HasPrefix(uid, filesFileNode):
		return strings.TrimPrefix(uid, filesFileNode)
	}
	return ""
}
