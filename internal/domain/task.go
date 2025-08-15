package domain

type TaskStatus int

const (
	TaskStatusUnknown TaskStatus = iota
	TaskStatusActive
	TaskStatusPending
	TaskStatusSuccess
	TaskStatusError
)

func (t TaskStatus) String() string {
	switch t {

	case TaskStatusActive:
		return "Active"
	case TaskStatusPending:
		return "Pending"
	case TaskStatusSuccess:
		return "Success"
	case TaskStatusError:
		return "Error"
	default:
		return "Unknown"
	}
}

type Task struct {
	ID     int        `json:"id"`
	Status TaskStatus `json:"status"`
}
