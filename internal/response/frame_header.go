package response

import (
	internalprotocol "github.com/noahlann/nnet/internal/protocol"
	responsepkg "github.com/noahlann/nnet/pkg/response"
)

// NewFrameHeader 创建新的协议帧头
// 使用统一的protocol.FrameHeader实现
func NewFrameHeader() responsepkg.FrameHeader {
	return internalprotocol.NewFrameHeader()
}

