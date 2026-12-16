package cas

import (
	"math"
	"math/rand"
	"runtime"
	"sync/atomic"
)

func defaultRandom() float64 {
	return rand.Float64()
}

func jsAbs(x float64) float64 {
	return math.Abs(x)
}

func highWord(x float64) int32 {
	return int32(math.Float64bits(x) >> 32)
}

func lowWord(x float64) uint32 {
	return uint32(math.Float64bits(x))
}

func fromWords(high int32, low uint32) float64 {
	return math.Float64frombits(uint64(uint32(high))<<32 | uint64(low))
}

func withHighWord(x float64, high int32) float64 {
	return fromWords(high, lowWord(x))
}

func clearLowWord(x float64) float64 {
	return math.Float64frombits(math.Float64bits(x) &^ 0xffffffff)
}

const (
	expTwoM1000    = 9.33263618503218878990e-302
	expOverflow    = 7.09782712893383973096e+02
	expUnderflow   = -7.45133219101941108420e+02
	ln2High        = 6.93147180369123816490e-01
	ln2Low         = 1.90821492927058770002e-10
	inverseLn2     = 1.44269504088896338700e+00
	expP1          = 1.66666666666666019037e-01
	expP2          = -2.77777777770155933842e-03
	expP3          = 6.61375632143793436117e-05
	expP4          = -1.65339022054652515390e-06
	expP5          = 4.13813679705723846039e-08
	two54          = 1.80143985094819840000e+16
	logLg1         = 6.666666666666735130e-01
	logLg2         = 3.999999999940941908e-01
	logLg3         = 2.857142874366239149e-01
	logLg4         = 2.222219843214978396e-01
	logLg5         = 1.818357216161805012e-01
	logLg6         = 1.531383769920937332e-01
	logLg7         = 1.479819860511658591e-01
	sinS1          = -1.66666666666666324348e-01
	sinS2          = 8.33333333332248946124e-03
	sinS3          = -1.98412698298579493134e-04
	sinS4          = 2.75573137070700676789e-06
	sinS5          = -2.50507602534068634195e-08
	sinS6          = 1.58969099521155010221e-10
	cosC1          = 4.16666666666666019037e-02
	cosC2          = -1.38888888888741095749e-03
	cosC3          = 2.48015872894767294178e-05
	cosC4          = -2.75573143513906633035e-07
	cosC5          = 2.08757232129817482790e-09
	cosC6          = -1.13596475577881948265e-11
	piOver4        = 7.85398163397448278999e-01
	piOver4Low     = 3.06161699786838301793e-17
	twoTo24        = 1.67772160000000000000e+07
	twoToMinus24   = 5.96046447753906250000e-08
	inversePiOver2 = 6.36619772367581382433e-01
	piOver2Part1   = 1.57079632673412561417e+00
	piOver2Tail1   = 6.07710050650619224932e-11
	piOver2Part2   = 6.07710050630396597660e-11
	piOver2Tail2   = 2.02226624879595063154e-21
	piOver2Part3   = 2.02226624871116645580e-21
	piOver2Tail3   = 8.47842766036889956997e-32
	piOver2High    = 1.57079632679489655800e+00
	piOver2Low     = 6.12323399573676603587e-17
	piValue        = 3.14159265358979311600e+00
	asinP0         = 1.66666666666666657415e-01
	asinP1         = -3.25565818622400915405e-01
	asinP2         = 2.01212532134862925881e-01
	asinP3         = -4.00555345006794114027e-02
	asinP4         = 7.91534994289814532176e-04
	asinP5         = 3.47933107596021167570e-05
	asinQ1         = -2.40339491173441421878e+00
	asinQ2         = 2.02094576023350569471e+00
	asinQ3         = -6.88283971605453293030e-01
	asinQ4         = 7.70381505559019352791e-02
)

