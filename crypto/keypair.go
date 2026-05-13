package crypto

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"fmt"
	"math/big"

	"github.com/brianliu-sysu/x-chain/types"
)

type PrivateKey struct {
	*ecdsa.PrivateKey
}

type PublicKey struct {
	*ecdsa.PublicKey
}

type Signature struct {
	R, S *big.Int
}

func GeneratePrivateKey() *PrivateKey {
	privKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		panic(err)
	}
	return &PrivateKey{PrivateKey: privKey}
}

func (p *PrivateKey) PublicKey() *PublicKey {
	return &PublicKey{PublicKey: &p.PrivateKey.PublicKey}
}

func (p *PrivateKey) Sign(data []byte) (*Signature, error) {
	r, s, err := ecdsa.Sign(rand.Reader, p.PrivateKey, data[:])

	if err != nil {
		return nil, err
	}
	return &Signature{R: r, S: s}, nil
}

func (p *PublicKey) Address() types.Address {
	compressed := elliptic.MarshalCompressed(elliptic.P256(), p.PublicKey.X, p.PublicKey.Y)
	return types.Address(compressed[len(compressed)-20:])
}

func (s *Signature) Verify(data []byte, pubKey *PublicKey) error {
	ok := ecdsa.Verify(pubKey.PublicKey, data[:], s.R, s.S)
	if !ok {
		return fmt.Errorf("signature verification failed")
	}
	return nil
}
