package test

import (
	"context"
	"testing"

	aa "github.com/bugKai001/beison-go"
	"github.com/bugKai001/beison-go/cache"
	"github.com/bugKai001/beison-go/config"
	"github.com/bugKai001/beison-go/staff_duty"
)

func TestName222(t *testing.T) {

	redis := cache.NewRedis(context.Background(), &cache.RedisOpts{
		Host:     "6379",
		Database: 11,
		Password: "",
	})
	sen := aa.NewBeiSen(&config.Config{
		AppSecret: "",
		AppKey:    "",
		GrantType: "client_credentials",
		Cache:     redis,
	})

	duty := sen.GetStaffDuty()
	token, err := duty.GetAccessToken()
	if err != nil {
		t.Error(err)
		return
	}
	t.Log(token)
	res, err := duty.QueryStaffDutyByTimeWindow(staff_duty.StaffQueryRequest{})
	if err != nil {
		t.Error(err)
		return
	}
	t.Log(res)
	t.Log("ok")
}