var tanT = [13]float64{
	3.33333333333334091986e-01,
	1.33333333333201242699e-01,
	5.39682539762260521377e-02,
	2.18694882948595424599e-02,
	8.86323982359930005737e-03,
	3.59207910759131235356e-03,
	1.45620945432529025516e-03,
	5.88041240820264096874e-04,
	2.46463134818469906812e-04,
	7.81794442939557092300e-05,
	7.14072491382608190305e-05,
	-1.85586374855275456654e-05,
	2.59073051863633712884e-05,
}

var atanHigh = [4]float64{
	4.63647609000806093515e-01,
	7.85398163397448278999e-01,
	9.82793723247329054082e-01,
	1.57079632679489655800e+00,
}

var atanLow = [4]float64{
	2.26987774529616870924e-17,
	3.06161699786838301793e-17,
	1.39033110312309984516e-17,
	6.12323399573676603587e-17,
}

var atanT = [11]float64{
	3.33333333333329318027e-01,
	-1.99999999998764832476e-01,
	1.42857142725034663711e-01,
	-1.11111104054623557880e-01,
	9.09088713343650656196e-02,
	-7.69187620504482999495e-02,
	6.66107313738753120669e-02,
	-5.83357013379057348645e-02,
	4.97687799461593236017e-02,
	-3.65315727442169155270e-02,
	1.62858201153657823623e-02,
}

var twoOverPi = [66]int32{
	0xA2F983, 0x6E4E44, 0x1529FC, 0x2757D1, 0xF534DD, 0xC0DB62, 0x95993C, 0x439041, 0xFE5163, 0xABDEBB, 0xC561B7,
	0x246E3A, 0x424DD2, 0xE00649, 0x2EEA09, 0xD1921C, 0xFE1DEB, 0x1CB129, 0xA73EE8, 0x8235F5, 0x2EBB44, 0x84E99C,
	0x7026B4, 0x5F7E41, 0x3991D6, 0x398353, 0x39F49C, 0x845F8B, 0xBDF928, 0x3B1FF8, 0x97FFDE, 0x05980F, 0xEF2F11,
	0x8B5A0A, 0x6D1F6D, 0x367ECF, 0x27CB09, 0xB74F46, 0x3F669E, 0x5FEA2D, 0x7527BA, 0xC7EBE5, 0xF17B3D, 0x0739F7,
	0x8A5292, 0xEA6BFB, 0x5FB11F, 0x8D5D08, 0x560330, 0x46FC7B, 0x6BABF0, 0xCFBC20, 0x9AF436, 0x1DA9E3, 0x91615E,
	0xE61B08, 0x659985, 0x5F14A0, 0x68408D, 0xFFD880, 0x4D7327, 0x310606, 0x1556CA, 0x73A8C9, 0x60E27B, 0xC08C6B,
}

var multiplesOfPiOver2High = [32]int32{
	0x3FF921FB, 0x400921FB, 0x4012D97C, 0x401921FB, 0x401F6A7A, 0x4022D97C, 0x4025FDBB, 0x402921FB,
	0x402C463A, 0x402F6A7A, 0x4031475C, 0x4032D97C, 0x40346B9C, 0x4035FDBB, 0x40378FDB, 0x403921FB,
	0x403AB41B, 0x403C463A, 0x403DD85A, 0x403F6A7A, 0x40407E4C, 0x4041475C, 0x4042106C, 0x4042D97C,
	0x4043A28C, 0x40446B9C, 0x404534AC, 0x4045FDBB, 0x4046C6CB, 0x40478FDB, 0x404858EB, 0x404921FB,
}

var piOver2Chunks = [8]float64{
	1.57079625129699707031e+00,
	7.54978941586159635335e-08,
	5.39030252995776476554e-15,
	3.28200341580791294123e-22,
	1.27065575308067607349e-28,
	1.22933308981111328932e-36,
	2.73370053816464559624e-44,
	2.16741683877804819444e-51,
}

