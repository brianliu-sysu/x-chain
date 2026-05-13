package crypto

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"math/big"

	"github.com/brianliu-sysu/x-chain/types"
)

type PrivateKey struct {
	*ecdsa.PrivateKey
}

type PublicKey []byte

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

func (p *PrivateKey) PublicKey() PublicKey {
	return elliptic.MarshalCompressed(elliptic.P256(), p.PrivateKey.PublicKey.X, p.PrivateKey.PublicKey.Y)
}

func (p *PrivateKey) Sign(data []byte) (*Signature, error) {
	r, s, err := ecdsa.Sign(rand.Reader, p.PrivateKey, data[:])

	if err != nil {
		return nil, err
	}
	return &Signature{R: r, S: s}, nil
}

func (p *PublicKey) Address() types.Address {
	return types.Address((*p)[:20])
}

func (s *Signature) Verify(pubKey PublicKey, data []byte) bool {
	x, y := elliptic.UnmarshalCompressed(elliptic.P256(), []byte(pubKey))
	key := &ecdsa.PublicKey{
		Curve: elliptic.P256(),
		X:     x,
		Y:     y,
	}

	return ecdsa.Verify(key, data[:], s.R, s.S)
}
