/*

A list of all the supported languages, a helper function for the detection and identification of languages as well as comments

*/

package main

import (
	"strings"
)

var commentTokens = map[string][]string{
	".agda":        {"--", "{-"},
	".ansible":     {"#"},
	".ino":         {"//", "/*"},
	".adoc":        {"//"},
	".asciidoc":    {"//"},
	".asp":         {"'", "<!--"},
	".aspx":        {"'", "<!--"},
	".astro":       {"//", "/*", "<!--"},
	".asm":         {";"},
	".s":           {";"},
	".S":           {";"},
	".bazel":       {"#"},
	".bzl":         {"#"},
	".bat":         {"REM", "::"},
	".cmd":         {"REM", "::"},
	".blade.php":   {"{{--", "//", "/*", "#"},
	".buck":        {"#"},
	".c":           {"//", "/*"},
	".h":           {"//", "/*"},
	".cpp":         {"//", "/*"},
	".c++":         {"//", "/*"},
	".cxx":         {"//", "/*"},
	".hpp":         {"//", "/*"},
	".hxx":         {"//", "/*"},
	".hh":          {"//", "/*"},
	".cs":          {"//", "/*"},
	".cql":         {"--", "/*"},
	".clj":         {";"},
	".cmake":       {"#"},
	".coq":         {"(*"},
	".csv":         {"#"},
	".css":         {"/*"},
	".cu":          {"//", "/*"},
	".dart":        {"//", "/*"},
	".dockerfile":  {"#"},
	".editorconfig": {"#"},
	".ejs":         {"<%#"},
	".elm":         {"--", "{-"},
	".ex":          {"#"},
	".env":         {"#"},
	".erb":         {"<%#"},
	".erl":         {"%"},
	".fs":          {"//", "(*"},
	".fish":        {"#"},
	".f":           {"C", "c", "!", "*"},
	".f90":         {"!"},
	".f95":         {"!"},
	".f03":         {"!"},
	".f08":         {"!"},
	".gitignore":   {"#"},
	".glsl":        {"//", "/*"},
	".go":          {"//", "/*"},
	".gradle":      {"//", "/*"},
	".graphql":     {"#"},
	".gql":         {"#"},
	".hbs":         {"{{!"},
	".handlebars":  {"{{!"},
	".hs":          {"--", "{-"},
	".hcl":         {"#", "//", "/*"},
	".helm":        {"#"},
	".hlsl":        {"//", "/*"},
	".html":        {"<!--"},
	".idr":         {"--", "{-"},
	".ini":         {";", "#"},
	".java":        {"//", "/*"},
	".js":          {"//", "/*"},
	".json":        {},
	".jsx":         {"//", "/*"},
	".jsp":         {"<%--", "//", "/*"},
	".pug":         {"//"},
	".jade":        {"//"},
	".jl":          {"#"},
	".k8s.yaml":    {"#"},
	".kube":        {"#"},
	".kt":          {"//", "/*"},
	".tex":         {"%"},
	".less":        {"//", "/*"},
	".lisp":        {";"},
	".lsp":         {";"},
	".lua":         {"--"},
	".make":        {"#"},
	".mk":          {"#"},
	".md":          {"<!--"},
	".m":           {"//", "/*", "%"},
	".maxpat":      {"//"},
	".mustache":    {"{{!"},
	".nasm":        {";"},
	".nim":         {"#"},
	".nomad":       {"#", "//", "/*"},
	".ml":          {"(*"},
	".mm":          {"//", "/*"},
	".cl":          {"//", "/*"},
	".org":         {"#"},
	".pants":       {"#"},
	".pl":          {"#"},
	".php":         {"//", "#", "/*"},
	".ps1":         {"#", "<#"},
	".pde":         {"//", "/*"},
	".properties":  {"#", "!"},
	".proto":       {"//", "/*"},
	".psql":        {"--", "/*"},
	".pd":          {"//"},
	".purs":        {"--", "{-"},
	".py":          {"#", `"""`, `'''`},
	".rkt":         {";"},
	".scm":         {";"},
	".cshtml":      {"@*", "<!--"},
	".r":           {"#"},
	".rst":         {".."},
	".rb":          {"#"},
	".rs":          {"//", "/*"},
	".scss":        {"//", "/*"},
	".sass":        {"//", "/*"},
	".scala":       {"//", "/*"},
	".shader":      {"//", "/*"},
	".sh":          {"#"},
	".bash":        {"#"},
	".sol":         {"//", "/*"},
	".sparql":      {"#"},
	".sql":         {"--", "/*"},
	".styl":        {"//", "/*"},
	".sc":          {"//", "/*"},
	".svelte":      {"<!--", "//", "/*"},
	".swift":       {"//", "/*"},
	".tf":          {"#", "//", "/*"},
	".toml":        {"#"},
	".ts":          {"//", "/*"},
	".tsx":         {"//", "/*"},
	".twig":        {"{#"},
	".v":           {"//", "/*"},
	".vagrant":     {"#"},
	".vb":          {"'"},
	".vhd":         {"--"},
	".vhdl":        {"--"},
	".vue":         {"<!--", "//", "/*"},
	".wiki":        {"<!--"},
	".xml":         {"<!--"},
	".yaml":        {"#"},
	".yml":         {"#"},
	".zig":         {"//"},
	".zsh":         {"#"},
}