const nativeFusedMath = runtime.GOARCH == "arm64" || runtime.GOARCH == "ppc64" || runtime.GOARCH == "ppc64le" || runtime.GOARCH == "s390x" || runtime.GOARCH == "riscv64"

var fusedMath atomic.Bool

func init() {
	fusedMath.Store(nativeFusedMath)
}

func mulAdd(a, b, c float64) float64 {
	if fusedMath.Load() {
		return math.FMA(a, b, c)
	}
	return float64(a*b) + c
}

func mulSub(a, b, c float64) float64 {
	if fusedMath.Load() {
		return math.FMA(a, b, -c)
	}
	return float64(a*b) - c
}

func subMul(c, a, b float64) float64 {
	if fusedMath.Load() {
		return math.FMA(-a, b, c)
	}
	return c - float64(a*b)
}

func horner(z float64, coefficients ...float64) float64 {
	last := len(coefficients) - 1
	result := coefficients[last]
	for i := last - 1; i >= 0; i-- {
		result = mulAdd(z, result, coefficients[i])
	}
	return result
}

func jsExp(x float64) float64 {
	var hi, lo float64
	var k int32
	hx := uint32(highWord(x))
	xsb := int32((hx >> 31) & 1)
	hx &= 0x7fffffff

	if hx >= 0x40862E42 {
		if hx >= 0x7ff00000 {
			if ((hx & 0xfffff) | lowWord(x)) != 0 {
				return x + x
			}
			if xsb == 0 {
				return x
			}
			return 0
		}
		if x > expOverflow {
			return math.Inf(1)
		}
		if x < expUnderflow {
			return 0
		}
	}

	if hx > 0x3fd62e42 {
		if hx < 0x3FF0A2B2 {
			if x == 1.0 {
				return math.E
			}
			if xsb == 0 {
				hi = x - ln2High
				lo = ln2Low
			} else {
				hi = x + ln2High
				lo = -ln2Low
			}
			k = 1 - xsb - xsb
		} else {
			half := 0.5
			if xsb != 0 {
				half = -0.5
			}
			k = int32(mulAdd(inverseLn2, x, half))
			t := float64(k)
			hi = subMul(x, t, ln2High)
			lo = float64(t * ln2Low)
		}
		x = hi - lo
	} else if hx < 0x3e300000 {
		return 1 + x
	} else {
		k = 0
	}

	t := float64(x * x)
	var twopk float64
	if k >= -1021 {
		twopk = fromWords(0x3ff00000+(k<<20), 0)
	} else {
		twopk = fromWords(0x3ff00000+((k+1000)<<20), 0)
	}
	c := subMul(x, t, horner(t, expP1, expP2, expP3, expP4, expP5))
	if k == 0 {
		return 1 - (float64(x*c)/(c-2.0) - x)
	}
	y := 1 - ((lo - float64(x*c)/(2.0-c)) - hi)
	if k >= -1021 {
		if k == 1024 {
			return float64(y*2.0) * fromWords(0x7fe00000, 0)
		}
		return y * twopk
	}
	return float64(y*twopk) * expTwoM1000
}

