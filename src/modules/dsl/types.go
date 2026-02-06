package dsl

// OChar es la estructura raíz del AST de un archivo .ochar
type OChar struct {
	Imports []*ImportStmt `@@*`
	Vars    []*VarStmt    `@@*`
	Text    *FreeText     `@@?`   // texto libre (puede contener {interpolaciones})
	Funcs   []*FuncDecl   `@@*`
}

// ImportStmt → import "ruta" as alias
type ImportStmt struct {
	Path string ` "import" @String`
	As   string `( "as" @Ident )?`
}

// VarStmt → var nombre = "valor"
type VarStmt struct {
	Name  string ` "var" @Ident "="`
	Value string `@String`
}

// FreeText → texto libre que no es import/var/comentario/función
type FreeText struct {
	Lines []string `@String*`   // múltiples líneas de texto
}

// FuncDecl → nombre() { ... }
type FuncDecl struct {
	Name string   `@Ident "(" ")" "{"`
	Body []string `( @String )* "}"`
}

// Character → estado en memoria después de interpretar todos los archivos
type Character struct {
	Vars      map[string]string              // variables globales
	TextLines []string                       // líneas de texto libre (con {vars} sin resolver aún)
	Functions map[string][]string            // funciones locales: nombre → líneas
	Aliases   map[string]map[string][]string // alias → nombre_función → líneas
}