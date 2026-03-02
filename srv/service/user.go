package service

import (
	"context"
	"zhokao1/srv/dasic/config"
	__ "zhokao1/srv/dasic/proto"
	"zhokao1/srv/model"
)

// server is used to implement helloworld.GreeterServer.
type Server struct {
	__.UnimplementedOrderServer
}

// SayHello implements helloworld.GreeterServer
func (s *Server) OrderAdd(_ context.Context, in *__.OrderAddReq) (*__.OrderAddResp, error) {

	var order model.Order
	err := order.FindOrder(config.DB, in.Name)
	if err != nil {
		return &__.OrderAddResp{
			Msg:  "参数错误",
			Code: 400,
		}, nil
	}
	m := model.Order{
		Name:  in.Name,
		Price: float64(in.Price),
		Num:   int(in.Num),
	}
	err = m.OrderAdd(config.DB)
	if err != nil {
		return &__.OrderAddResp{
			Msg:  "订单添加失败",
			Code: 400,
		}, nil
	}
	return &__.OrderAddResp{
		Msg:  "添加成功",
		Code: 200,
	}, nil
}

// SayHello implements helloworld.GreeterServer
func (s *Server) OrderDelete(_ context.Context, in *__.OrderDeleteReq) (*__.OrderDeleteResp, error) {

	var order model.Order
	err := order.FindDeletel(config.DB, in.Id)
	if err != nil {
		return &__.OrderDeleteResp{
			Msg:  "参数错误",
			Code: 400,
		}, nil
	}
	err = order.OrderDelete(config.DB, in.Id)
	if err != nil {
		return &__.OrderDeleteResp{
			Msg:  "删除失败",
			Code: 400,
		}, nil
	}

	return &__.OrderDeleteResp{
		Msg:  "删除成功",
		Code: 200,
	}, nil
}

// SayHello implements helloworld.GreeterServer
func (s *Server) ZWeiAdd(_ context.Context, in *__.ZWeiAddReq) (*__.ZWeiAddResp, error) {

	var zw model.ZWei
	err := zw.FindZWei(config.DB, in.Name)
	if err != nil {
		return &__.ZWeiAddResp{
			Msg:  "参数错误",
			Code: 400,
		}, nil
	}
	wei := model.ZWei{
		Name:    in.Name,
		Fang:    in.Fang,
		GoZhong: in.GoZhong,
	}
	err = wei.CreateAdd(config.DB)
	if err != nil {
		return &__.ZWeiAddResp{
			Msg:  "添加失败",
			Code: 400,
		}, nil
	}

	return &__.ZWeiAddResp{
		Msg:  "添加成功",
		Code: 200,
	}, nil
}