func jsLog(x float64) float64 {
	hx := highWord(x)
	lx := lowWord(x)

	var k int32
	if hx < 0x00100000 {
		if (uint32(hx&0x7fffffff) | lx) == 0 {
			return math.Inf(-1)
		}
		if hx < 0 {
			return math.NaN()
		}
		k -= 54
		x *= two54
		hx = highWord(x)
	}
	if hx >= 0x7ff00000 {
		return x + x
	}
	k += (hx >> 20) - 1023
	hx &= 0x000fffff
	i := (hx + 0x95f64) & 0x100000
	x = withHighWord(x, hx|(i^0x3ff00000))
	k += i >> 20
	f := x - 1.0
	if (0x000fffff & (2 + hx)) < 3 {
		if f == 0 {
			if k == 0 {
				return 0
			}
			dk := float64(k)
			return mulAdd(dk, ln2High, float64(dk*ln2Low))
		}
		r := float64(float64(f*f) * subMul(0.5, 0.33333333333333333, f))
		if k == 0 {
			return f - r
		}
		dk := float64(k)
		return mulSub(dk, ln2High, subMul(r, dk, ln2Low)-f)
	}
	s := f / (2.0 + f)
	dk := float64(k)
	z := float64(s * s)
	i = hx - 0x6147a
	w := float64(z * z)
	j := 0x6b851 - hx
	t1 := float64(w * horner(w, logLg2, logLg4, logLg6))
	t2 := float64(z * horner(w, logLg1, logLg3, logLg5, logLg7))
	i |= j
	r := t2 + t1
	if i > 0 {
		hfsq := float64(float64(0.5*f) * f)
		if k == 0 {
			return f - subMul(hfsq, s, hfsq+r)
		}
		return mulSub(dk, ln2High, (hfsq-mulAdd(s, hfsq+r, float64(dk*ln2Low)))-f)
	}
	if k == 0 {
		return subMul(f, s, f-r)
	}
	return mulSub(dk, ln2High, mulSub(s, f-r, float64(dk*ln2Low))-f)
}

func kernelSin(x, y float64, iy int) float64 {
	ix := highWord(x) & 0x7fffffff
	if ix < 0x3e400000 {
		if int32(x) == 0 {
			return x
		}
	}
	z := float64(x * x)
	v := float64(z * x)
	r := horner(z, sinS2, sinS3, sinS4, sinS5, sinS6)
	if iy == 0 {
		return mulAdd(v, mulAdd(z, r, sinS1), x)
	}
	return x - subMul(mulSub(z, mulSub(0.5, y, float64(v*r)), y), v, sinS1)
}

func kernelCos(x, y float64) float64 {
	ix := highWord(x) & 0x7fffffff
	if ix < 0x3e400000 {
		if int32(x) == 0 {
			return 1
		}
	}
	z := float64(x * x)
	r := float64(z * horner(z, cosC1, cosC2, cosC3, cosC4, cosC5, cosC6))
	if ix < 0x3FD33333 {
		return 1 - mulSub(0.5, z, mulSub(z, r, float64(x*y)))
	}
	var qx float64
	if ix > 0x3fe90000 {
		qx = 0.28125
	} else {
		qx = fromWords(ix-0x00200000, 0)
	}
	hz := mulSub(0.5, z, qx)
	a := 1 - qx
	return a - (hz - mulSub(z, r, float64(x*y)))
}

func kernelTan(x, y float64, iy int) float64 {
	hx := highWord(x)
	ix := hx & 0x7fffffff
	if ix < 0x3e300000 {
		if int32(x) == 0 {
			if ((uint32(ix) | lowWord(x)) | uint32(iy+1)) == 0 {
				return 1 / math.Abs(x)
			}
			if iy == 1 {
				return x
			}
			w := x + y
			z := clearLowWord(w)
			v := y - (z - x)
			a := -1 / w
			t := clearLowWord(a)
			s := mulAdd(t, z, 1)
			return mulAdd(a, mulAdd(t, v, s), t)
		}
	}
	if ix >= 0x3FE59428 {
		if hx < 0 {
			x = -x
			y = -y
		}
		z := piOver4 - x
		w := piOver4Low - y
		x = z + w
		y = 0.0
	}
	z := float64(x * x)
	w := float64(z * z)
	r := horner(w, tanT[1], tanT[3], tanT[5], tanT[7], tanT[9], tanT[11])
	v := float64(z * horner(w, tanT[2], tanT[4], tanT[6], tanT[8], tanT[10], tanT[12]))
	s := float64(z * x)
	r = mulAdd(z, mulAdd(s, r+v, y), y)
	r = mulAdd(tanT[0], s, r)
	w = x + r
	if ix >= 0x3FE59428 {
		v = float64(iy)
		sign := float64(1 - ((hx >> 30) & 2))
		return float64(sign * subMul(v, 2.0, x-(float64(w*w)/(w+v)-r)))
	}
	if iy == 1 {
		return w
	}
	z = clearLowWord(w)
	v = r - (z - x)
	a := -1.0 / w
	t := clearLowWord(a)
	s = mulAdd(t, z, 1.0)
	return mulAdd(a, mulAdd(t, v, s), t)
}

