package validate

type AuthCreate struct {
	Name      string `form:"name" json:"name" binding:"required"`
	Remark    string `form:"remark" json:"remark" binding:"required"`
	IsAllowed bool   `form:"is_allowed" json:"is_allowed" binding:"required"`
}

type AuthCheck struct {
	Name  string `form:"name" json:"name" binding:"required"`
	Token string `form:"token" json:"token" binding:"omitempty"` // api 组装
}
