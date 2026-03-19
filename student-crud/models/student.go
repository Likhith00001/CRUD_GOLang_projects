package models

type Student struct {
	Id    uint    `json:"id" gorm:"primaryKey"`
	Name  string  `json:"name"`
	Age   int     `json:"age"`
	Marks float64 `json:"marks"`
	Grade string  `json:"grade"`
}
