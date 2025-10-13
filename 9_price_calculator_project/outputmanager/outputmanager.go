package outputmanager

type OutoutManager interface {
	ReadLines() ([]string, error)
	WriteResult(data any) error
}
