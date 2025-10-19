package main

import (
	"fmt"
	"sync"
	"time"
)

// ID生成器结构体
type IDGenerator struct {
	nodeID   uint16     // 节点ID（唯一）
	typeCode uint16     // 对象类型码
	sequence uint32     // 本地序列号
	lastTime int64      // 上一次生成ID的时间戳（毫秒）
	mutex    sync.Mutex // 保证并发安全
}

// 构造函数
func NewIDGenerator(nodeID, typeCode uint16) *IDGenerator {
	return &IDGenerator{
		nodeID:   nodeID & 0xFFFF,
		typeCode: typeCode & 0xFFFF,
	}
}

// 生成唯一ID
func (g *IDGenerator) NextID() uint64 {
	g.mutex.Lock()
	defer g.mutex.Unlock()

	now := time.Now().UnixMilli()

	if now == g.lastTime {
		g.sequence = (g.sequence + 1) & 0xFFF // 序列号12位
		if g.sequence == 0 {
			// 序列号溢出，等待下一毫秒
			for now <= g.lastTime {
				now = time.Now().UnixMilli()
			}
		}
	} else {
		g.sequence = 0
	}

	g.lastTime = now

	// 构造ID：
	// 高16位 typeCode | 10位 nodeID | 41位 timestamp | 12位 sequence
	id := (uint64(g.typeCode) << 48) |
		(uint64(g.nodeID) << 38) |
		((uint64(now) & 0x1FFFFFFFFFF) << 12) | // 41位时间戳
		uint64(g.sequence) // 12位序列号

	return id
}

func main() {
	generator := NewIDGenerator(3, 5) // nodeID=3, typeCode=5

	for i := 0; i < 99999999; i++ {
		id := generator.NextID()
		fmt.Printf("Generated ID: %d\n", id)
	}
}
