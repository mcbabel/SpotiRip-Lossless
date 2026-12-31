package native

/*
#cgo CFLAGS: -O3 -I${SRCDIR}
#cgo CXXFLAGS: -O3 -std=c++17 -I${SRCDIR}
#cgo linux LDFLAGS: -static-libgcc -Wl,-Bstatic -lstdc++ -Wl,-Bdynamic -lm
#cgo darwin LDFLAGS: -lc++ -lm
#cgo windows LDFLAGS: -static-libgcc -Wl,-Bstatic -lstdc++ -Wl,-Bstatic -lwinpthread -Wl,-Bdynamic -lm
#include "pcode_runtime.h"
*/
import "C"

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"fmt"
	"io"
	"sync"
	"unsafe"
)

//go:embed program.bin.gz
var compressedProgram []byte

//go:embed initial-memory.bin.gz
var compressedMemory []byte

var (
	resourcesOnce sync.Once
	program       []byte
	memory        []byte
	resourcesErr  error
	deriveMutex   sync.Mutex
)

func decompress(data []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	return io.ReadAll(reader)
}

func resources() ([]byte, []byte, error) {
	resourcesOnce.Do(func() {
		if program, resourcesErr = decompress(compressedProgram); resourcesErr != nil {
			resourcesErr = fmt.Errorf("operation program: %w", resourcesErr)
			return
		}
		if memory, resourcesErr = decompress(compressedMemory); resourcesErr != nil {
			resourcesErr = fmt.Errorf("memory image: %w", resourcesErr)
		}
	})
	return program, memory, resourcesErr
}

func Resources() error {
	_, _, err := resources()
	return err
}

func Derive(response []byte, entropy []byte) ([]byte, error) {
	if len(response) != 24 {
		return nil, fmt.Errorf("expected a 24-byte PlayPlay response")
	}
	programData, memoryData, err := resources()
	if err != nil {
		return nil, err
	}
	deriveMutex.Lock()
	defer deriveMutex.Unlock()
	errorBuffer := make([]C.char, 512)
	runtime := C.clean_open(
		unsafe.Pointer(&programData[0]), C.size_t(len(programData)),
		unsafe.Pointer(&memoryData[0]), C.size_t(len(memoryData)),
		&errorBuffer[0], C.size_t(len(errorBuffer)),
	)
	if runtime == nil {
		return nil, fmt.Errorf("clean-room runtime: %s", C.GoString(&errorBuffer[0]))
	}
	defer C.clean_close(runtime)
	if len(entropy) > 0 {
		if C.clean_set_entropy(runtime, unsafe.Pointer(&entropy[0]), C.size_t(len(entropy))) != 0 {
			return nil, fmt.Errorf("entropy: %s", C.GoString(C.clean_error(runtime)))
		}
	}
	result := make([]byte, 28)
	if C.clean_derive(runtime, unsafe.Pointer(&response[0]), C.size_t(len(response)), (*C.uint8_t)(unsafe.Pointer(&result[0]))) != 0 {
		return nil, fmt.Errorf("PlayPlay: %s", C.GoString(C.clean_error(runtime)))
	}
	return result, nil
}
