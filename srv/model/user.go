package model

import "gorm.io/gorm"

type Order struct {
	gorm.Model
	Name  string  `grom:"type:varchar(30)"`
	Price float64 `grom:"type:decimal(10,2)"`
	Num   int     `grom:"type:int"`
}
type ZWei struct {
	gorm.Model
	Name    string `grom:"type:varchar(30)"`
	Fang    string `grom:"type:varchar(30)"`
	GoZhong string `grom:"type:varchar(30)"`
}
type Gs struct {
	gorm.Model
	Name string `grom:"type:varchar(30)"`
	Add  string `grom:"type:varchar(30)"`
	Dx   string `grom:"type:varchar(30)"`
}
type Jl struct {
	gorm.Model
	Name string `grom:"type:varchar(30)"`
	Add  string `grom:"type:varchar(30)"`
	Jy   string `grom:"type:varchar(30)"`
}
