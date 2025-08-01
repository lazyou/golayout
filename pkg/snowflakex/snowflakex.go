package snowflakex

import (
	"github.com/bwmarrin/snowflake"
)

type SnowflakeX struct {
	node *snowflake.Node
}

func New(n int64) *SnowflakeX {
	node, err := snowflake.NewNode(n)
	if err != nil {
		panic(err)
	}

	return &SnowflakeX{node}
}

func (x SnowflakeX) GenerateInt64() int64 {
	return x.node.Generate().Int64()
}

func (x SnowflakeX) GenerateString() string {
	return x.node.Generate().String()
}
