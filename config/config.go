// Package config 北森 config 配置
package config

import (
	"github.com/bugKai001/beison-go/cache"
)

// Config .config for 北森
type Config struct {
	AppSecret string `json:"app_secret"` // appSecret
	AppKey    string `json:"app_key"`    // appKey
	GrantType string `json:"grant_type"` // 授权类型：client_credentials（获取token场景，固定传值 client_credentials）
	Cache     cache.Cache
}
