package validate

type PageValidate struct {
	Page    int64 `form:"page" json:"page" binding:"omitempty"`
	PerPage int64 `form:"per_page" json:"per_page" binding:"omitempty"`
}
