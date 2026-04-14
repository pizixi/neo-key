package common

type PageResult struct {
	List       any        `json:"list"`
	Pagination Pagination `json:"pagination"`
}

type Pagination struct {
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	Total    int64 `json:"total"`
}

func NewPageResult(list any, page, pageSize int, total int64) PageResult {
	return PageResult{
		List: list,
		Pagination: Pagination{
			Page:     page,
			PageSize: pageSize,
			Total:    total,
		},
	}
}
