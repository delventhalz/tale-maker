package blocks

import (
	"tale/tokens"
)

type Block struct {
	Type BlockType
	Header []Expression
	Body []BodyNode
	ChildBlocks []Block
}

type BlockType uint8

const (
	INVALID BlockType = iota
	END_OF_BLOCKS
	START
	INPUT
	STATE
)

func (bt BlockType) String() string {
	switch bt {
	case INVALID: return "INVALID"
	case END_OF_BLOCKS: return "END_OF_BLOCKS"
	case START: return "START"
	case INPUT: return "INPUT"
	case STATE: return "STATE"
	default: return "UNKNOWN"
	}
}

type Expression struct {
	Token tokens.Token
	Left *Expression
	Right *Expression
}

type BodyNode struct {
	Text string
}
