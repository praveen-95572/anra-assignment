package dto

type CreateTaskReq struct {
	Title  string `json:"title"`
	Status string `json:"status"`
}

type CreateTaskResp struct {
	Id string `json:"id"`
}

type TaskDetail struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}
