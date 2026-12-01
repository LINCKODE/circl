package fourq

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"math/big"
	"testing"

	"github.com/linckode/circl/internal/conv"
	"github.com/linckode/circl/internal/test"
)

func (P *pointR1) random() {
	var k [Size]byte
	_, _ = rand.Read(k[:])
	P.ScalarBaseMult(&k)
}

func TestPoint(t *testing.T) {
	const testTimes = 1 << 10
	t.Run("IsOnCurve(ok)", func(t *testing.T) {
		var gen Point
		var goodGen pointR1
		gen.SetGenerator()
		gen.toR1(&goodGen)
		test.CheckOk(goodGen.IsOnCurve(), "valid point should pass", t)
	})

	t.Run("IsOnCurve(zero)", func(t *testing.T) {
		var allZeros pointR1
		test.CheckOk(!allZeros.IsOnCurve(), "invalid point should be detected", t)
	})

	t.Run("IsOnCurve(bad)", func(t *testing.T) {
		var badGen pointR1
		badGen.X = genX
		badGen.Y = genY
		test.CheckOk(!badGen.IsOnCurve(), "invalid point should be detected", t)
	})

	t.Run("IsEqual", func(t *testing.T) {
		var badGen pointR1
		badGen.X = genX
		badGen.Y = genY
		var gen Point
		var goodGen pointR1
		gen.SetGenerator()
		gen.toR1(&goodGen)
		test.CheckOk(!badGen.isEqual(&goodGen), "invalid point shouldn't match generator", t)
		test.CheckOk(!goodGen.isEqual(&badGen), "invalid point shouldn't match generator", t)
		test.CheckOk(goodGen.isEqual(&goodGen), "valid point should match generator", t)
		test.CheckOk(!badGen.isEqual(&badGen), "invalid point shouldn't match anything", t)
	})

	t.Run("isEqual(fail-w/random)", func(t *testing.T) {
		var badG pointR1
		badG.X = genX
		badG.Y = genY
		test.CheckOk(!badG.IsOnCurve(), "invalid point should be detected", t)

		var k [Size]byte
		var got, want pointR1
		for i := 0; i < testTimes; i++ {
			_, _ = rand.Read(k[:])
			got.ScalarMult(&k, &badG)
			want.random()
			if got.isEqual(&want) {
				test.ReportError(t, got, want, k)
			}
		}
	})
}

func TestPointAddition(t *testing.T) {
	const testTimes = 1 << 10
	var P, Q pointR1
	_16P := &pointR1{}
	S := &pointR2{}
	for i := 0; i < testTimes; i++ {
		P.random()
		_16P.copy(&P)
		S.FromR1(&P)
		// 16P = 2^4P
		for j := 0; j < 4; j++ {
			_16P.double()
		}
		// 16P = P+P...+P
		Q.SetIdentity()
		for j := 0; j < 16; j++ {
			Q.add(S)
		}
		got := _16P.isEqual(&Q)
		want := true
		if got != want {
			test.ReportError(t, got, want, P)
		}
	}
}

func TestOddMultiples(t *testing.T) {
	const testTimes = 1 << 10
	var P, Q, R pointR1
	var Tab [8]pointR2
	for i := 0; i < testTimes; i++ {
		P.random()
		// T = [1P, 3P, 5P, 7P, 9P, 11P, 13P, 15P]
		P.oddMultiples(&Tab)
		// Q = sum of all T[i] == 64P
		Q.SetIdentity()
		for j := range Tab {
			Q.add(&Tab[j])
		}
		// R = (2^6)P == 64P
		R = P
		for j := 0; j < 6; j++ {
			R.double()
		}
		got := Q.isEqual(&R)
		want := true
		if got != want {
			test.ReportError(t, got, want, P)
		}
	}
}

