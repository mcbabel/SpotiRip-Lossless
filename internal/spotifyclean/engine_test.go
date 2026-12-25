package spotifyclean

import (
	"bytes"
	"encoding/hex"
	"sync"
	"testing"
)

const (
	referenceResponse = "0a1014f2da22259bec7c2bd1aa4e3d70c5011204b8c1648f"
	secondResponse    = "0a10ffab10fbd495f27dc23a818acd1773aa12047089d549"
	referenceKey      = "5bb81c9c5bf46703b0be1018cc567efe10ee6a204f30d36601000000"
	secondKey         = "5bb81c9c5bf46703826d0db3bbcaa4592e0aa3731ed3624301000000"
	liveReferenceKey  = "897abeb1384952515089d711e4690432d7206a3b395af57401000000"
	referenceVector   = "8b2c7c89bfd78d6b11c4173782b86cf5cf03130b1ab156d0931068749c38aae5d4c8c16c336c09637b5d44d11bae8e4dceb33368e1f4d6c0ac072753c4b5f9e4"
)

func responseVector(t *testing.T, value string) []byte {
	t.Helper()
	data, err := hex.DecodeString(value)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func decryptReference(t *testing.T, engine *Engine, offset uint64, size int, expectedHex string) {
	t.Helper()
	data := patternedInput(size)
	if err := engine.Decrypt(offset, data); err != nil {
		t.Fatal(err)
	}
	expected := cipherVector(t, expectedHex)
	if !bytes.Equal(data, expected) {
		t.Fatalf("offset %d mismatch: got %x, expected %x", offset, data, expected)
	}
}

func TestEngineReference(t *testing.T) {
	engine, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer engine.Close()
	key, err := engine.Derive(responseVector(t, referenceResponse))
	if err != nil {
		t.Fatal(err)
	}
	expectedKey := cipherVector(t, referenceKey)
	if !bytes.Equal(key, expectedKey) {
		t.Fatalf("key mismatch: got %x, expected %x", key, expectedKey)
	}
	if err := engine.InitCipher(key); err != nil {
		t.Fatal(err)
	}
	decryptReference(t, engine, 0, 64, "4bffef38ce2cb20ea8209b6772a768e51d70bc9bc30c706352488b81ee31d15d799d0664caecebbeae65bde49554391b5cf7afc8f1b8348f857a7b91e11dd82e")
	decryptReference(t, engine, 256, 64, referenceVector)
	decryptReference(t, engine, 64, 32, "47b32b0ed1ba807403446cc6e221661860b6b28d85b2b0d5d2197af30157182b")
	decryptReference(t, engine, 67, 29, "07deb39b6d144d67ffdd186d1177afa9848abbcbaca51071ea1e4e1322")
}

func TestEngineSecondResponse(t *testing.T) {
	engine, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer engine.Close()
	key, err := engine.Derive(responseVector(t, secondResponse))
	if err != nil {
		t.Fatal(err)
	}
	expectedKey := cipherVector(t, secondKey)
	if !bytes.Equal(key, expectedKey) {
		t.Fatalf("key mismatch: got %x, expected %x", key, expectedKey)
	}
}

func TestEngineLiveKeyEquivalence(t *testing.T) {
	live, err := deriveCipherState(cipherVector(t, liveReferenceKey))
	if err != nil {
		t.Fatal(err)
	}
	product, err := deriveCipherState(cipherVector(t, referenceKey))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(live, product) {
		t.Fatal("the product key does not reproduce the live cipher state")
	}
	if !bytes.Equal(product, cipherVector(t, liveState)) {
		t.Fatal("the reference state does not match the live state")
	}
}

func TestEngineEntropyIndependence(t *testing.T) {
	engine, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer engine.Close()
	response := responseVector(t, referenceResponse)
	if err := engine.SetEntropy(cipherVector(t, "67a9a399a3d1a2eef3d3cc6e")); err != nil {
		t.Fatal(err)
	}
	first, err := engine.Derive(response)
	if err != nil {
		t.Fatal(err)
	}
	if err := engine.SetEntropy(cipherVector(t, "00112233445566778899aabb")); err != nil {
		t.Fatal(err)
	}
	second, err := engine.Derive(response)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(first, second) {
		t.Fatal("two entropy values produced the same key")
	}
	firstState, err := deriveCipherState(first)
	if err != nil {
		t.Fatal(err)
	}
	secondState, err := deriveCipherState(second)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(firstState, secondState) {
		t.Fatal("the cipher state depends on the entropy")
	}
}

func TestEngineRepeatedDerive(t *testing.T) {
	engine, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer engine.Close()
	response := responseVector(t, referenceResponse)
	first, err := engine.Derive(response)
	if err != nil {
		t.Fatal(err)
	}
	second, err := engine.Derive(response)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatalf("repeated derivation differs: %x != %x", first, second)
	}
}

func TestEngineConcurrent(t *testing.T) {
	response := responseVector(t, referenceResponse)
	expected := cipherVector(t, referenceVector)
	var wait sync.WaitGroup
	failures := make(chan string, 4)
	for range 4 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			engine, err := New()
			if err != nil {
				failures <- err.Error()
				return
			}
			defer engine.Close()
			key, err := engine.Derive(response)
			if err != nil {
				failures <- err.Error()
				return
			}
			if err := engine.InitCipher(key); err != nil {
				failures <- err.Error()
				return
			}
			data := patternedInput(64)
			if err := engine.Decrypt(256, data); err != nil {
				failures <- err.Error()
				return
			}
			if !bytes.Equal(data, expected) {
				failures <- "concurrent cipher output mismatch"
			}
		}()
	}
	wait.Wait()
	close(failures)
	for failure := range failures {
		t.Error(failure)
	}
}
