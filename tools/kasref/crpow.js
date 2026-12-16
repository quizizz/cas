var nativePow = Math.pow;
var view = new DataView(new ArrayBuffer(8));

function powerOfTwo(exponent) {
    view.setUint32(0, (exponent + 1023) << 20);
    view.setUint32(4, 0);
    return view.getFloat64(0);
}

function ldexp(value, exponent) {
    while (exponent < -1000) {
        value *= powerOfTwo(-1000);
        exponent += 1000;
    }
    while (exponent > 1000) {
        value *= powerOfTwo(1000);
        exponent -= 1000;
    }
    return value * powerOfTwo(exponent);
}

function decompose(value) {
    view.setFloat64(0, value);
    var high = view.getUint32(0);
    var low = view.getUint32(4);
    var biased = (high >>> 20) & 0x7ff;
    var mantissa = (BigInt(high & 0xfffff) << 32n) | BigInt(low);
    var exponent;
    if (biased === 0) {
        exponent = -1074;
    } else {
        mantissa |= 1n << 52n;
        exponent = biased - 1075;
    }
    while ((mantissa & 1n) === 0n) {
        mantissa >>= 1n;
        exponent++;
    }
    return { mantissa: mantissa, exponent: exponent };
}

function bitLength(value) {
    return value.toString(2).length;
}

function roundToDouble(value, exponent) {
    if (value <= 0n) {
        return 0;
    }
    var length = bitLength(value);
    var top = length + exponent;
    var precision = 53;
    if (top - 1 < -1022) {
        precision = top + 1074;
    }
    if (precision < 0) {
        return 0;
    }
    var shift = length - precision;
    if (shift <= 0) {
        return ldexp(Number(value), exponent);
    }
    var quotient = value >> BigInt(shift);
    var remainder = value & ((1n << BigInt(shift)) - 1n);
    var half = 1n << BigInt(shift - 1);
    if (remainder > half || (remainder === half && (quotient & 1n) === 1n)) {
        quotient += 1n;
    }
    return ldexp(Number(quotient), exponent + shift);
}

function exactPower(mantissa, exponent, power) {
    var magnitude = power < 0n ? -power : power;
    var scaled = mantissa ** magnitude;
    var shift = exponent * Number(magnitude);
    if (power > 0n) {
        return roundToDouble(scaled, shift);
    }
    var extra = bitLength(scaled) + 120;
    var numerator = 1n << BigInt(extra);
    var quotient = numerator / scaled;
    var resultExponent = -shift - extra;
    if (numerator % scaled !== 0n) {
        quotient = (quotient << 1n) | 1n;
        resultExponent -= 1;
    }
    return roundToDouble(quotient, resultExponent);
}

function integerSquareRoot(value) {
    if (value < 2n) {
        return value;
    }
    var estimate = 1n << BigInt((bitLength(value) + 1) >> 1);
    for (;;) {
        var next = (estimate + value / estimate) >> 1n;
        if (next >= estimate) {
            return estimate;
        }
        estimate = next;
    }
}

function atanhSeries(t, bits) {
    var square = (t * t) >> bits;
    var term = t;
    var sum = t;
    for (var divisor = 3n; ; divisor += 2n) {
        term = (term * square) >> bits;
        if (term === 0n || term === -1n) {
            return sum;
        }
        sum += term / divisor;
    }
}

var ln2Cache = {};

function ln2(working) {
    if (!ln2Cache[working]) {
        var bits = BigInt(working);
        ln2Cache[working] = 2n * atanhSeries((1n << bits) / 3n, bits);
    }
    return ln2Cache[working];
}

