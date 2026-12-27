package models

type RadiusCheck struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

func (RadiusCheck) TableName() string {
	return "radcheck"
}
