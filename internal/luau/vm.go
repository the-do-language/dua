package luau

import (
	"fmt"
	"strings"
)

type VM struct {
	regs [256]float64
	pc   int
	out  strings.Builder
}

func Run(chunk Chunk) (string, error) {
	vm := &VM{}
	for vm.pc < len(chunk.Code) {
		in := chunk.Code[vm.pc]
		vm.pc++
		switch in.Op {
		case OpLoadK:
			vm.regs[in.A] = chunk.Constants[in.B]
		case OpMove:
			vm.regs[in.A] = vm.regs[in.B]
		case OpAdd:
			vm.regs[in.A] = vm.regs[in.B] + vm.regs[in.C]
		case OpSub:
			vm.regs[in.A] = vm.regs[in.B] - vm.regs[in.C]
		case OpMul:
			vm.regs[in.A] = vm.regs[in.B] * vm.regs[in.C]
		case OpDiv:
			vm.regs[in.A] = vm.regs[in.B] / vm.regs[in.C]
		case OpGT:
			if vm.regs[in.B] > vm.regs[in.C] {
				vm.regs[in.A] = 1
			} else {
				vm.regs[in.A] = 0
			}
		case OpLT:
			if vm.regs[in.B] < vm.regs[in.C] {
				vm.regs[in.A] = 1
			} else {
				vm.regs[in.A] = 0
			}
		case OpEQ:
			if vm.regs[in.B] == vm.regs[in.C] {
				vm.regs[in.A] = 1
			} else {
				vm.regs[in.A] = 0
			}
		case OpJumpIfFalse:
			if vm.regs[in.A] == 0 {
				vm.pc = in.B
			}
		case OpJump:
			vm.pc = in.A
		case OpPrint:
			fmt.Fprintf(&vm.out, "%g\n", vm.regs[in.A])
		case OpReturn:
			return vm.out.String(), nil
		}
	}
	return vm.out.String(), nil
}
