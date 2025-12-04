package context

import (
	"github.com/bugKai001/beison-go/config"
	"github.com/bugKai001/beison-go/credential"
)

// Context struct
type Context struct {
	*config.Config
	credential.AccessTokenContextHandle
}
