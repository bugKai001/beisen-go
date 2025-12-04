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
		Host:     "39.98.126.188:6379",
		Database: 11,
		Password: "nwKx2exo",
	})

	sen := beisen.NewBeiSen(&config.Config{
		AppSecret: "MvQg0J4QXzzEyX2zkS3BhG0cvyZpn651EHiS5m5LvJrcoaPi99Anv717mokAjDcS",
		AppKey:    "7CX0KmkTpTLlWuPemXmdQ1l8KZafbKAY",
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
