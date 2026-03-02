package model

import "gorm.io/gorm"

type Order struct {
	gorm.Model
	Name  string  `grom:"type:varchar(30)"`
	Price float64 `grom:"type:decimal(10,2)"`
	Num   int     `grom:"type:int"`
}

func (o *Order) FindOrder(db *gorm.DB, name string) error {
	return db.Debug().Where("name = ?", name).Find(&o).Error
}

func (o *Order) OrderAdd(db *gorm.DB) error {
	return db.Debug().Create(&o).Error
}

func (o *Order) FindDeletel(db *gorm.DB, id int64) error {
	return db.Debug().Where("id = ?", id).Find(&o).Error
}

func (o *Order) OrderDelete(db *gorm.DB, id int64) error {
	return db.Debug().Where("id = ?", id).Delete(&o).Error
}

type ZWei struct {
	gorm.Model
	Name    string `grom:"type:varchar(30)"`
	Fang    string `grom:"type:varchar(30)"`
	GoZhong string `grom:"type:varchar(30)"`
}

func (w *ZWei) FindZWei(db *gorm.DB, name string) error {
	return db.Debug().Where("name = ?", name).Find(&w).Error
}

func (w *ZWei) CreateAdd(db *gorm.DB) error {
	return db.Debug().Create(&w).Error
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