func detectLang(ext string) string {
	switch ext {
		case ".agda": return "Agda"
        case ".ansible": return "Ansible"
        case ".ino": return "Arduino"
        case ".adoc", ".asciidoc": return "AsciiDoc"
        case ".asp", ".aspx": return "ASP/ASP.NET"
        case ".astro": return "Astro"
        case ".asm", ".s", ".S": return "Assembly"
        case ".bazel", ".bzl": return "Bazel"
        case ".bat", ".cmd": return "Batch"
        case ".blade.php": return "Blade"
        case ".buck": return "Buck"
        case ".c": return "C"
        case ".h": return "C/C++ Header"
        case ".cpp", ".c++", ".cxx": return "C++"
        case ".hpp", ".hxx", ".hh": return "C++ Header"
        case ".cs": return "C#"
        case ".cql": return "Cassandra Query Language"
        case ".clj": return "Clojure"
        case ".cmake": return "CMake"
        case ".coq": return "Coq"
        case ".csv": return "CSV"
        case ".css": return "CSS"
        case ".cu": return "CUDA"
        case ".dart": return "Dart"
        case ".dockerfile": return "Dockerfile"
        case ".editorconfig": return "EditorConfig"
        case ".ejs": return "EJS"
        case ".elm": return "Elm"
        case ".ex": return "Elixir"
        case ".env": return "Environment"
        case ".erb": return "ERB"
        case ".erl": return "Erlang"
        case ".fs": return "F#"
        case ".fish": return "Fish Shell"
        case ".f", ".f90", ".f95", ".f03", ".f08": return "Fortran"
        case ".gitignore": return "Git Ignore"
        case ".glsl": return "GLSL"
        case ".go": return "Go"
        case ".gradle": return "Gradle"
        case ".graphql", ".gql": return "GraphQL"
        case ".hbs", ".handlebars": return "Handlebars"
        case ".hs": return "Haskell"
        case ".hcl": return "HCL"
        case ".helm": return "Helm"
        case ".hlsl": return "HLSL"
        case ".html": return "HTML"
        case ".idr": return "Idris"
        case ".ini": return "INI"
        case ".java": return "Java"
        case ".js": return "JavaScript"
        case ".json": return "JSON"
        case ".jsx": return "JSX"
        case ".jsp": return "JSP"
        case ".pug", ".jade": return "Jade/Pug"
        case ".jl": return "Julia"
        case ".k8s.yaml", ".kube": return "Kubernetes"
        case ".kt": return "Kotlin"
        case ".tex": return "LaTeX"
        case ".less": return "Less"
        case ".lisp", ".lsp": return "Lisp"
        case ".lua": return "Lua"
        case ".make", ".mk": return "Makefile"
        case ".md": return "Markdown"
        case ".m": return "MATLAB/Objective-C"
        case ".maxpat": return "Max/MSP"
        case ".mustache": return "Mustache"
        case ".nasm": return "NASM Assembly"
        case ".nim": return "Nim"
        case ".nomad": return "Nomad"
        case ".ml": return "OCaml"
        case ".mm": return "Objective-C++"
        case ".cl": return "OpenCL"
        case ".org": return "Org Mode"
        case ".pants": return "Pants"
        case ".pl": return "Perl"
        case ".php": return "PHP"
        case ".ps1": return "PowerShell"
        case ".pde": return "Processing"
        case ".properties": return "Properties"
        case ".proto": return "Protocol Buffers"
        case ".psql": return "PostgreSQL"
        case ".pd": return "Pure Data"
        case ".purs": return "PureScript"
        case ".py": return "Python"
        case ".rkt", ".scm": return "Racket/Scheme"
        case ".cshtml": return "Razor"
        case ".r": return "R"
        case ".rst": return "RestructuredText"
        case ".rb": return "Ruby"
        case ".rs": return "Rust"
        case ".scss", ".sass": return "Sass/SCSS"
        case ".scala": return "Scala"
        case ".shader": return "Shader"
        case ".sh", ".bash": return "Shell"
        case ".sol": return "Solidity"
        case ".sparql": return "SPARQL"
        case ".sql": return "SQL"
        case ".styl": return "Stylus"
        case ".sc": return "SuperCollider"
        case ".svelte": return "Svelte"
        case ".swift": return "Swift"
        case ".tf": return "Terraform"
        case ".toml": return "TOML"
        case ".ts": return "TypeScript"
        case ".tsx": return "TSX"
        case ".twig": return "Twig"
        case ".v": return "V/Verilog"
        case ".vagrant": return "Vagrant"
        case ".vb": return "Visual Basic"
        case ".vhd", ".vhdl": return "VHDL"
        case ".vue": return "Vue"
        case ".wiki": return "Wiki markup"
        case ".xml": return "XML"
        case ".yaml", ".yml": return "YAML"
        case ".zig": return "Zig"
        case ".zsh": return "Zsh"
		default:
		return strings.TrimPrefix(ext, ".")
	}
}