func kernelRemPiOver2(x []float64, e0 int, nx int) (int, float64, float64) {
	const jk = 4
	const jp = jk
	var iq [20]int32
	var f, fq, q [20]float64

	jx := nx - 1
	jv := (e0 - 3) / 24
	if jv < 0 {
		jv = 0
	}
	q0 := e0 - 24*(jv+1)

	j := jv - jx
	m := jx + jk
	for i := 0; i <= m; i++ {
		if j < 0 {
			f[i] = 0
		} else {
			f[i] = float64(twoOverPi[j])
		}
		j++
	}

	for i := 0; i <= jk; i++ {
		fw := 0.0
		for j := 0; j <= jx; j++ {
			fw += float64(x[j] * f[jx+i-j])
		}
		q[i] = fw
	}

	jz := jk
	var n int32
	var ih int32
	var z float64
	for {
		z = q[jz]
		i := 0
		for j := jz; j > 0; j-- {
			fw := float64(int32(float64(twoToMinus24 * z)))
			iq[i] = int32(z - float64(twoTo24*fw))
			z = q[j-1] + fw
			i++
		}

		z = math.Ldexp(z, q0)
		z -= float64(8.0 * math.Floor(float64(z*0.125)))
		n = int32(z)
		z -= float64(n)
		ih = 0
		if q0 > 0 {
			shifted := iq[jz-1] >> uint(24-q0)
			n += shifted
			iq[jz-1] -= shifted << uint(24-q0)
			ih = iq[jz-1] >> uint(23-q0)
		} else if q0 == 0 {
			ih = iq[jz-1] >> 23
		} else if z >= 0.5 {
			ih = 2
		}

		if ih > 0 {
			n++
			carry := int32(0)
			for i := 0; i < jz; i++ {
				value := iq[i]
				if carry == 0 {
					if value != 0 {
						carry = 1
						iq[i] = 0x1000000 - value
					}
				} else {
					iq[i] = 0xffffff - value
				}
			}
			if q0 > 0 {
				switch q0 {
				case 1:
					iq[jz-1] &= 0x7fffff
				case 2:
					iq[jz-1] &= 0x3fffff
				}
			}
			if ih == 2 {
				z = 1 - z
				if carry != 0 {
					z -= math.Ldexp(1, q0)
				}
			}
		}

		if z == 0 {
			accumulated := int32(0)
			for i := jz - 1; i >= jk; i-- {
				accumulated |= iq[i]
			}
			if accumulated == 0 {
				k := 1
				for iq[jk-k] == 0 {
					k++
				}
				for i := jz + 1; i <= jz+k; i++ {
					f[jx+i] = float64(twoOverPi[jv+i])
					fw := 0.0
					for j := 0; j <= jx; j++ {
						fw += float64(x[j] * f[jx+i-j])
					}
					q[i] = fw
				}
				jz += k
				continue
			}
		}
		break
	}

	if z == 0.0 {
		jz--
		q0 -= 24
		for iq[jz] == 0 {
			jz--
			q0 -= 24
		}
	} else {
		z = math.Ldexp(z, -q0)
		if z >= twoTo24 {
			fw := float64(int32(float64(twoToMinus24 * z)))
			iq[jz] = int32(z - float64(twoTo24*fw))
			jz++
			q0 += 24
			iq[jz] = int32(fw)
		} else {
			iq[jz] = int32(z)
		}
	}

	fw := math.Ldexp(1, q0)
	for i := jz; i >= 0; i-- {
		q[i] = float64(fw * float64(iq[i]))
		fw *= twoToMinus24
	}

	for i := jz; i >= 0; i-- {
		fw = 0.0
		for k := 0; k <= jp && k <= jz-i; k++ {
			fw += float64(piOver2Chunks[k] * q[i+k])
		}
		fq[jz-i] = fw
	}

	fw = 0.0
	for i := jz; i >= 0; i-- {
		fw += fq[i]
	}
	y0 := fw
	if ih != 0 {
		y0 = -fw
	}
	fw = fq[0] - fw
	for i := 1; i <= jz; i++ {
		fw += fq[i]
	}
	y1 := fw
	if ih != 0 {
		y1 = -fw
	}
	return int(n & 7), y0, y1
}

