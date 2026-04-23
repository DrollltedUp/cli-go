package task

type Task struct {
	ID          int    `json:"id"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
	CreatedAt   string `json:"time"`
	Project     string `json:"project"`
	Deadline    string `json:"deadline,omitzero"`
}
