package test

import (
	"context"
	"testing"

	beisen "github.com/bugKai001/beison-go"
	"github.com/bugKai001/beison-go/cache"
	"github.com/bugKai001/beison-go/config"
	"github.com/bugKai001/beison-go/staff_duty"
)

func Test1234(t *testing.T) {

	redis := cache.NewRedis(context.Background(), &cache.RedisOpts{
		Host:     "",
		Database: 11,
		Password: "",
	})

	sen := beisen.NewBeiSen(&config.Config{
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
