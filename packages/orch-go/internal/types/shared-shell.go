// Package types holds types imported from another TypeScript directory.
package types

// ShellDialect is a shell command language.
type ShellDialect string

const (
	ShellDialectPosix ShellDialect = "posix"
	ShellDialectCmd   ShellDialect = "cmd"
)

// Valid reports whether the shell dialect is declared.
func (v ShellDialect) Valid() bool { return v == ShellDialectPosix || v == ShellDialectCmd }
