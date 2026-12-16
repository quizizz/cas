package cas

import (
	"math"
	"math/big"
	"math/bits"
	"sync"
)

const (
	powExactBitLimit = 8192
	powMaxPrecision  = 8192
)

func decomposeFloat(value float64) (uint64, int) {
	fraction, exponent := math.Frexp(value)
	mantissa := uint64(math.Ldexp(fraction, 53))
	exponent -= 53
	shift := bits.TrailingZeros64(mantissa)
	return mantissa >> uint(shift), exponent + shift
}

func perfectSquareRoot(value uint64) (uint64, bool) {
	root := uint64(math.Sqrt(float64(value)))
	for root*root > value {
		root--
	}
	for (root+1)*(root+1) <= value {
		root++
	}
	return root, root*root == value
}

func roundExactPower(mantissa uint64, exponent int, power int64) float64 {
	magnitude := power
	if magnitude < 0 {
		magnitude = -magnitude
	}
	scaled := new(big.Int).Exp(new(big.Int).SetUint64(mantissa), big.NewInt(magnitude), nil)
	shift := int64(exponent) * magnitude
	if power > 0 {
		precision := uint(scaled.BitLen())
		if precision < 64 {
			precision = 64
		}
		value := new(big.Float).SetPrec(precision).SetInt(scaled)
		value.SetMantExp(value, int(shift))
		result, _ := value.Float64()
		return result
	}
	numerator := big.NewInt(1)
	denominator := scaled
	if shift > 0 {
		denominator = new(big.Int).Lsh(scaled, uint(shift))
	} else if shift < 0 {
		numerator = new(big.Int).Lsh(numerator, uint(-shift))
	}
	result, _ := new(big.Rat).SetFrac(numerator, denominator).Float64()
	return result
}

var (
	ln2CacheLock sync.Mutex
	ln2Cache     = map[uint]*big.Float{}
)

func bigAtanhSeries(t *big.Float, precision uint) *big.Float {
	square := new(big.Float).SetPrec(precision).Mul(t, t)
	term := new(big.Float).SetPrec(precision).Set(t)
	sum := new(big.Float).SetPrec(precision).Set(t)
	quotient := new(big.Float).SetPrec(precision)
	threshold := sum.MantExp(nil) - int(precision) - 8
	for divisor := int64(3); ; divisor += 2 {
		term.Mul(term, square)
		if term.Sign() == 0 || term.MantExp(nil) < threshold {
			break
		}
		quotient.Quo(term, new(big.Float).SetPrec(precision).SetInt64(divisor))
		sum.Add(sum, quotient)
	}
	return sum
}

func bigLn2(precision uint) *big.Float {
	ln2CacheLock.Lock()
	defer ln2CacheLock.Unlock()
	if cached, ok := ln2Cache[precision]; ok {
		return cached
	}
	third := new(big.Float).SetPrec(precision).Quo(big.NewFloat(1).SetPrec(precision), big.NewFloat(3).SetPrec(precision))
	value := bigAtanhSeries(third, precision)
	value.Mul(value, big.NewFloat(2).SetPrec(precision))
	ln2Cache[precision] = value
	return value
}

func bigLog(value float64, precision uint) *big.Float {
	fraction, exponent := math.Frexp(value)
	if fraction < math.Sqrt2/2 {
		fraction *= 2
		exponent--
	}
	m := new(big.Float).SetPrec(precision).SetFloat64(fraction)
	one := new(big.Float).SetPrec(precision).SetInt64(1)
	numerator := new(big.Float).SetPrec(precision).Sub(m, one)
	denominator := new(big.Float).SetPrec(precision).Add(m, one)
	t := new(big.Float).SetPrec(precision).Quo(numerator, denominator)
	result := bigAtanhSeries(t, precision)
	result.Mul(result, new(big.Float).SetPrec(precision).SetInt64(2))
	if exponent != 0 {
		scaled := new(big.Float).SetPrec(precision).Mul(bigLn2(precision), new(big.Float).SetPrec(precision).SetInt64(int64(exponent)))
		result.Add(result, scaled)
	}
	return result
}

