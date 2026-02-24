package luau

type OpCode uint8

const (
	OpLoadK OpCode = iota
	OpMove
	OpAdd
	OpSub
	OpMul
	OpDiv
	OpGT
	OpLT
	OpEQ
	OpJump
	OpJumpIfFalse
	OpPrint
	OpReturn
)

type Instr struct {
	Op OpCode
	A  int
	B  int
	C  int
}

type Chunk struct {
	Code      []Instr
	Constants []float64
}

func (c *Chunk) addConstant(v float64) int {
	for i, existing := range c.Constants {
		if existing == v {
			return i
		}
	}
	c.Constants = append(c.Constants, v)
	return len(c.Constants) - 1
}