func TestScalarMult(t *testing.T) {
	const testTimes = 1 << 10
	var P, Q pointR1
	var k [Size]byte

	t.Run("0P=0", func(t *testing.T) {
		for i := 0; i < testTimes; i++ {
			P.random()
			Q.ScalarMult(&k, &P)
			got := Q.IsIdentity()
			want := true
			if got != want {
				test.ReportError(t, got, want, P)
			}
		}
	})
	t.Run("order*P=0", func(t *testing.T) {
		conv.BigInt2BytesLe(k[:], conv.Uint64Le2BigInt(orderGenerator[:]))
		for i := 0; i < testTimes; i++ {
			P.random()
			Q.ScalarMult(&k, &P)
			got := Q.IsIdentity()
			want := true
			if got != want {
				test.ReportError(t, got, want, P)
			}
		}
	})
	t.Run("cofactor*P=clear(P)", func(t *testing.T) {
		conv.BigInt2BytesLe(k[:], big.NewInt(392))
		for i := 0; i < testTimes; i++ {
			P.random()
			Q.ScalarMult(&k, &P)
			P.ClearCofactor()
			got := Q.isEqual(&P)
			want := true
			if got != want {
				test.ReportError(t, got, want, P)
			}
		}
	})
	t.Run("mult", func(t *testing.T) {
		var G Point
		G.SetGenerator()
		var gen pointR1
		G.toR1(&gen)
		for i := 0; i < testTimes; i++ {
			_, _ = rand.Read(k[:])
			P.ScalarMult(&k, &gen)
			Q.ScalarBaseMult(&k)
			got := Q.isEqual(&P)
			want := true
			if got != want {
				test.ReportError(t, got, want, k)
			}
		}
	})
	t.Run("mult-non_curve_point_issue", func(t *testing.T) {
		for i := 0; i < testTimes; i++ {
			_, _ = rand.Read(k[:])
			Q.random()
			P.ScalarMult(&k, &Q)
			if !P.IsOnCurve() {
				t.Fatalf("Point is not on curve: %X\n", P)
			}
		}
	})
	t.Run("unmarshal-faulty-point", func(t *testing.T) {
		// This test demonstrates that it is possible to find points which are unmarshalled
		// successfully, but are not on the curve.
		var marshalledPoint [Size]byte
		for i := 0; i < testTimes; i++ {
			_, _ = rand.Read(marshalledPoint[:])
			unmarshalledP := Point{}
			ok := unmarshalledP.Unmarshal(&marshalledPoint)
			isOnCurve := unmarshalledP.IsOnCurve()
			switch true {
			case ok && !isOnCurve:
				t.Fatalf("unmarshal ok, but not on curve: %v\n", unmarshalledP)
			case !ok && isOnCurve:
				t.Fatalf("unmarshal failed with a point on curve: %v\n", unmarshalledP)
			}
		}
	})
}

func TestDoubleScalarMult(t *testing.T) {

	want := "8cd1b92a5ee686eed483b2fc691a202ba09566e416a8774a2fca098075f2e774"

	var k = [32]byte{
		0x09, 0x58, 0x2b, 0xb4, 0x34, 0x9a, 0xfd, 0x1c,
		0x23, 0xa8, 0xba, 0x06, 0x19, 0x62, 0xfb, 0x34,
		0x35, 0x77, 0xe6, 0x77, 0x1e, 0x31, 0x5c, 0x21,
		0x81, 0x98, 0x87, 0x01, 0x6d, 0xdb, 0x84, 0x27,
	}

	var l = [32]byte{
		0xd1, 0x68, 0x56, 0xdc, 0x3d, 0xad, 0x5d, 0x45,
		0x6c, 0x7b, 0x5e, 0x51, 0x17, 0x22, 0xb7, 0xa6,
		0x90, 0x4b, 0x55, 0x76, 0x54, 0xbb, 0x2c, 0xca,
		0x33, 0xe8, 0x3e, 0x77, 0xc5, 0x34, 0xb4, 0xff,
	}

	P := Point{}
	P.SetGenerator()

	P.DoubleScalarMult(&k, &P, &l)

	encoded := [32]byte{}

	P.Marshal(&encoded)

	got := hex.EncodeToString(encoded[:])

	if got != want {
		test.ReportError(t, got, want, P)
	}

}

