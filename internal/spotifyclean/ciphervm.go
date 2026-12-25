package spotifyclean

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/binary"
	"fmt"
	"io"
	"sync"
)

// The cipher of the current client is a register machine with a fixed program.
// The reduced programs and the memory images are embedded resources that
// tools/cleanroom/export_cipher_vm.py generates from the local analysis.

//go:embed ciphervm-init-program.bin.gz
var initProgramResource []byte

//go:embed ciphervm-init-image.bin.gz
var initImageResource []byte

//go:embed ciphervm-seek-program.bin.gz
var seekProgramResource []byte

//go:embed ciphervm-seek-image.bin.gz
var seekImageResource []byte

//go:embed ciphervm-transform.bin.gz
var transformResource []byte

const (
	vmArenaBase    = 0x40001000
	vmStateOffset  = 0x10518
	vmKeyOffset    = 0x104fc
	vmStateSize    = 744
	vmScrambleAdd  = 0xfb4
	vmScrambleXor  = 0xf72
	vmScrambleMul  = 0x1d9
	vmScrambleMask = 0xfff
)

type vmModel struct {
	kind        uint8
	access      uint8
	shift       uint8
	scale       uint8
	size        uint8
	target      uint64
	srcA        uint64
	srcB        uint64
	table       uint64
	table2      uint64
	source      uint64
	coefficient uint64
	constant    uint64
}

type vmStep struct {
	kind          uint8
	handler       uint8
	operandLength uint8
	size          uint8
	baseIndex     uint32
	c8Index       uint32
	c10Index      uint32
	c18Index      uint32
	operandOffset uint32
	modelIndex    uint32
	address       uint64
	value         uint64
	length        uint32
}

type vmProgram struct {
	steps         []vmStep
	bases         []uint64
	c8s           []uint64
	c10s          []uint32
	c18s          []uint64
	models        []vmModel
	operands      []byte
	inputAddress  uint64
	secondAddress uint64
	outputAddress uint64
	outputSize    uint32
	inputKind     uint32
}

type vmMemory struct {
	pages map[uint64]*[4096]byte
}

func (memory *vmMemory) page(address uint64) *[4096]byte {
	page := memory.pages[address>>12]
	if page == nil {
		page = new([4096]byte)
		memory.pages[address>>12] = page
	}
	return page
}

func (memory *vmMemory) read8(address uint64) byte {
	page := memory.pages[address>>12]
	if page == nil {
		return 0
	}
	return page[address&0xfff]
}

func (memory *vmMemory) write8(address uint64, value byte) {
	memory.page(address)[address&0xfff] = value
}

func (memory *vmMemory) read(address uint64, size int) uint64 {
	var value uint64
	for index := 0; index < size; index++ {
		value |= uint64(memory.read8(address+uint64(index))) << (8 * uint(index))
	}
	return value
}

func (memory *vmMemory) write(address uint64, size int, value uint64) {
	for index := 0; index < size; index++ {
		memory.write8(address+uint64(index), byte(value>>(8*uint(index))))
	}
}

type vmMachine struct {
	memory   *vmMemory
	base     uint64
	c8       uint64
	c10      uint32
	c18      uint64
	operands []byte
}

func (machine *vmMachine) cell(index int64) uint64 {
	return machine.base + uint64(index*4)
}

func (machine *vmMachine) r32(index int64) uint32 {
	return uint32(machine.memory.read(machine.cell(index), 4))
}

func (machine *vmMachine) w32(index int64, value uint32) {
	machine.memory.write(machine.cell(index), 4, uint64(value))
}

func (machine *vmMachine) r64(index int64) uint64 {
	return machine.memory.read(machine.cell(index), 8)
}

func (machine *vmMachine) w64(index int64, value uint64) {
	machine.memory.write(machine.cell(index), 8, value)
}

func (machine *vmMachine) op(offset, size int) uint64 {
	var value uint64
	for index := 0; index < size; index++ {
		if offset+index < len(machine.operands) {
			value |= uint64(machine.operands[offset+index]) << (8 * uint(index))
		}
	}
	return value
}