func remPiOver2(x float64) (int, float64, float64) {
	hx := highWord(x)
	ix := hx & 0x7fffffff
	if ix <= 0x3fe921fb {
		return 0, x, 0
	}
	if ix < 0x4002d97c {
		if hx > 0 {
			z := x - piOver2Part1
			if ix != 0x3ff921fb {
				y0 := z - piOver2Tail1
				return 1, y0, (z - y0) - piOver2Tail1
			}
			z -= piOver2Part2
			y0 := z - piOver2Tail2
			return 1, y0, (z - y0) - piOver2Tail2
		}
		z := x + piOver2Part1
		if ix != 0x3ff921fb {
			y0 := z + piOver2Tail1
			return -1, y0, (z - y0) + piOver2Tail1
		}
		z += piOver2Part2
		y0 := z + piOver2Tail2
		return -1, y0, (z - y0) + piOver2Tail2
	}
	if ix <= 0x413921fb {
		t := math.Abs(x)
		n := int32(mulAdd(t, inversePiOver2, 0.5))
		fn := float64(n)
		r := subMul(t, fn, piOver2Part1)
		w := float64(fn * piOver2Tail1)
		var y0 float64
		if n < 32 && ix != multiplesOfPiOver2High[n-1] {
			y0 = r - w
		} else {
			j := ix >> 20
			y0 = r - w
			i := j - ((highWord(y0) >> 20) & 0x7ff)
			if i > 16 {
				t = r
				w = float64(fn * piOver2Part2)
				r = t - w
				w = mulSub(fn, piOver2Tail2, (t-r)-w)
				y0 = r - w
				i = j - ((highWord(y0) >> 20) & 0x7ff)
				if i > 49 {
					t = r
					w = float64(fn * piOver2Part3)
					r = t - w
					w = mulSub(fn, piOver2Tail3, (t-r)-w)
					y0 = r - w
				}
			}
		}
		y1 := (r - y0) - w
		if hx < 0 {
			return int(-n), -y0, -y1
		}
		return int(n), y0, y1
	}
	if ix >= 0x7ff00000 {
		nan := x - x
		return 0, nan, nan
	}
	e0 := int((ix >> 20) - 1046)
	z := fromWords(ix-int32(e0<<20), lowWord(x))
	var tx [3]float64
	for i := 0; i < 2; i++ {
		tx[i] = float64(int32(z))
		z = float64((z - tx[i]) * twoTo24)
	}
	tx[2] = z
	nx := 3
	for tx[nx-1] == 0 {
		nx--
	}
	n, y0, y1 := kernelRemPiOver2(tx[:nx], e0, nx)
	if hx < 0 {
		return -n, -y0, -y1
	}
	return n, y0, y1
}

func jsSin(x float64) float64 {
	ix := highWord(x) & 0x7fffffff
	if ix <= 0x3fe921fb {
		return kernelSin(x, 0, 0)
	}
	if ix >= 0x7ff00000 {
		return math.NaN()
	}
	n, y0, y1 := remPiOver2(x)
	switch n & 3 {
	case 0:
		return kernelSin(y0, y1, 1)
	case 1:
		return kernelCos(y0, y1)
	case 2:
		return -kernelSin(y0, y1, 1)
	}
	return -kernelCos(y0, y1)
}

