package erasure

// Arithmetic in GF(2^8), the finite field with 256 elements.
//
// Reed-Solomon needs a number system where every byte can be added,
// multiplied and DIVIDED, and the result is still exactly one byte. Ordinary
// integers overflow and have no exact division; a finite field has both
// properties.
//
//   - Elements are bytes, read as polynomials over {0,1}: 0x53 = x^6+x^4+x+1.
//   - Addition is XOR (coefficients add modulo 2). Subtraction is also XOR.
//   - Multiplication is polynomial multiplication reduced modulo an
//     irreducible polynomial, here x^8+x^4+x^3+x^2+1 (0x11d).
//
// The number 2 (the polynomial "x") generates every non-zero element: its
// powers 2^0..2^254 are all distinct. So we build log/exp tables once and
// multiplication becomes "add the logarithms".

var (
	gfExp [510]byte // doubled so that logA+logB never needs a modulo
	gfLog [256]int
)

func init() {
	x := 1
	for i := 0; i < 255; i++ {
		gfExp[i] = byte(x)
		gfExp[i+255] = byte(x)
		gfLog[x] = i
		x <<= 1 // multiply by the generator
		if x&0x100 != 0 {
			x ^= 0x11d // reduce: keep the value inside 8 bits
		}
	}
}

func gfMul(a, b byte) byte {
	if a == 0 || b == 0 {
		return 0
	}
	return gfExp[gfLog[a]+gfLog[b]]
}

// gfInv returns the b with a*b = 1. Zero has no inverse; callers never ask.
func gfInv(a byte) byte {
	if a == 0 {
		panic("gf256: inverse of zero")
	}
	return gfExp[255-gfLog[a]]
}

// mulAdd does dst[i] ^= c*src[i], the inner loop of encoding and decoding.
// Production libraries do this with SIMD instructions, 32+ bytes at a time.
func mulAdd(dst, src []byte, c byte) {
	if c == 0 {
		return
	}
	var row [256]byte
	for v := range row {
		row[v] = gfMul(c, byte(v))
	}
	for i, v := range src {
		dst[i] ^= row[v]
	}
}