func (machine *vmMachine) index(offset int) int64 {
	value := machine.op(offset, 2)
	if value&0x8000 != 0 {
		return int64(value) - 0x10000
	}
	return int64(value)
}

func rol32(value uint32, bits uint) uint32 {
	bits &= 31
	return value<<bits | value>>(32-bits)
}

func rol64(value uint64, bits uint) uint64 {
	bits &= 63
	return value<<bits | value>>(64-bits)
}

func (machine *vmMachine) execute(handler uint8) {
	switch handler {
	case 1:
		machine.w32(machine.index(0), uint32(machine.op(2, 4)))
	case 2:
		source := machine.index(0)
		target := machine.index(2)
		machine.w32(target, uint32(machine.op(4, 4))*machine.r32(source)+uint32(machine.op(8, 4)))
	case 3:
		target := machine.index(0)
		source := machine.index(2)
		machine.w32(target, uint32(machine.op(4, 4))*machine.r32(source)+uint32(machine.op(8, 4)))
	case 4:
		source := machine.index(0)
		target := machine.index(2)
		machine.w64(target, machine.op(4, 8)*machine.r64(source)+machine.op(0xc, 8))
	case 5:
		target := machine.index(0)
		source := machine.index(2)
		machine.w64(target, machine.op(4, 8)*machine.r64(source)+machine.op(0xc, 8))
	case 6:
		index := machine.index(0)
		address := machine.op(2, 4) + uint64(machine.r32(index)) + machine.c8
		machine.memory.write(address, 4, uint64(machine.r32(index+1)))
	case 7:
		index := machine.index(0)
		address := machine.op(2, 4) + uint64(machine.r32(index)) + machine.c8
		machine.memory.write(address, 2, uint64(machine.r32(index+1))&0xffff)
	case 8:
		index := machine.index(0)
		address := machine.op(2, 4) + uint64(machine.r32(index)) + machine.c8
		machine.memory.write(address, 1, uint64(machine.r32(index+1))&0xff)
	case 9:
		machine.w64(machine.index(0), uint64(machine.c10)*machine.op(2, 4)+machine.op(6, 8))
	case 10:
		index := machine.index(0)
		offset := machine.r32(index)
		machine.w32(index, 0)
		address := machine.op(2, 4) + uint64(offset) + machine.c8
		machine.memory.write(machine.cell(index), 1, machine.memory.read(address, 1))
	case 11:
		index := machine.index(0)
		if machine.r32(index) == 0 {
			machine.w32(index, 1)
		} else {
			machine.w32(index, 0)
		}
	case 12:
		index := machine.index(0)
		machine.w64(index, uint64(machine.r32(index)))
	case 13:
		machine.w32(machine.index(0), uint32(machine.op(2, 2))*machine.c10+uint32(machine.op(4, 4)))
	case 14:
		index := machine.index(0)
		count := machine.r32(index+2) & 0xff
		machine.w64(index, machine.r64(index)<<(count&63))
	case 15:
		index := machine.index(0)
		count := machine.r32(index+2) & 0xff
		machine.w64(index, machine.r64(index)>>(count&63))
	case 16:
		index := machine.index(0)
		count := machine.r32(index+2) & 0xff
		machine.w64(index, rol64(machine.r64(index), uint(count)))
	case 17:
	case 18:
		machine.memory.write(machine.c18, 4, uint64(machine.r32(machine.index(0))))
	case 19:
		machine.w32(machine.index(0), uint32(machine.memory.read(machine.c18, 4)))
	case 20:
		index := machine.index(0)
		count := machine.r32(index+1) & 0xff
		machine.w32(index, machine.r32(index)>>(count&31))
	case 21:
		index := machine.index(0)
		count := machine.r32(index+1) & 0xff
		machine.w32(index, machine.r32(index)<<(count&31))
	case 22:
		index := machine.index(0)
		count := machine.r32(index+1) & 0xff
		machine.w32(index, rol32(machine.r32(index), uint(count)))
	case 23:
		index := machine.index(0)
		if machine.r64(index) != machine.r64(index+2) {
			machine.w32(index, 1)
		} else {
			machine.w32(index, 0)
		}
	case 24:
		index := machine.index(0)
		machine.w32(index, machine.r32(index)&machine.r32(index+1))
	case 25:
		index := machine.index(0)
		if machine.r32(index) != machine.r32(index+1) {
			machine.w32(index, 1)
		} else {
			machine.w32(index, 0)
		}
	case 26:
		index := machine.index(0)
		if machine.r32(index) > machine.r32(index+1) {
			machine.w32(index, 1)
		} else {
			machine.w32(index, 0)
		}
	case 27:
		index := machine.index(0)
		if machine.r32(index) < machine.r32(index+1) {
			machine.w32(index, 1)
		} else {
			machine.w32(index, 0)
		}
	case 28:
		index := machine.index(0)
		machine.w64(index, machine.r64(index)*machine.r64(index+2))
	case 29:
		index := machine.index(0)
		machine.w32(index, machine.r32(index)*machine.r32(index+1))
	case 30:
		index := machine.index(0)
		machine.w32(index, machine.r32(index)+machine.r32(index+1))
	case 31:
		index := machine.index(0)
		machine.w32(index, machine.r32(index)-machine.r32(index+1))
	case 32:
		index := machine.index(0)
		machine.w32(index, machine.r32(index)^machine.r32(index+1))
	case 33:
		index := machine.index(0)
		machine.w32(index, machine.r32(index)|machine.r32(index+1))
	case 34:
		index := machine.index(0)
		machine.w64(index, machine.r64(index)+machine.r64(index+2))
	case 35:
		index := machine.index(0)
		machine.w64(index, machine.r64(index)-machine.r64(index+2))
	case 36:
		index := machine.index(0)
		machine.w64(index, machine.r64(index)&machine.r64(index+2))
	case 37:
		index := machine.index(0)
		machine.w64(index, machine.r64(index)|machine.r64(index+2))
	case 38:
		machine.w64(machine.index(0), machine.op(2, 8))
	case 39:
		index := machine.index(0)
		offset := machine.r32(index)
		machine.w32(index, 0)
		machine.w32(index, uint32(machine.memory.read(machine.op(2, 4)+uint64(offset)+machine.c8, 4)))
	case 40:
		index := machine.index(0)
		address := machine.op(2, 4) + uint64(machine.r32(index)) + machine.c8
		machine.w64(index, machine.memory.read(address, 1))
	case 41:
		index := machine.index(0)
		address := machine.op(2, 4) + uint64(machine.r32(index)) + machine.c8
		machine.w64(index, machine.memory.read(address, 8))
	case 42:
		index := machine.index(0)
		dividend := int32(machine.r32(index))
		divisor := int32(machine.r32(index + 1))
		if divisor == 0 {
			machine.w32(index, 0)
			return
		}
		machine.w32(index, uint32(dividend%divisor))
	case 43:
		index := machine.index(0)
		machine.w32(index, rol32(machine.r32(index), uint(machine.c10&0xff)))
	}
}

