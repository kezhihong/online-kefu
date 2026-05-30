// Package snowflake 实现 Twitter Snowflake 分布式唯一 ID 生成算法。
//
// ID 结构（64 位）：
//
//	0 - 0000000000 0000000000 0000000000 0000000000 0 - 0000000000 - 000000000000
//	│   └───────────── 41 bit 毫秒时间戳 ─────────────┘   └─ 10 bit ─┘   └─ 12 bit ─┘
//	│                                                     worker ID      序列号
//	符号位（始终为 0，保证 ID 为正数）
//
// 自定义起始时间 2025-01-01 00:00:00 UTC，可用约 69 年。
package snowflake

import (
	"sync"
	"time"
)

const (
	epoch        = 1735689600000 // 2025-01-01 00:00:00 UTC 毫秒时间戳
	workerBits   = 10            // worker ID 占用位数
	sequenceBits = 12            // 序列号占用位数

	workerMax   = -1 ^ (-1 << workerBits)   // 1023
	sequenceMax = -1 ^ (-1 << sequenceBits) // 4095

	workerShift    = sequenceBits              // 12
	timestampShift = sequenceBits + workerBits // 22
)

// Generator Snowflake ID 生成器，并发安全。
// 同一毫秒内最多生成 4096 个唯一 ID。
type Generator struct {
	mu        sync.Mutex
	workerID  int64
	sequence  int64
	lastStamp int64
}

// NewGenerator 创建一个新的 Snowflake 生成器。
// workerID 取值范围 [0, 1023]，多实例部署时需分配不同 workerID。
func NewGenerator(workerID int64) *Generator {
	if workerID < 0 || workerID > workerMax {
		workerID = 0
	}
	return &Generator{
		workerID:  workerID,
		sequence:  0,
		lastStamp: -1,
	}
}

// Next 生成下一个唯一 ID。
// 在时钟回拨时会阻塞等待直到时钟追上，确保 ID 单调递增。
func (g *Generator) Next() int64 {
	g.mu.Lock()
	defer g.mu.Unlock()

	now := time.Now().UnixMilli()

	if now < g.lastStamp {
		// 时钟回拨：等待追上
		for now < g.lastStamp {
			time.Sleep(time.Millisecond)
			now = time.Now().UnixMilli()
		}
	}

	if now == g.lastStamp {
		g.sequence = (g.sequence + 1) & sequenceMax
		if g.sequence == 0 {
			// 当前毫秒序列号用完，等待下一毫秒
			for now <= g.lastStamp {
				now = time.Now().UnixMilli()
			}
		}
	} else {
		g.sequence = 0
	}

	g.lastStamp = now

	return ((now - epoch) << timestampShift) |
		(g.workerID << workerShift) |
		g.sequence
}
