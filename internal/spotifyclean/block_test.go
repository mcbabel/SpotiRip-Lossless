package spotifyclean

import (
	"testing"
)

func TestBlockTransformReference(t *testing.T) {
	stateData := cipherVector(t, liveState)
	expected := cipherVector(t, "4bfce931c223a01bb03b8546568042c8")
	var state [744]byte
	copy(state[:], stateData)
	var out [16]byte
	blockTransform(&state, &out)
	if string(out[:]) != string(expected) {
		t.Fatalf("counter mismatch: got %x, expected %x", out, expected)
	}
}