func (memory *vmMemory) evaluateModel(entry *vmModel, keyPointer uint64) uint64 {
	switch entry.kind {
	case 1:
		offset := entry.target - vmArenaBase - vmKeyOffset
		return memory.read(keyPointer+offset, int(entry.size))
	case 2:
		a := memory.read(entry.srcA, 4)
		b := memory.read(entry.srcB, 4)
		address := entry.table + (a << entry.shift) + b*uint64(entry.scale)
		if entry.access == 0 {
			return memory.read(address, 1)
		}
		return memory.read(address, 4)
	case 3:
		a := memory.read(entry.srcA, 4)
		b := memory.read(entry.srcB, 4)
		t := b ^ memory.read(entry.table+a*4, 4)
		u := (((t + vmScrambleAdd) & 0xffffffff) ^ vmScrambleXor) * vmScrambleMul & vmScrambleMask
		return (t + memory.read(entry.table2+u, 1)) & 0xff
	case 4:
		return memory.read(entry.source, int(entry.size))
	case 5:
		return (memory.read(entry.source, 4)*entry.coefficient + entry.constant) & 0xffffffff
	}
	return 0
}

func decompressResource(data []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	return io.ReadAll(reader)
}

func decodeImage(data []byte) (*vmMemory, error) {
	if len(data) < 10 || string(data[:6]) != "SPCVI1" {
		return nil, fmt.Errorf("cipher vm: invalid memory image")
	}
	memory := &vmMemory{pages: make(map[uint64]*[4096]byte)}
	count := binary.LittleEndian.Uint32(data[6:10])
	offset := 10
	for index := uint32(0); index < count; index++ {
		if offset+12 > len(data) {
			return nil, fmt.Errorf("cipher vm: truncated memory image")
		}
		address := binary.LittleEndian.Uint64(data[offset:])
		length := binary.LittleEndian.Uint32(data[offset+8:])
		offset += 12
		if offset+int(length) > len(data) {
			return nil, fmt.Errorf("cipher vm: truncated memory run")
		}
		for position := uint32(0); position < length; position++ {
			memory.write8(address+uint64(position), data[offset+int(position)])
		}
		offset += int(length)
	}
	return memory, nil
}

