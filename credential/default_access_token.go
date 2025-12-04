package credential

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/bugKai001/beison-go/cache"
	"github.com/bugKai001/beison-go/util"
)

const (
	// accessTokenURL 获取access_token的接口
	accessTokenURL = "https://openapi.italent.cn/token"
	// CacheKeyBeiSenPrefix 北森cache key前缀
	CacheKeyBeiSenPrefix = "beisen_token_"
)

// DefaultAccessToken 默认AccessToken 获取
type DefaultAccessToken struct {
	appKey          string
	appSecret       string
	cacheKeyPrefix  string
	cache           cache.Cache
	accessTokenLock *sync.Mutex
}

// NewDefaultAccessToken new DefaultAccessToken
func NewDefaultAccessToken(appKey, appSecret, cacheKeyPrefix string, cache cache.Cache) AccessTokenContextHandle {
	if cache == nil {
		panic("cache is ineed")
	}
	return &DefaultAccessToken{
		appKey:          appKey,
		appSecret:       appSecret,
		cache:           cache,
		cacheKeyPrefix:  cacheKeyPrefix,
		accessTokenLock: new(sync.Mutex),
	}
}

// ResAccessToken struct
type ResAccessToken struct {
	util.CommonError
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
}

type ReQAccessToken struct {
	GrantType string `json:"grant_type"`
	AppKey    string `json:"app_key"`
	AppSecret string `json:"app_secret"`
}

// GetAccessToken 获取access_token,先从cache中获取，没有则从服务端获取
func (ak *DefaultAccessToken) GetAccessToken() (accessToken string, err error) {
	return ak.GetAccessTokenContext(context.Background())
}

// GetAccessTokenContext 获取access_token,先从cache中获取，没有则从服务端获取
func (ak *DefaultAccessToken) GetAccessTokenContext(ctx context.Context) (accessToken string, err error) {
	// 先从cache中取
	accessTokenCacheKey := fmt.Sprintf("%s_access_token_%s", ak.cacheKeyPrefix, ak.appKey)

	if val := ak.cache.Get(accessTokenCacheKey); val != nil {
		if accessToken = val.(string); accessToken != "" {
			return
		}
	}

	// 加上lock，是为了防止在并发获取token时，cache刚好失效，导致从服务器上获取到不同token
	ak.accessTokenLock.Lock()
	defer ak.accessTokenLock.Unlock()

	// 双检，防止重复从服务器获取
	if val := ak.cache.Get(accessTokenCacheKey); val != nil {
		if accessToken = val.(string); accessToken != "" {
			return
		}
	}

	// cache失效，从服务器获取
	var resAccessToken ResAccessToken
	tokenReq := ReQAccessToken{
		GrantType: "client_credentials",
		AppKey:    ak.appKey,
		AppSecret: ak.appSecret,
	}
	tokenReqBytes, err := json.Marshal(tokenReq)
	if err != nil {
		return
	}
	if resAccessToken, err = GetTokenFromServerContext(ctx, accessTokenURL, tokenReqBytes); err != nil {
		return
	}
	fmt.Println("resAccessToken", resAccessToken)

	expires := resAccessToken.ExpiresIn - 1500
	fmt.Println("expires", expires)
	err = ak.cache.Set(accessTokenCacheKey, resAccessToken.AccessToken, time.Duration(expires)*time.Second)

	accessToken = resAccessToken.AccessToken
	return
}

// GetTokenFromServerContext 强制从服务器获取token
func GetTokenFromServerContext(ctx context.Context, url string, data []byte) (resAccessToken ResAccessToken, err error) {
	var body []byte
	header := map[string]string{"Content-Type": "application/json;charset=utf-8"}
	body, err = util.HTTPPostContext(ctx, url, data, header)
	if err != nil {
		return
	}
	fmt.Println("body", string(body))
	err = json.Unmarshal(body, &resAccessToken)
	if err != nil {
		return
	}
	if resAccessToken.Code != "200" {
		err = fmt.Errorf("get access_token error : errcode=%v , errormsg=%v", resAccessToken.Code, resAccessToken.Message)
		return
	}
	return
}
