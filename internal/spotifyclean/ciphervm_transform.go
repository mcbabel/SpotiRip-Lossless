package spotifyclean

import (
	"encoding/binary"
	"fmt"
	"sync"
)

type cipherTransform struct {
	add1, xor1, mul1, mask1 uint32
	add2, xor2, mul2, mask2 uint32
	index                   uint8
	stateOffset             uint8
	tailOffset              uint16
	t1                      uint32
	t2                      []byte
	t3                      uint32
	t4                      []byte
}

var (
	transformOnce sync.Once
	transformData *cipherTransform
	transformErr  error
)

func loadTransform() (*cipherTransform, error) {
	transformOnce.Do(func() {
		data, err := decompressResource(transformResource)
		if err != nil {
			transformErr = fmt.Errorf("cipher transform: %w", err)
			return
		}
		if len(data) < 6 || string(data[:6]) != "SPCVT1" {
			transformErr = fmt.Errorf("cipher transform: invalid resource")
			return
		}
		offset := 6
		readU32 := func() uint32 {
			value := binary.LittleEndian.Uint32(data[offset:])
			offset += 4
			return value
		}
		record := &cipherTransform{}
		record.add1 = readU32()
		record.xor1 = readU32()
		record.mul1 = readU32()
		record.mask1 = readU32()
		record.add2 = readU32()
		record.xor2 = readU32()
		record.mul2 = readU32()
		record.mask2 = readU32()
		record.index = data[offset]
		record.stateOffset = data[offset+1]
		offset += 2
		record.tailOffset = binary.LittleEndian.Uint16(data[offset:])
		offset += 2
		if offset+4+1024+4+4096 > len(data) {
			transformErr = fmt.Errorf("cipher transform: truncated resource")
			return
		}
		record.t1 = binary.LittleEndian.Uint32(data[offset:])
		offset += 4
		record.t2 = data[offset : offset+1024]
		offset += 1024
		record.t3 = binary.LittleEndian.Uint32(data[offset:])
		offset += 4
		record.t4 = data[offset : offset+4096]
		transformData = record
	})
	return transformData, transformErr
}

// transformCipherState applies the extended transformation of the cipher state.
func transformCipherState(state []byte) ([]byte, error) {
	if len(state) != vmStateSize {
		return nil, fmt.Errorf("cipher state must be %d bytes", vmStateSize)
	}
	record, err := loadTransform()
	if err != nil {
		return nil, err
	}
	tail := uint32(state[record.tailOffset])
	first := uint32(state[record.stateOffset]) ^ record.t1
	index1 := (((first + record.add1) & 0xffffffff) ^ record.xor1) * record.mul1 & record.mask1
	mixed := (first + uint32(record.t2[index1])) & 0xff
	combined := mixed ^ tail
	second := (((combined & 0xff) + 1) & 0xff) ^ tail
	third := second ^ record.t3
	index2 := (((third + record.add2) & 0xffffffff) ^ record.xor2) * record.mul2 & record.mask2
	output := (third + uint32(record.t4[index2])) & 0xff
	result := make([]byte, len(state))
	copy(result, state)
	result[record.stateOffset] = byte(output)
	return result, nil
}