func decodeProgram(data []byte) (*vmProgram, error) {
	if len(data) < 6 || string(data[:6]) != "SPCVP1" {
		return nil, fmt.Errorf("cipher vm: invalid program")
	}
	offset := 6
	readU32 := func() uint32 {
		value := binary.LittleEndian.Uint32(data[offset:])
		offset += 4
		return value
	}
	readU64 := func() uint64 {
		value := binary.LittleEndian.Uint64(data[offset:])
		offset += 8
		return value
	}
	stepCount := readU32()
	baseCount := readU32()
	c8Count := readU32()
	c10Count := readU32()
	c18Count := readU32()
	modelCount := readU32()
	operandCount := readU32()
	inputKind := readU32()
	program := &vmProgram{inputKind: inputKind}
	program.inputAddress = readU64()
	program.secondAddress = readU64()
	program.outputAddress = readU64()
	program.outputSize = readU32()
	for index := uint32(0); index < baseCount; index++ {
		program.bases = append(program.bases, readU64())
	}
	for index := uint32(0); index < c8Count; index++ {
		program.c8s = append(program.c8s, readU64())
	}
	for index := uint32(0); index < c10Count; index++ {
		program.c10s = append(program.c10s, readU32())
	}
	for index := uint32(0); index < c18Count; index++ {
		program.c18s = append(program.c18s, readU64())
	}
	for index := uint32(0); index < modelCount; index++ {
		entry := vmModel{
			kind:   data[offset],
			access: data[offset+1],
			shift:  data[offset+2],
			scale:  data[offset+3],
			size:   data[offset+4],
		}
		offset += 8
		entry.target = readU64()
		entry.srcA = readU64()
		entry.srcB = readU64()
		entry.table = readU64()
		entry.table2 = readU64()
		entry.source = readU64()
		entry.coefficient = readU64()
		entry.constant = readU64()
		program.models = append(program.models, entry)
	}
	if offset+int(operandCount) > len(data) {
		return nil, fmt.Errorf("cipher vm: truncated operands")
	}
	program.operands = data[offset : offset+int(operandCount)]
	offset += int(operandCount)
	program.steps = make([]vmStep, 0, stepCount)
	for index := uint32(0); index < stepCount; index++ {
		if offset >= len(data) {
			return nil, fmt.Errorf("cipher vm: truncated program")
		}
		step := vmStep{kind: data[offset]}
		offset++
		switch step.kind {
		case 1:
			step.handler = uint8(binary.LittleEndian.Uint16(data[offset:]))
			offset += 2
			step.baseIndex = readU32()
			step.c8Index = readU32()
			step.c10Index = readU32()
			step.c18Index = readU32()
			step.operandOffset = readU32()
			step.operandLength = data[offset]
			offset++
		case 2:
			step.address = readU64()
			step.size = data[offset]
			offset++
			step.value = readU64()
		case 3:
			step.modelIndex = readU32()
			step.address = readU64()
			step.size = data[offset]
			offset++
		case 4:
			step.address = readU64()
			step.value = readU64()
			step.length = readU32()
		case 5:
			step.address = readU64()
			step.length = readU32()
		default:
			return nil, fmt.Errorf("cipher vm: unknown step %d", step.kind)
		}
		program.steps = append(program.steps, step)
	}
	return program, nil
}

