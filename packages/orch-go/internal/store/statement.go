package store

type statement struct {
	text string
	args []any
}

func stmt(text string, args ...any) statement {
	return statement{text: text, args: args}
}

func (s statement) and(text string, args ...any) statement {
	s.text += text
	s.args = append(s.args, args...)
	return s
}

type scanRow = func(dest ...any) error

type rowReader[T any] func(scanRow) (T, error)

type cells = []any
