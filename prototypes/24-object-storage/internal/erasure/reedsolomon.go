package erasure

import (
	"errors"
	"fmt"
)

// Reed-Solomon erasure coding, "systematic" form.
//
// An object is cut into k data shards, and m parity shards are computed so
// that ANY k of the k+m shards are enough to rebuild everything.
//
// Think of it as linear algebra. The encoding matrix has k+m rows and k
// columns:
//
//	[ identity (k x k) ]   [d0]     [d0 .. dk-1]   data stored unchanged
//	[ Cauchy   (m x k) ] x [..]  =  [p0 .. pm-1]   parity
//	                       [dk-1]
//
// Losing shards means deleting rows. If any k remaining rows form an
// invertible matrix, multiply the k surviving shards by its inverse and the
// data comes back. A Cauchy matrix (entry = 1/(x_row + y_col), all x and y
// distinct) guarantees that EVERY such k x k selection is invertible.

type ReedSolomon struct {
	K, M   int
	matrix [][]byte // (K+M) rows x K columns
}

func NewReedSolomon(k, m int) (*ReedSolomon, error) {
	if k < 1 || m < 1 || k+m > 256 {
		return nil, fmt.Errorf("invalid code %d+%d", k, m)
	}
	mat := make([][]byte, k+m)
	for r := range mat {
		mat[r] = make([]byte, k)
		if r < k {
			mat[r][r] = 1
			continue
		}
		for c := 0; c < k; c++ {
			// x = r (>= k) and y = c (< k) never collide, so x^y != 0.
			mat[r][c] = gfInv(byte(r) ^ byte(c))
		}
	}
	return &ReedSolomon{K: k, M: m, matrix: mat}, nil
}

// Split cuts data into K equal shards (zero padded) and appends M parity shards.
func (rs *ReedSolomon) Split(data []byte) [][]byte {
	size := (len(data) + rs.K - 1) / rs.K
	shards := make([][]byte, rs.K+rs.M)
	for i := range shards {
		shards[i] = make([]byte, size)
		if i < rs.K && i*size < len(data) {
			copy(shards[i], data[i*size:])
		}
	}
	for p := rs.K; p < rs.K+rs.M; p++ {
		for c := 0; c < rs.K; c++ {
			mulAdd(shards[p], shards[c], rs.matrix[p][c])
		}
	}
	return shards
}

var ErrTooManyLost = errors.New("reed-solomon: fewer than k shards survive, data is lost")

// Reconstruct fills in the nil entries of shards in place.
func (rs *ReedSolomon) Reconstruct(shards [][]byte) error {
	var have []int
	size := 0
	for i, s := range shards {
		if s != nil && len(have) < rs.K {
			have = append(have, i)
			size = len(s)
		}
	}
	if len(have) < rs.K {
		return ErrTooManyLost
	}
	// Rows of the encoding matrix that produced the survivors, then invert.
	sub := make([][]byte, rs.K)
	for i, row := range have {
		sub[i] = append([]byte(nil), rs.matrix[row]...)
	}
	inv, err := invert(sub)
	if err != nil {
		return err
	}
	data := make([][]byte, rs.K)
	for d := 0; d < rs.K; d++ {
		if shards[d] != nil {
			data[d] = shards[d]
			continue
		}
		data[d] = make([]byte, size)
		for i, row := range have {
			mulAdd(data[d], shards[row], inv[d][i])
		}
	}
	copy(shards, data)
	for p := rs.K; p < rs.K+rs.M; p++ {
		if shards[p] == nil {
			shards[p] = make([]byte, size)
			for c := 0; c < rs.K; c++ {
				mulAdd(shards[p], shards[c], rs.matrix[p][c])
			}
		}
	}
	return nil
}

// invert computes the inverse of a square matrix by Gauss-Jordan elimination:
// apply row operations that turn m into the identity, and apply the same
// operations to an identity matrix, which becomes the inverse.
func invert(m [][]byte) ([][]byte, error) {
	n := len(m)
	inv := make([][]byte, n)
	for i := range inv {
		inv[i] = make([]byte, n)
		inv[i][i] = 1
	}
	for col := 0; col < n; col++ {
		pivot := col
		for pivot < n && m[pivot][col] == 0 {
			pivot++
		}
		if pivot == n {
			return nil, errors.New("reed-solomon: singular matrix")
		}
		m[col], m[pivot] = m[pivot], m[col]
		inv[col], inv[pivot] = inv[pivot], inv[col]
		f := gfInv(m[col][col])
		for j := 0; j < n; j++ {
			m[col][j] = gfMul(m[col][j], f)
			inv[col][j] = gfMul(inv[col][j], f)
		}
		for r := 0; r < n; r++ {
			if r != col && m[r][col] != 0 {
				c := m[r][col]
				mulAdd(m[r], m[col], c)
				mulAdd(inv[r], inv[col], c)
			}
		}
	}
	return inv, nil
}