func (program *vmProgram) run(memory *vmMemory, keyPointer uint64) {
	machine := &vmMachine{memory: memory}
	for index := range program.steps {
		step := &program.steps[index]
		switch step.kind {
		case 1:
			machine.base = program.bases[step.baseIndex]
			machine.c8 = program.c8s[step.c8Index]
			machine.c10 = program.c10s[step.c10Index]
			machine.c18 = program.c18s[step.c18Index]
			start := int(step.operandOffset)
			machine.operands = program.operands[start : start+int(step.operandLength)]
			machine.execute(step.handler)
		case 2:
			memory.write(step.address, int(step.size), step.value)
		case 3:
			entry := &program.models[step.modelIndex]
			memory.write(step.address, int(step.size), memory.evaluateModel(entry, keyPointer))
		case 4:
			buffer := make([]byte, step.length)
			for position := uint32(0); position < step.length; position++ {
				buffer[position] = memory.read8(step.value + uint64(position))
			}
			for position := uint32(0); position < step.length; position++ {
				memory.write8(step.address+uint64(position), buffer[position])
			}
		case 5:
			for position := uint32(0); position < step.length; position++ {
				memory.write8(step.address+uint64(position), 0)
			}
		}
	}
}

type cipherVM struct {
	program *vmProgram
	image   []byte
}

var (
	initVMOnce sync.Once
	initVM     *cipherVM
	initVMErr  error
	seekVMOnce sync.Once
	seekVM     *cipherVM
	seekVMErr  error
)

func loadCipherVM(programResource, imageResource []byte) (*cipherVM, error) {
	programData, err := decompressResource(programResource)
	if err != nil {
		return nil, fmt.Errorf("cipher vm program: %w", err)
	}
	imageData, err := decompressResource(imageResource)
	if err != nil {
		return nil, fmt.Errorf("cipher vm image: %w", err)
	}
	program, err := decodeProgram(programData)
	if err != nil {
		return nil, err
	}
	return &cipherVM{program: program, image: imageData}, nil
}

func initCipherVM() (*cipherVM, error) {
	initVMOnce.Do(func() {
		initVM, initVMErr = loadCipherVM(initProgramResource, initImageResource)
	})
	return initVM, initVMErr
}

func seekCipherVM() (*cipherVM, error) {
	seekVMOnce.Do(func() {
		seekVM, seekVMErr = loadCipherVM(seekProgramResource, seekImageResource)
	})
	return seekVM, seekVMErr
}

// deriveCipherState computes the 744 byte cipher state from the 28 byte key.
func deriveCipherState(key []byte) ([]byte, error) {
	if len(key) != 28 {
		return nil, fmt.Errorf("cipher key must be 28 bytes")
	}
	vm, err := initCipherVM()
	if err != nil {
		return nil, err
	}
	memory, err := decodeImage(vm.image)
	if err != nil {
		return nil, err
	}
	for index, value := range key {
		memory.write8(vm.program.inputAddress+uint64(index), value)
	}
	vm.program.run(memory, vm.program.inputAddress)
	state := make([]byte, vmStateSize)
	for index := 0; index < vmStateSize; index++ {
		state[index] = memory.read8(vm.program.outputAddress + uint64(index))
	}
	return state, nil
}

// seekCipherState advances the cipher state to the given block.
func seekCipherState(state []byte, block uint64) ([]byte, error) {
	if len(state) != vmStateSize {
		return nil, fmt.Errorf("cipher state must be %d bytes", vmStateSize)
	}
	vm, err := seekCipherVM()
	if err != nil {
		return nil, err
	}
	memory, err := decodeImage(vm.image)
	if err != nil {
		return nil, err
	}
	for index, value := range state {
		memory.write8(vm.program.inputAddress+uint64(index), value)
	}
	memory.write(vm.program.secondAddress, 4, block)
	vm.program.run(memory, vm.program.inputAddress)
	result := make([]byte, vmStateSize)
	for index := 0; index < vmStateSize; index++ {
		result[index] = memory.read8(vm.program.outputAddress + uint64(index))
	}
	return result, nil
}
