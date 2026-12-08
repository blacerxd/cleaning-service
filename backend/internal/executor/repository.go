package executor

type Repository struct {}

type Executor struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}
func NewRepository() *Repository {
	return &Repository{}
}

var executors = []Executor{
	{ID: 1, Name: "Executor 1"},
	{ID: 2, Name: "Executor 2"},
	{ID: 3, Name: "Executor 3"},
}
