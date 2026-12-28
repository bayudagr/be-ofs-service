package model

type LoginResponse struct {
	Authorized bool   `json:"authorized"`
	UserName   string `json:"username"`
	NickName   string `json:"nickname"`
}
