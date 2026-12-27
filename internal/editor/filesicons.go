package editor

import (
	"embed"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// The icons of the files sidebar are Google's Material Icons (Apache-2.0) for the
// categories, Simple Icons (CC0-1.0) and Material Design Icons (Pictogrammers
// Free License) for the languages and tools - see icons/NOTICE.md. Every entry,
// folder included, is drawn in the same theme colour, so the tree stays
// monochrome and follows the active theme.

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
	iconGo
	iconPython
	iconJS
	iconTS
	iconRust
	iconC
	iconCPP
	iconCSharp
	iconJava
	iconRuby
	iconPHP
	iconSwift
	iconKotlin
	iconLua
	iconDart
	iconHTML
	iconCSS
	iconSass
	iconVue
	iconSvelte
	iconHaskell
	iconZig
	iconScala
	iconMarkdown
	iconDocker
	iconShell
)

// iconNames maps each kind to the SVG it is drawn with.
var iconNames = map[fileIconKind]string{
	iconFile:     "file",
	iconFolder:   "folder",
	iconCode:     "code",
	iconText:     "text",
	iconData:     "data",
	iconTerminal: "terminal",
	iconImage:    "image",
	iconTable:    "table",
	iconBuild:    "build",
	iconGo:       "go",
	iconPython:   "python",
	iconJS:       "javascript",
	iconTS:       "typescript",
	iconRust:     "rust",
	iconC:        "c",
	iconCPP:      "cpp",
	iconCSharp:   "csharp",
	iconJava:     "java",
	iconRuby:     "ruby",
	iconPHP:      "php",
	iconSwift:    "swift",
	iconKotlin:   "kotlin",
	iconLua:      "lua",
	iconDart:     "dart",
	iconHTML:     "html",
	iconCSS:      "css",
	iconSass:     "sass",
	iconVue:      "vue",
	iconSvelte:   "svelte",
	iconHaskell:  "haskell",
	iconZig:      "zig",
	iconScala:    "scala",
	iconMarkdown: "markdown",
	iconDocker:   "docker",
	iconShell:    "shell",
}

// allIconKinds is every kind, in declaration order, for tests.
var allIconKinds = []fileIconKind{
	iconFile, iconFolder, iconCode, iconText, iconData, iconTerminal, iconImage,
	iconTable, iconBuild, iconGo, iconPython, iconJS, iconTS, iconRust, iconC,
	iconCPP, iconCSharp, iconJava, iconRuby, iconPHP, iconSwift, iconKotlin,
	iconLua, iconDart, iconHTML, iconCSS, iconSass, iconVue, iconSvelte,
	iconHaskell, iconZig, iconScala, iconMarkdown, iconDocker, iconShell,
}

// iconColor is the one colour every entry, folder included, is drawn in.
const iconColor = theme.ColorNamePlaceHolder

// iconResources caches the themed resource of each kind, so every row shares one
// and Fyne's SVG cache is hit instead of parsed again.
var iconResources = map[fileIconKind]fyne.Resource{}

// filesIconResource returns the themed resource for a kind of entry.
func filesIconResource(kind fileIconKind) fyne.Resource {
	if r, ok := iconResources[kind]; ok {
		return r
	}
	file, ok := iconNames[kind]
	if !ok {
		file = iconNames[iconFile]
	}
	data, err := iconFiles.ReadFile("icons/" + file + ".svg")
	if err != nil {
		return theme.FileIcon()
	}
	r := theme.NewColoredResource(fyne.NewStaticResource(file+".svg", data), iconColor)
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

// iconByExt maps a lower-case extension to the icon of its language or format.
var iconByExt = map[string]fileIconKind{
	".go":         iconGo,
	".py":         iconPython,
	".pyw":        iconPython,
	".js":         iconJS,
	".mjs":        iconJS,
	".cjs":        iconJS,
	".jsx":        iconJS,
	".ts":         iconTS,
	".tsx":        iconTS,
	".rs":         iconRust,
	".c":          iconC,
	".h":          iconC,
	".cc":         iconCPP,
	".cpp":        iconCPP,
	".cxx":        iconCPP,
	".hh":         iconCPP,
	".hpp":        iconCPP,
	".hxx":        iconCPP,
	".cs":         iconCSharp,
	".java":       iconJava,
	".rb":         iconRuby,
	".php":        iconPHP,
	".swift":      iconSwift,
	".kt":         iconKotlin,
	".kts":        iconKotlin,
	".lua":        iconLua,
	".dart":       iconDart,
	".html":       iconHTML,
	".htm":        iconHTML,
	".css":        iconCSS,
	".scss":       iconSass,
	".sass":       iconSass,
	".less":       iconSass,
	".vue":        iconVue,
	".svelte":     iconSvelte,
	".hs":         iconHaskell,
	".zig":        iconZig,
	".scala":      iconScala,
	".md":         iconMarkdown,
	".markdown":   iconMarkdown,
	".sh":         iconShell,
	".bash":       iconShell,
	".zsh":        iconShell,
	".fish":       iconShell,
	".ksh":        iconShell,
	".ps1":        iconTerminal,
	".bat":        iconTerminal,
	".cmd":        iconTerminal,
	".m":          iconCode,
	".mm":         iconCode,
	".vb":         iconCode,
	".fs":         iconCode,
	".pl":         iconCode,
	".r":          iconCode,
	".sql":        iconCode,
	".clj":        iconCode,
	".cljs":       iconCode,
	".ex":         iconCode,
	".exs":        iconCode,
	".erl":        iconCode,
	".ml":         iconCode,
	".asm":        iconCode,
	".s":          iconCode,
	".json":       iconData,
	".jsonc":      iconData,
	".yaml":       iconData,
	".yml":        iconData,
	".toml":       iconData,
	".xml":        iconData,
	".ini":        iconData,
	".cfg":        iconData,
	".conf":       iconData,
	".properties": iconData,
	".plist":      iconData,
	".env":        iconData,
	".mod":        iconData,
	".sum":        iconData,
	".lock":       iconData,
	".txt":        iconText,
	".rst":        iconText,
	".adoc":       iconText,
	".org":        iconText,
	".log":        iconText,
	".tex":        iconText,
	".csv":        iconTable,
	".tsv":        iconTable,
	".png":        iconImage,
	".jpg":        iconImage,
	".jpeg":       iconImage,
	".gif":        iconImage,
	".bmp":        iconImage,
	".webp":       iconImage,
	".svg":        iconImage,
	".ico":        iconImage,
	".tif":        iconImage,
	".tiff":       iconImage,
	".avif":       iconImage,
	".heic":       iconImage,
	".mk":         iconBuild,
	".cmake":      iconBuild,
	".gradle":     iconBuild,
	".bzl":        iconBuild,
	".bazel":      iconBuild,
}

// fileIconForName classifies a file by its name, then by its extension.
func fileIconForName(name string) fileIconKind {
	lower := strings.ToLower(name)
	switch lower {
	case "dockerfile", "containerfile":
		return iconDocker
	case "makefile", "gnumakefile", "bsdmakefile", "justfile", "rakefile",
		"gemfile", "procfile":
		return iconBuild
	case "license", "licence", "readme", "changelog", "changes", "authors", "notice", "todo":
		return iconText
	}
	if lower == "cmakelists.txt" || lower == ".editorconfig" || lower == ".gitignore" {
		return iconBuild
	}
	if icon, ok := iconByExt[strings.ToLower(filepath.Ext(name))]; ok {
		return icon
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
