package connection

// Manager 保留向后兼容的类型别名，复用分片管理器以获得更好的并发性能。
type Manager = ShardedManager

// NewManager 创建连接管理器（默认使用单分片的 ShardedManager 实现）。
func NewManager(maxConns int) *Manager {
	return NewShardedManager(maxConns, 1)
}