function refine(base, exponentValue) {
    var x = decompose(base);
    var y = decompose(Math.abs(exponentValue));
    var negative = exponentValue < 0;
    var yMagnitude = Math.max(0, bitLength(y.mantissa) + y.exponent);
    var length = bitLength(x.mantissa);
    var k = length + x.exponent;
    var last = 0;
    for (var precision = 128; precision <= 8192; precision *= 2) {
        var working = precision + 96 + yMagnitude;
        var bits = BigInt(working);
        var one = 1n << bits;
        var fraction = x.mantissa << BigInt(working - length);
        var binaryExponent = k;
        if (fraction * fraction < (one * one) >> 1n) {
            fraction <<= 1n;
            binaryExponent -= 1;
        }
        var t = ((fraction - one) << bits) / (fraction + one);
        var logarithm = 2n * atanhSeries(t, bits) + BigInt(binaryExponent) * ln2(working);

        var product = logarithm * y.mantissa;
        if (y.exponent >= 0) {
            product <<= BigInt(y.exponent);
        } else {
            product >>= BigInt(-y.exponent);
        }
        if (negative) {
            product = -product;
        }

        var log2 = ln2(working);
        var scale = (2n * product + log2) / (2n * log2);
        if ((2n * product + log2) < 0n && (2n * product + log2) % (2n * log2) !== 0n) {
            scale -= 1n;
        }
        var reduced = (product - scale * log2) >> 8n;

        var sum = one;
        var term = one;
        for (var divisor = 1n; ; divisor += 1n) {
            term = ((term * reduced) >> bits) / divisor;
            if (term === 0n || term === -1n) {
                break;
            }
            sum += term;
        }
        for (var i = 0; i < 8; i++) {
            sum = (sum * sum) >> bits;
        }

        var margin = sum >> BigInt(precision);
        var resultExponent = Number(scale) - working;
        var low = roundToDouble(sum - margin, resultExponent);
        var high = roundToDouble(sum + margin, resultExponent);
        if (low === high) {
            return low;
        }
        last = roundToDouble(sum, resultExponent);
    }
    return last;
}

function powPositive(base, exponentValue) {
    var estimate = exponentValue * Math.log2(base);
    if (estimate > 1100) {
        return Infinity;
    }
    if (estimate < -1200) {
        return 0;
    }

    var x = decompose(base);
    var y = decompose(Math.abs(exponentValue));
    var numerator = exponentValue < 0 ? -y.mantissa : y.mantissa;
    var magnitude = y.mantissa;

    if (x.mantissa === 1n) {
        var scaled = BigInt(x.exponent) * numerator;
        if (y.exponent >= 0) {
            return ldexp(1, Number(scaled << BigInt(y.exponent)));
        }
        var divisor = 1n << BigInt(-y.exponent);
        if (scaled % divisor === 0n) {
            return ldexp(1, Number(scaled / divisor));
        }
        return refine(base, exponentValue);
    }

    if (y.exponent >= 0) {
        var whole = Math.abs(exponentValue);
        if (whole <= 8192 && bitLength(x.mantissa) * whole <= 8192) {
            return exactPower(x.mantissa, x.exponent, BigInt(exponentValue));
        }
        return refine(base, exponentValue);
    }

    var depth = -y.exponent;
    if (depth >= 1 && depth <= 5 && x.exponent % (1 << depth) === 0) {
        var root = x.mantissa;
        var perfect = true;
        for (var i = 0; i < depth && perfect; i++) {
            var candidate = integerSquareRoot(root);
            perfect = candidate * candidate === root;
            root = candidate;
        }
        if (perfect && magnitude <= 8192n && BigInt(bitLength(root)) * magnitude <= 8192n) {
            return exactPower(root, x.exponent / (1 << depth), numerator);
        }
    }
    return refine(base, exponentValue);
}

function correctlyRoundedPow(x, y) {
    x = +x;
    y = +y;
    if (x !== x || y !== y || x === 0 || y === 0 || !isFinite(x) || !isFinite(y) || x === 1 || x === -1) {
        return nativePow(x, y);
    }
    var integral = Math.floor(y) === y;
    if (x < 0 && !integral) {
        return NaN;
    }
    var result = powPositive(Math.abs(x), y);
    if (x < 0 && integral && Math.abs(y) < 9007199254740992 && Math.abs(y) % 2 === 1) {
        return -result;
    }
    return result;
}

module.exports = correctlyRoundedPow;