func TestScalar(t *testing.T) {
	const testTimes = 1 << 12
	var xx [5]uint64
	two256 := big.NewInt(1)
	two256.Lsh(two256, 256)
	two64 := big.NewInt(1)
	two64.Lsh(two64, 64)
	bigOrder := conv.Uint64Le2BigInt(orderGenerator[:])

	t.Run("subYdiv16", func(t *testing.T) {
		want := new(big.Int)
		for i := 0; i < testTimes; i++ {
			bigX, _ := rand.Int(rand.Reader, two256)
			conv.BigInt2Uint64Le(xx[:], bigX)
			x := xx
			bigY, _ := rand.Int(rand.Reader, two64)
			y := bigY.Int64()
			bigY.SetInt64(y)

			subYDiv16(&x, y)
			got := conv.Uint64Le2BigInt(x[:])

			want.Sub(bigX, bigY).Rsh(want, 4)

			if got.Cmp(want) != 0 {
				test.ReportError(t, got, want, bigX, y)
			}
		}
	})

	t.Run("div2subY", func(t *testing.T) {
		want := new(big.Int)
		for i := 0; i < testTimes; i++ {
			bigX, _ := rand.Int(rand.Reader, two256)
			conv.BigInt2Uint64Le(xx[:], bigX)
			x := xx
			bigY, _ := rand.Int(rand.Reader, two64)
			y := bigY.Int64()
			bigY.SetInt64(y)

			div2subY(&x, y)
			got := conv.Uint64Le2BigInt(x[:])

			want.Rsh(bigX, 1).Sub(want, bigY)

			if got.Cmp(want) != 0 {
				test.ReportError(t, got, want, bigX, y)
			}
		}
	})

	t.Run("condAddOrderN", func(t *testing.T) {
		for i := 0; i < testTimes; i++ {
			bigX, _ := rand.Int(rand.Reader, two256)
			conv.BigInt2Uint64Le(xx[:], bigX)
			x := xx

			condAddOrderN(&x)
			got := conv.Uint64Le2BigInt(x[:])

			want := bigX
			if want.Bit(0) == 0 {
				want.Add(want, bigOrder)
			}

			if got.Cmp(want) != 0 {
				test.ReportError(t, got, want, x)
			}
		}
	})

	t.Run("recode", func(t *testing.T) {
		var k [32]byte
		var d [65]int8
		got := new(big.Int)
		for i := 0; i < testTimes; i++ {
			_, _ = rand.Read(k[:])

			recodeScalar(&d, &k)
			got.SetInt64(0)
			for j := len(d) - 1; j >= 0; j-- {
				got.Lsh(got, 4).Add(got, big.NewInt(int64(d[j])))
			}

			want := conv.BytesLe2BigInt(k[:])
			if want.Bit(0) == 0 {
				want.Add(want, bigOrder)
			}

			if got.Cmp(want) != 0 {
				test.ReportError(t, got, want, k)
			}
		}
	})
}

func BenchmarkPoint(b *testing.B) {
	var P, R pointR1
	var Q pointR2
	var k [Size]byte

	_, _ = rand.Read(k[:])

	P.random()
	R.random()
	Q.FromR1(&R)
	R.random()

	b.Run("affine", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			P.ToAffine()
		}
	})
	b.Run("double", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			P.double()
		}
	})
	b.Run("add", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			P.add(&Q)
		}
	})
	b.Run("scmulBase", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			P.ScalarBaseMult(&k)
		}
	})
	b.Run("scmul", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			P.ScalarMult(&k, &R)
		}
	})
}

func TestIsWeak(t *testing.T) {
	var id, g Point
	id.SetIdentity()
	if !id.IsWeak() {
		t.Error("identity must be flagged weak")
	}
	g.SetGenerator()
	if g.IsWeak() {
		t.Error("generator (order r) must NOT be flagged weak")
	}
}

func TestIsWeak_LowOrderVectors(t *testing.T) {
	weak := []struct {
		name  string
		limbs [4]uint64
	}{
		{"identity (0,1) order 1", [4]uint64{1, 0, 0, 0}},
		{"NULL_ID (i,0) order 4", [4]uint64{0, 0, 0, 0}},
		{"(-i,0) order 4", [4]uint64{0, 0, 0, 0x8000000000000000}},
		{"(0,-1) order 2", [4]uint64{0xFFFFFFFFFFFFFFFE, 0x7FFFFFFFFFFFFFFF, 0, 0}},
	}
	for _, w := range weak {
		var b [Size]byte
		for i := 0; i < 4; i++ {
			binary.LittleEndian.PutUint64(b[i*8:], w.limbs[i])
		}
		var P Point
		// identity/NULL_ID may not round-trip through Unmarshal; construct as needed.
		if !P.Unmarshal(&b) {
			t.Fatalf("%s: failed to decode", w.name)
		}
		if !P.IsWeak() {
			t.Errorf("%s: must be flagged weak", w.name)
		}
	}
}

func TestIsWeak_NoFalsePositive(t *testing.T) {
	const testTimes = 1 << 12
	var k [Size]byte
	for i := 0; i < testTimes; i++ {
		_, _ = rand.Read(k[:])
		var P Point
		P.ScalarBaseMult(&k) // order r by construction
		if P.IsWeak() {
			t.Fatalf("false positive on valid key: %x", k)
		}
	}
}