func jsCos(x float64) float64 {
	ix := highWord(x) & 0x7fffffff
	if ix <= 0x3fe921fb {
		return kernelCos(x, 0)
	}
	if ix >= 0x7ff00000 {
		return math.NaN()
	}
	n, y0, y1 := remPiOver2(x)
	switch n & 3 {
	case 0:
		return kernelCos(y0, y1)
	case 1:
		return -kernelSin(y0, y1, 1)
	case 2:
		return -kernelCos(y0, y1)
	}
	return kernelSin(y0, y1, 1)
}

func jsTan(x float64) float64 {
	ix := highWord(x) & 0x7fffffff
	if ix <= 0x3fe921fb {
		return kernelTan(x, 0, 1)
	}
	if ix >= 0x7ff00000 {
		return math.NaN()
	}
	n, y0, y1 := remPiOver2(x)
	return kernelTan(y0, y1, 1-((n&1)<<1))
}

func jsAtan(x float64) float64 {
	hx := highWord(x)
	ix := hx & 0x7fffffff
	var id int
	if ix >= 0x44100000 {
		if ix > 0x7ff00000 || (ix == 0x7ff00000 && lowWord(x) != 0) {
			return x + x
		}
		if hx > 0 {
			return atanHigh[3] + atanLow[3]
		}
		return -atanHigh[3] - atanLow[3]
	}
	if ix < 0x3fdc0000 {
		if ix < 0x3e200000 {
			return x
		}
		id = -1
	} else {
		x = math.Abs(x)
		if ix < 0x3ff30000 {
			if ix < 0x3fe60000 {
				id = 0
				x = mulSub(2.0, x, 1) / (2.0 + x)
			} else {
				id = 1
				x = (x - 1) / (x + 1)
			}
		} else {
			if ix < 0x40038000 {
				id = 2
				x = (x - 1.5) / mulAdd(1.5, x, 1)
			} else {
				id = 3
				x = -1.0 / x
			}
		}
	}
	z := float64(x * x)
	w := float64(z * z)
	s1 := float64(z * horner(w, atanT[0], atanT[2], atanT[4], atanT[6], atanT[8], atanT[10]))
	s2 := float64(w * horner(w, atanT[1], atanT[3], atanT[5], atanT[7], atanT[9]))
	if id < 0 {
		return subMul(x, x, s1+s2)
	}
	z = atanHigh[id] - (mulSub(x, s1+s2, atanLow[id]) - x)
	if hx < 0 {
		return -z
	}
	return z
}

func asinRational(t float64) (float64, float64) {
	p := float64(t * horner(t, asinP0, asinP1, asinP2, asinP3, asinP4, asinP5))
	q := horner(t, 1, asinQ1, asinQ2, asinQ3, asinQ4)
	return p, q
}

func jsAsin(x float64) float64 {
	hx := highWord(x)
	ix := hx & 0x7fffffff
	if ix >= 0x3ff00000 {
		if (uint32(ix-0x3ff00000) | lowWord(x)) == 0 {
			return mulAdd(x, piOver2High, float64(x*piOver2Low))
		}
		return math.NaN()
	}
	if ix < 0x3fe00000 {
		if ix < 0x3e400000 {
			return x
		}
		t := float64(x * x)
		p, q := asinRational(t)
		w := p / q
		return mulAdd(x, w, x)
	}
	w := 1 - math.Abs(x)
	t := float64(w * 0.5)
	p, q := asinRational(t)
	s := math.Sqrt(t)
	if ix >= 0x3FEF3333 {
		w = p / q
		t = piOver2High - mulSub(2.0, mulAdd(s, w, s), piOver2Low)
	} else {
		w = clearLowWord(s)
		c := subMul(t, w, w) / (s + w)
		r := p / q
		p = mulSub(float64(2.0*s), r, subMul(piOver2Low, 2.0, c))
		q = subMul(piOver4, 2.0, w)
		t = piOver4 - (p - q)
	}
	if hx > 0 {
		return t
	}
	return -t
}

