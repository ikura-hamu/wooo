package ast

type Node interface {
	_node()
	ID() int
}
