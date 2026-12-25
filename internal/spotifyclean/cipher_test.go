package spotifyclean

import (
	"bytes"
	"encoding/hex"
	"testing"
)

const liveState = "065abca946c1e265af1249df5c95c59bd9fdbee972e1d364bbe7e3e11c88fb1cd1690db6ebe321e9c9b9099bc0fa3497" +
	"131ca93e5288386f4143ed0f2f5e3dd083a9ad7e83d29d8ad11edaa8167b16415dc7bbe672332bf7f5740f0530b5b1cb" +
	"c6764c7d88f562894db39ddf1b30dc085ae637d8d751592bc621a3c21500f1d9e83b6820f59ccf5d5d25adeb627d2bde" +
	"ca523e8e9c1739c79c7304b13febf299171297a3390bd4ca195ced598665d263f61dbf58049ad393dc934451489ebe16" +
	"fa209b6821653151bfb28f1523728bcd00f52a7184768ae1e1514607651cfad52c5412ba018f91e1c5bddedb4d2eeb87" +
	"7265473c13a7e20d2320509ffab535e63e897795a01eb308168defd1cabce8af739c7f39458b0bc85eccf7e4bbf56a6e" +
	"868a7a49374a96b42dd4b7d07059d35f42d73a5dd2fc55a4045874e364909b338560c0619d36631b11cbb2b88cc9aaae" +
	"6888ff84245c80a1b9c6a82bc10569d60f40d8da14bf250643f978f8924c9e1d001946fd186bf32a6c3f79b1b0f0edc4" +
	"02a9cfa6f126ee629a447c4f6db6d9ddea303d531a94df15071c21c398abe78e31f6e5a30edcfb675b29be0a387e096f" +
	"836610a5414e277d1f2fa203cefe994b52c732287651f481e9c25a347b5617e0ad9371cdf2d5ec3b0c48ac7522829757" +
	"f7f32348385dc5e6d4b4e106beb6579e63b7a17da6ec0546d2c0ccf08c6ca7a4d866a8ca7245a929245bbb686beb2b86" +
	"ba8b37ff1c0c7c854132c8fe59f8c283bf622edbf127f62dc74d642c42364c07d3fab911fdc3d74449219c5102ddcf0e" +
	"471f3c9a9261ceeebd4bad30ae3dc41ae07b7f5a403a0a706fe713deda17edc1df670b08aafb28e93ec610435073d069" +
	"5874fc1e6eea65b326a5ef208a7a5f6a99e30480e2849f0d6da35cb13fb59b9316d939331282e4b8904a1bab0318968e" +
	"2588f5bcaf75769dcdf994ac1d957e52d1cb54f2f4016079344f001581873bd62ab0c9a297914eb2e598227778561419" +
	"2f55898ddc31350971a05e0f53d58fe86cf22ccb4ec0b43c"

const liveKeystream = "4bfce931c223a01bb03b8546568042c8" +
	"2d438aa2ff3332261a03c5d0ba668b00" +
	"19fe600da68399cbd61ec36511d3b396" +
	"cc6439516d27962a2dd1d52055aa6293" +
	"47b02d07ddb592611b5f72e7c6064c35"

func cipherVector(t *testing.T, value string) []byte {
	t.Helper()
	data, err := hex.DecodeString(value)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func patternedInput(size int) []byte {
	data := make([]byte, size)
	for index := range data {
		data[index] = byte(index * 3)
	}
	return data
}

func liveContext(t *testing.T) []byte {
	t.Helper()
	context := make([]byte, cipherContextSize)
	copy(context[0xc:0xc+744], cipherVector(t, liveState))
	copy(context[0x2f4:0x304], cipherVector(t, liveKeystream[:32]))
	return context
}

func liveSeek(state *[744]byte, counter *[16]byte, block uint64) error {
	updated, err := seekCipherState(state[:], block)
	if err != nil {
		return err
	}
	copy(state[:], updated)
	blockTransform(state, counter)
	return nil
}

func liveTransform(state *[744]byte, counter *[16]byte) error {
	updated, err := transformCipherState(state[:])
	if err != nil {
		return err
	}
	copy(state[:], updated)
	blockTransform(state, counter)
	return nil
}

func TestCipherSequential(t *testing.T) {
	cipher, err := newCipher(liveContext(t), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	data := patternedInput(80)
	if err := cipher.decrypt(0, data); err != nil {
		t.Fatal(err)
	}
	keystream := cipherVector(t, liveKeystream)
	expected := patternedInput(80)
	for index := range expected {
		expected[index] ^= keystream[index]
	}
	if !bytes.Equal(data, expected) {
		t.Fatalf("output mismatch: got %x, expected %x", data, expected)
	}
	if cipher.currentBlock != 5 {
		t.Fatalf("current block is %d, expected 5", cipher.currentBlock)
	}
}

func TestCipherPartialBlock(t *testing.T) {
	cipher, err := newCipher(liveContext(t), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	before := cipher.context()
	data := patternedInput(5)
	if err := cipher.decrypt(3, data); err != nil {
		t.Fatal(err)
	}
	keystream := cipherVector(t, liveKeystream)
	expected := patternedInput(5)
	for index := range expected {
		expected[index] ^= keystream[3+index]
	}
	if !bytes.Equal(data, expected) {
		t.Fatalf("partial block mismatch: got %x, expected %x", data, expected)
	}
	if !bytes.Equal(cipher.context(), before) {
		t.Fatal("partial block unexpectedly changed the context")
	}
}

func TestCipherSeek(t *testing.T) {
	cipher, err := newCipher(liveContext(t), liveSeek, nil)
	if err != nil {
		t.Fatal(err)
	}
	keystream := cipherVector(t, liveKeystream)
	for block := uint64(1); block < 5; block++ {
		data := make([]byte, 16)
		if err := cipher.decrypt(block*16, data); err != nil {
			t.Fatal(err)
		}
		expected := keystream[block*16 : block*16+16]
		if !bytes.Equal(data, expected) {
			t.Fatalf("block %d mismatch: got %x, expected %x", block, data, expected)
		}
		if cipher.currentBlock != block+1 {
			t.Fatalf("current block is %d, expected %d", cipher.currentBlock, block+1)
		}
	}
}

func TestCipherTransformBoundary(t *testing.T) {
	cipher, err := newCipher(liveContext(t), nil, liveTransform)
	if err != nil {
		t.Fatal(err)
	}
	for step := 0; step < 62061; step++ {
		if err := cipher.advance(); err != nil {
			t.Fatalf("step %d: %v", step, err)
		}
	}
	seeked, err := seekCipherState(cipherVector(t, liveState), 62061)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(cipher.state[:], seeked) {
		t.Fatalf("transform boundary mismatch: got %x, expected %x", cipher.state[:16], seeked[:16])
	}
	if cipher.state[13] != 0x92 {
		t.Fatalf("state[13] is %#x, expected 0x92", cipher.state[13])
	}
}
