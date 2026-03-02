package request

type OrderAdd struct {
	Name  string  `form:"name"  binding:"required"`
	Price float64 `form:"price" binding:"required"`
	Num   int     `form:"num" binding:"required"`
}
type OrderDelete struct {
	ID int `form:"id" binding:"required"`
}
type OrderUpdate struct {
	ID    int     `form:"id" binding:"required"`
	Name  string  `form:"name"  binding:"required"`
	Price float64 `form:"price" binding:"required"`
	Num   int     `form:"num" binding:"required"`
}
type OrderList struct {
	ID int `form:"id" binding:"required"`
}
