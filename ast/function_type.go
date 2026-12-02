package ast

type Signature struct {
	parameters *Parameters
	result     *Result
	Node
}

func (as *AstSource) Signature(parameters *Parameters, result *Result) *Signature {
	return &Signature{
		parameters: parameters,
		result:     result,
		Node:       as.nodeData(),
	}
}

func (s *Signature) Parameters() *Parameters {
	return s.parameters
}

func (s *Signature) Result() *Result {
	return s.result
}

type Parameters struct {
	Node
}

func (as *AstSource) Parameters() *Parameters {
	return &Parameters{
		Node: as.nodeData(),
	}
}

type resultKind int

const (
	RESULT_PARAMETERS resultKind = iota + 1
	RESULT_TYPE
)

type Result struct {
	kind       resultKind
	parameters *Parameters
	typ        *TypeNode
	Node
}

func (as *AstSource) ResultParameters(parameters *Parameters) *Result {
	return &Result{
		kind:       RESULT_PARAMETERS,
		parameters: parameters,
		Node:       as.nodeData(),
	}
}

func (as *AstSource) ResultType(typ *TypeNode) *Result {
	return &Result{
		kind: RESULT_TYPE,
		typ:  typ,
		Node: as.nodeData(),
	}
}

func (r *Result) Kind() resultKind {
	return r.kind
}

func (r *Result) Parameters() (*Parameters, bool) {
	if r.kind == RESULT_PARAMETERS {
		return r.parameters, true
	}
	return nil, false
}

func (r *Result) Type() (*TypeNode, bool) {
	if r.kind == RESULT_TYPE {
		return r.typ, true
	}
	return nil, false
}