func bigExp(value *big.Float, precision uint) *big.Float {
	ln2 := bigLn2(precision)
	ratio := new(big.Float).SetPrec(precision).Quo(value, ln2)
	approximate, _ := ratio.Float64()
	k := int64(math.Floor(approximate + 0.5))
	reduced := new(big.Float).SetPrec(precision).Mul(ln2, new(big.Float).SetPrec(precision).SetInt64(k))
	reduced.Sub(value, reduced)

	const halvings = 8
	reduced.SetMantExp(reduced, -halvings)

	sum := new(big.Float).SetPrec(precision).SetInt64(1)
	term := new(big.Float).SetPrec(precision).SetInt64(1)
	threshold := -int(precision) - 8
	for divisor := int64(1); ; divisor++ {
		term.Mul(term, reduced)
		term.Quo(term, new(big.Float).SetPrec(precision).SetInt64(divisor))
		if term.Sign() == 0 || term.MantExp(nil) < threshold {
			break
		}
		sum.Add(sum, term)
	}
	for i := 0; i < halvings; i++ {
		sum.Mul(sum, sum)
	}
	return sum.SetMantExp(sum, int(k))
}

func powByRefinement(base, exponent float64) float64 {
	var last float64
	for precision := uint(128); precision <= powMaxPrecision; precision *= 2 {
		working := precision + 64
		logarithm := bigLog(base, working)
		product := new(big.Float).SetPrec(working).Mul(logarithm, new(big.Float).SetPrec(working).SetFloat64(exponent))
		value := bigExp(product, working)

		margin := new(big.Float).SetPrec(working).SetMantExp(value, -int(precision))
		lower := new(big.Float).SetPrec(working).Sub(value, margin)
		upper := new(big.Float).SetPrec(working).Add(value, margin)
		low, _ := lower.Float64()
		high, _ := upper.Float64()
		if low == high {
			return low
		}
		last, _ = value.Float64()
	}
	return last
}

func powPositive(base, exponent float64) float64 {
	estimate := exponent * math.Log2(base)
	if estimate > 1100 {
		return math.Inf(1)
	}
	if estimate < -1200 {
		return 0
	}

	mantissa, baseExponent := decomposeFloat(base)

	if mantissa == 1 {
		product := new(big.Float).SetPrec(128).Mul(
			new(big.Float).SetPrec(128).SetInt64(int64(baseExponent)),
			new(big.Float).SetPrec(128).SetFloat64(exponent),
		)
		if product.IsInt() {
			shift, _ := product.Int64()
			return math.Ldexp(1, int(shift))
		}
		return powByRefinement(base, exponent)
	}

	if exponent == math.Trunc(exponent) {
		if math.Abs(exponent) <= powExactBitLimit && float64(bits.Len64(mantissa))*math.Abs(exponent) <= powExactBitLimit {
			return roundExactPower(mantissa, baseExponent, int64(exponent))
		}
		return powByRefinement(base, exponent)
	}

	fraction, exponentScale := math.Frexp(exponent)
	numerator := int64(math.Ldexp(fraction, 53))
	exponentScale -= 53
	trailing := bits.TrailingZeros64(uint64(numerator))
	numerator >>= uint(trailing)
	exponentScale += trailing
	rootDepth := -exponentScale

	if rootDepth >= 1 && rootDepth <= 5 && baseExponent%(1<<uint(rootDepth)) == 0 {
		root := mantissa
		perfect := true
		for i := 0; i < rootDepth && perfect; i++ {
			root, perfect = perfectSquareRoot(root)
		}
		if perfect {
			magnitude := numerator
			if magnitude < 0 {
				magnitude = -magnitude
			}
			if magnitude <= powExactBitLimit && int64(bits.Len64(root))*magnitude <= powExactBitLimit {
				return roundExactPower(root, baseExponent/(1<<uint(rootDepth)), numerator)
			}
		}
	}

	return powByRefinement(base, exponent)
}