func jsAcos(x float64) float64 {
	hx := highWord(x)
	ix := hx & 0x7fffffff
	if ix >= 0x3ff00000 {
		if (uint32(ix-0x3ff00000) | lowWord(x)) == 0 {
			if hx > 0 {
				return 0.0
			}
			return piValue + float64(2.0*piOver2Low)
		}
		return math.NaN()
	}
	if ix < 0x3fe00000 {
		if ix <= 0x3c600000 {
			return piOver2High + piOver2Low
		}
		z := float64(x * x)
		p, q := asinRational(z)
		r := p / q
		return piOver2High - (x - subMul(piOver2Low, r, x))
	}
	if hx < 0 {
		z := float64((1 + x) * 0.5)
		p, q := asinRational(z)
		s := math.Sqrt(z)
		r := p / q
		w := mulSub(r, s, piOver2Low)
		return subMul(piValue, 2.0, s+w)
	}
	z := float64((1 - x) * 0.5)
	s := math.Sqrt(z)
	df := clearLowWord(s)
	c := subMul(z, df, df) / (s + df)
	p, q := asinRational(z)
	r := p / q
	w := mulAdd(r, s, c)
	return float64(2.0 * (df + w))
}

func jsPow(x, y float64) float64 {
	hx := highWord(x)
	lx := lowWord(x)
	hy := highWord(y)
	ly := lowWord(y)
	ix := hx & 0x7fffffff
	iy := hy & 0x7fffffff

	if (uint32(iy) | ly) == 0 {
		return 1
	}

	if ix > 0x7ff00000 || (ix == 0x7ff00000 && lx != 0) || iy > 0x7ff00000 || (iy == 0x7ff00000 && ly != 0) {
		return math.NaN()
	}

	yisint := int32(0)
	if hx < 0 {
		if iy >= 0x43400000 {
			yisint = 2
		} else if iy >= 0x3ff00000 {
			k := (iy >> 20) - 0x3ff
			if k > 20 {
				j := ly >> uint(52-k)
				if (j << uint(52-k)) == ly {
					yisint = 2 - int32(j&1)
				}
			} else if ly == 0 {
				j := iy >> uint(20-k)
				if (j << uint(20-k)) == iy {
					yisint = 2 - (j & 1)
				}
			}
		}
	}

	if ly == 0 {
		if iy == 0x7ff00000 {
			if (uint32(ix-0x3ff00000) | lx) == 0 {
				return math.NaN()
			}
			if ix >= 0x3ff00000 {
				if hy >= 0 {
					return y
				}
				return 0
			}
			if hy < 0 {
				return -y
			}
			return 0
		}
		if iy == 0x3ff00000 {
			if hy < 0 {
				return 1 / x
			}
			return x
		}
		if hy == 0x40000000 {
			return x * x
		}
		if hy == 0x3fe00000 {
			if hx >= 0 {
				return math.Sqrt(x)
			}
		}
	}

	ax := math.Abs(x)
	if lx == 0 {
		if ix == 0x7ff00000 || ix == 0 || ix == 0x3ff00000 {
			z := ax
			if hy < 0 {
				z = 1 / z
			}
			if hx < 0 {
				if ((ix - 0x3ff00000) | yisint) == 0 {
					z = math.NaN()
				} else if yisint == 1 {
					z = -z
				}
			}
			return z
		}
	}

	n := (hx >> 31) + 1

	if (n | yisint) == 0 {
		return math.NaN()
	}

	result := powPositive(ax, y)
	if (n | (yisint - 1)) == 0 {
		return -result
	}
	return result
}
