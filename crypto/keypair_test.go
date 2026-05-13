package crypto

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestKeypairSignAndVerify(t *testing.T) {
	privKey := GeneratePrivateKey()
	pubKey := privKey.PublicKey()
	address := pubKey.Address()
	fmt.Println(address)

	data := []byte("hello world")
	sig, err := privKey.Sign(data)
	assert.NoError(t, err)
	assert.True(t, sig.Verify(pubKey, data))
}

func TestKeypairSignAndVerifyWithDifferentData(t *testing.T) {
	privKey := GeneratePrivateKey()
	pubKey := privKey.PublicKey()
	address := pubKey.Address()
	fmt.Println(address)

	data := []byte("hello world")
	sig, err := privKey.Sign(data)
	assert.NoError(t, err)
	assert.True(t, sig.Verify(pubKey, data))

	data = []byte("hello world 2")
	assert.False(t, sig.Verify(pubKey, data))
}
