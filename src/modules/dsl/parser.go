package dsl

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

var ocharLexer = lexer.MustSimple([]lexer.SimpleRule{
	{Name: "String",    Pattern: `"(?:\\.|[^"])*"`},          // strings con comillas
	{Name: "Ident",     Pattern: `[a-zA-Z_][a-zA-Z0-9_]*`},
	{Name: "LParen",    Pattern: `\(`},
	{Name: "RParen",    Pattern: `\)`},
	{Name: "LBrace",    Pattern: `{`},
	{Name: "RBrace",    Pattern: `}`},
	{Name: "Eq",        Pattern: `=`},                        // ← agregado explícitamente
	{Name: "Comment",   Pattern: `#[^\n]*`},
	{Name: "Text",      Pattern: `[^#{}()\n=]+`},             // texto libre sin palabras clave ni puntuación especial
	{Name: "whitespace", Pattern: `\s+`},
})

var ocharParser = participle.MustBuild[OChar](
	participle.Lexer(ocharLexer),
	participle.Elide("whitespace", "Comment"),
	participle.UseLookahead(2),
	participle.Unquote("String"), // quita las comillas de @String
)

// LoadAndInterpret carga y procesa un archivo .ochar recursivamente
func LoadAndInterpret(filePath string, loaded map[string]bool, char *Character) error {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return err
	}
	if loaded[absPath] {
		return nil
	}
	loaded[absPath] = true

	data, err := os.ReadFile(absPath)
	if err != nil {
		return fmt.Errorf("no se pudo leer %s: %w", filePath, err)
	}

	ast, err := ocharParser.ParseString(filePath, string(data))
	if err != nil {
		return fmt.Errorf("error de sintaxis en %s:\n%w", filePath, err)
	}

	// 1. Imports
	for _, imp := range ast.Imports {
		relPath := strings.Trim(imp.Path, `"`)
		importPath := filepath.Join(filepath.Dir(absPath), relPath)
		if !strings.HasSuffix(importPath, ".ochar") {
			importPath += ".ochar"
		}

		subChar := &Character{
			Vars:      make(map[string]string),
			TextLines: []string{},
			Functions: make(map[string][]string),
			Aliases:   make(map[string]map[string][]string),
		}

		if err := LoadAndInterpret(importPath, loaded, subChar); err != nil {
			return err
		}

		alias := "main"
		if imp.As != "" {
			alias = imp.As
		}

		if _, ok := char.Aliases[alias]; !ok {
			char.Aliases[alias] = make(map[string][]string)
		}
		for name, body := range subChar.Functions {
			char.Aliases[alias][name] = body
		}
	}

	// 2. Variables
	for _, v := range ast.Vars {
		char.Vars[v.Name] = strings.Trim(v.Value, `"`)
	}

	// 3. Texto libre
	if ast.Text != nil {
    	for _, line := range ast.Text.Lines {
        	trimmed := strings.TrimSpace(line)
        	if trimmed != "" {
            	char.TextLines = append(char.TextLines, trimmed)
        	}
    	}
	}

	// 4. Funciones locales
	for _, f := range ast.Funcs {
		var body []string
		for _, s := range f.Body {
			body = append(body, strings.Trim(s, `"`))
		}
		char.Functions[f.Name] = body
	}

	return nil
}

// BuildSystemPrompt genera el prompt final con interpolaciones básicas
func BuildSystemPrompt(char *Character) (string, error) {
	var sb strings.Builder

	for _, line := range char.TextLines {
		processed := line

		// {var}
		for k, v := range char.Vars {
			processed = strings.ReplaceAll(processed, "{"+k+"}", v)
		}

		// {alias.func}
		for alias, funcs := range char.Aliases {
			for fname, body := range funcs {
				key := "{" + alias + "." + fname + "}"
				value := strings.Join(body, "\n")
				processed = strings.ReplaceAll(processed, key, value)
			}
		}

		// {func local}
		for fname, body := range char.Functions {
			key := "{" + fname + "}"
			value := strings.Join(body, "\n")
			processed = strings.ReplaceAll(processed, key, value)
		}

		sb.WriteString(processed + "\n\n")
	}

	return sb.String(), nil
}

// LoadAllFromSrc carga todos los .ochar del directorio src/
func LoadAllFromSrc(srcDir string) (*Character, error) {
	char := &Character{
		Vars:      make(map[string]string),
		TextLines: []string{},
		Functions: make(map[string][]string),
		Aliases:   make(map[string]map[string][]string),
	}

	loaded := make(map[string]bool)

	err := filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if strings.HasSuffix(path, ".ochar") {
			return LoadAndInterpret(path, loaded, char)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return char, nil
}