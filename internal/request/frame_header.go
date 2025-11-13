package request

import (
	internalprotocol "github.com/noahlann/nnet/internal/protocol"
	requestpkg "github.com/noahlann/nnet/pkg/request"
)

// newFrameHeader 创建新的协议帧头（内部使用）
// 使用统一的protocol.FrameHeader实现
func newFrameHeader() requestpkg.FrameHeader {
	return internalprotocol.NewFrameHeader()
}

