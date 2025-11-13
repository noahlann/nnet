package nnet

import (
	ctxpkg "github.com/noahlann/nnet/pkg/context"
	routerpkg "github.com/noahlann/nnet/pkg/router"
)

// Context 上下文接口
type Context = ctxpkg.Context

// Handler 处理器函数
type Handler = routerpkg.Handler
