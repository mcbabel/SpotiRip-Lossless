package spotifyclean

import (
	"fmt"

	"github.com/mcbabel/SpotiRip-Lossless/internal/spotifyclean/native"
)

type Engine struct {
	cipher  *cipher
	entropy []byte
}

func New() (*Engine, error) {
	if err := native.Resources(); err != nil {
		return nil, err
	}
	return &Engine{}, nil
}

func (e *Engine) Derive(response []byte) ([]byte, error) {
	return native.Derive(response, e.entropy)
}

func (e *Engine) SetEntropy(data []byte) error {
	if len(data) == 0 {
		return fmt.Errorf("empty entropy input")
	}
	e.entropy = append([]byte(nil), data...)
	return nil
}

func (e *Engine) InitCipher(key []byte) error {
	state, err := deriveCipherState(key)
	if err != nil {
		return err
	}
	context := make([]byte, cipherContextSize)
	copy(context[0xc:0xc+len(state)], state)
	cipher, err := newCipher(context, e.seek, e.transform)
	if err != nil {
		return err
	}
	blockTransform(&cipher.state, &cipher.counter)
	e.cipher = cipher
	return nil
}

func (e *Engine) seek(state *[744]byte, counter *[16]byte, block uint64) error {
	updated, err := seekCipherState(state[:], block)
	if err != nil {
		return err
	}
	copy(state[:], updated)
	blockTransform(state, counter)
	return nil
}

func (e *Engine) transform(state *[744]byte, counter *[16]byte) error {
	updated, err := transformCipherState(state[:])
	if err != nil {
		return err
	}
	copy(state[:], updated)
	blockTransform(state, counter)
	return nil
}

func (e *Engine) Decrypt(offset uint64, data []byte) error {
	if e.cipher == nil {
		return fmt.Errorf("cipher is not initialized")
	}
	return e.cipher.decrypt(offset, data)
}

func (e *Engine) Close() {
	e.cipher = nil
}
