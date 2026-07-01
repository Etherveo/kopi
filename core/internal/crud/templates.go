package crud

import (
	"path/filepath"
	"strings"
)

// Template represents a file template with placeholder substitution.
type Template struct {
	Content     string
	Extension   string
	Description string
}

// ScriptTemplates maps language identifiers to their script templates.
var ScriptTemplates = map[string]Template{
	"js": {
		Extension:   ".js",
		Description: "JavaScript script",
		Content: `#!/usr/bin/env node

/**
 * {{NAME}}
 * Created by kopi
 */

"use strict";

function main() {
  console.log("Hello from {{NAME}}!");
  // TODO: implement your logic here
}

main();
`,
	},
	"py": {
		Extension:   ".py",
		Description: "Python script",
		Content: `#!/usr/bin/env python3
"""
{{NAME}}
Created by kopi
"""


def main():
    print("Hello from {{NAME}}!")
    # TODO: implement your logic here


if __name__ == "__main__":
    main()
`,
	},
}

// FileTemplates maps file extensions to basic starter templates.
var FileTemplates = map[string]Template{
	".js": {
		Extension:   ".js",
		Description: "JavaScript file",
		Content: `/**
 * {{NAME}}
 */

"use strict";

module.exports = {};
`,
	},
	".py": {
		Extension:   ".py",
		Description: "Python file",
		Content: `"""
{{NAME}}
"""
`,
	},
	".json": {
		Extension:   ".json",
		Description: "JSON file",
		Content: `{
}
`,
	},
	".html": {
		Extension:   ".html",
		Description: "HTML file",
		Content: `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>{{NAME}}</title>
</head>
<body>

</body>
</html>
`,
	},
	".css": {
		Extension:   ".css",
		Description: "CSS file",
		Content: `/* {{NAME}} */
`,
	},
	".md": {
		Extension:   ".md",
		Description: "Markdown file",
		Content: `# {{NAME}}
`,
	},
}

// DefaultTemplate is used when no extension-specific template exists.
var DefaultTemplate = Template{
	Extension:   "",
	Description: "Generic file",
	Content:     "",
}

// RenderTemplate applies placeholder substitution to a template's content.
// Supported placeholders: {{NAME}} — the file's base name without extension.
func RenderTemplate(tmpl Template, filePath string) string {
	name := strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
	content := tmpl.Content
	content = strings.ReplaceAll(content, "{{NAME}}", name)
	return content
}

// GetFileTemplate returns the appropriate template for a given file path.
func GetFileTemplate(filePath string) Template {
	ext := strings.ToLower(filepath.Ext(filePath))
	if tmpl, ok := FileTemplates[ext]; ok {
		return tmpl
	}
	return DefaultTemplate
}

// GetScriptTemplate returns the script template for a given language.
func GetScriptTemplate(lang string) (Template, bool) {
	tmpl, ok := ScriptTemplates[strings.ToLower(lang)]
	return tmpl, ok
}
