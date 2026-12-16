var fs = require("fs");
var path = require("path");
var vm = require("vm");
var zlib = require("zlib");
var flavor = process.env.KAS_FLAVOR || "kas";
var loadKAS = flavor === "custom" ? require("./loadcustom") : require("./loadkas");

var outFile = process.argv[2] || path.resolve(__dirname, "..", "..", "testdata", "golden.jsonl.gz");
var fuzzCount = parseInt(process.argv[3] || "1500", 10);
var seed = parseInt(process.argv[4] || "20240", 10);
var timeoutMs = parseInt(process.env.KAS_TIMEOUT_MS || "2000", 10);

function mulberry32(state) {
    return function() {
        state |= 0;
        state = (state + 0x6D2B79F5) | 0;
        var t = Math.imul(state ^ (state >>> 15), 1 | state);
        t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
        return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
    };
}

function hashName(name) {
    var hash = 0x811c9dc5;
    for (var i = 0; i < name.length; i++) {
        hash ^= name.charCodeAt(i);
        hash = Math.imul(hash, 0x01000193);
    }
    return hash >>> 0;
}

var currentRandom = mulberry32(1);
var context = loadKAS.createContext({
    random: function() { return currentRandom(); },
    correctPow: process.env.KAS_NATIVE_POW !== "1"
});
vm.runInContext(fs.readFileSync(path.join(__dirname, "golden_ops.js"), "utf8"), context, { filename: "golden_ops.js" });

var invokeScript = new vm.Script("__invoke()");
var state = context.__state;

function run(action, recordSeed, name) {
    currentRandom = mulberry32((recordSeed ^ hashName(name)) | 0);
    state.action = action;
    try {
        return invokeScript.runInContext(context, { timeout: timeoutMs });
    } catch (error) {
        if (error && error.code === "ERR_SCRIPT_EXECUTION_TIMEOUT") {
            return null;
        }
        return "E:" + (error && error.name ? error.name : "Unknown");
    }
}

var KAS = context.window.KAS;

function parseSpec(spec) {
    return KAS.parse(spec.i, context.__parseOptions(spec));
}

function makeFuzzer(random) {
    var pick = function(list) { return list[Math.floor(random() * list.length)]; };
    var chance = function(p) { return random() < p; };
    var variables = ["x", "y", "z", "a", "b", "c", "n", "t", "k", "m", "X", "A", "x_1", "x_n", "y_{2}", "\\theta", "\\alpha", "theta", "pi", "\\pi", "e", "i"];
    if (flavor === "custom") {
        variables = variables.concat(["dx", "dy", "\\infty", "infty", "\u221e", "\\e", "\u2107", "\u0131", "\\text{cm}", "\\text{ m}", "\\text{}", "\\phi", "d", "lim", "\\%", "\\$", "\\,", "\\!", "\\ ", "\\\\ "]);
    }
    var numbers = ["0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "12", "16", "25", "100", "0.5", "1.5", ".25", "2.0", "0.1", "3.14", "1/2", "2/3", "1000000", "0.000001", "123456789"];
    var trig = ["sin", "cos", "tan", "csc", "sec", "cot", "arcsin", "arccos", "arctan", "arccsc", "arcsec", "arccot", "sinh", "cosh", "tanh", "csch", "sech", "coth"];
    var relations = ["=", "<", ">", "<=", ">=", "<>", "\\le", "\\ge", "\\ne", "=/=", "\\neq", "\\leq", "\\geq", "\\lt", "\\gt", "\\not="];
    var exponents = ["2", "3", "-1", "-2", "(1/2)", "{1/3}", "n", "x", "0.5", "4", "{-1}", "(2/3)", "0", "1", "{x+1}", "10"];
    var used = {};

    var atom = function() {
        if (chance(0.45)) {
            return pick(numbers);
        }
        return pick(variables);
    };

    var expr = function(depth) {
        if (depth <= 0 || chance(0.12)) {
            return atom();
        }
        var next = function() { return expr(depth - 1); };
        var roll = random();
        if (roll < 0.2) {
            var terms = [next()];
            var count = 1 + Math.floor(random() * 3);
            for (var i = 0; i < count; i++) {
                terms.push(pick(["+", "-", " + ", " - ", "+-", "--"]));
                terms.push(next());
            }
            return terms.join("");
        }
        if (roll < 0.42) {
            var left = next();
            var right = next();
            return pick([
                left + "*" + right,
                left + " " + right,
                left + right,
                "(" + left + ")(" + right + ")",
                left + "(" + right + ")",
                left + "\\cdot " + right,
                left + "\\times " + right,
                left + "/" + right,
                "(" + left + ")/(" + right + ")",
                left + "\\div " + right,
                "\\frac{" + left + "}{" + right + "}",
                "\\dfrac{" + left + "}{" + right + "}",
                left + "*" + right + "/" + next()
            ]);
        }
        if (roll < 0.58) {
            var base = next();
            var exponent = chance(0.8) ? pick(exponents) : "(" + next() + ")";
            return pick([
                "(" + base + ")^" + exponent,
                base + "^" + exponent,
                "{" + base + "}^" + exponent,
                "(" + base + ")^" + exponent + "^" + pick(["2", "x", "-1"]),
                "e^" + exponent
            ]);
        }
        if (roll < 0.66) {
            return pick(["-", "-", "+", "--"]) + pick([next(), "(" + next() + ")"]);
        }
        if (roll < 0.9) {
            var arg = next();
            var name = pick(trig);
            var forms = [
                "\\sqrt{" + arg + "}",
                "sqrt(" + arg + ")",
                "\\sqrt[" + pick(["3", "4", "n", "2"]) + "]{" + arg + "}",
                "abs(" + arg + ")",
                "|" + arg + "|",
                "\\left|" + arg + "\\right|",
                "ln(" + arg + ")",
                "\\ln " + atom(),
                "log(" + arg + ")",
                "log_" + pick(["2", "b", "10", "{x}"]) + "(" + arg + ")",
                "\\log_{" + pick(["2", "b", "e", "0.5"]) + "}(" + arg + ")",
                name + "(" + arg + ")",
                "\\" + name + "(" + arg + ")",
                name + " " + atom(),
                name + "^" + pick(["2", "{-1}", "3", "n"]) + "(" + arg + ")",
                "\\" + name + "^{" + pick(["2", "-1", "x"]) + "}\\left(" + arg + "\\right)",
                name + "(" + arg + ")^2"
            ];
            if (chance(0.15)) {
                var functionName = pick(["f", "g", "h"]);
                used[functionName] = true;
                return functionName + "(" + arg + ")";
            }
            return pick(forms);
        }
        if (flavor === "custom" && chance(0.5)) {
            var inner = next();
            var other = next();
            return pick([
                "\\pm " + inner,
                "\u00b1" + inner,
                inner + "\\pm " + other,
                inner + "\u00b1" + other,
                "\\int " + inner,
                "\\int(" + inner + ")",
                "\\int{" + inner + "}",
                "\\int_" + atom() + "^" + atom() + " " + inner,
                "\\int_{" + atom() + "}^{" + atom() + "}" + inner + " dx",
                "\u222b_0^1 " + inner + "dx",
                "\\sum(" + inner + ")",
                "\\sum{" + inner + "}",
                "\\sum_{" + atom() + "}^{" + atom() + "} " + inner,
                "\u03a3_1^n " + inner,
                "\\lim(" + inner + ")",
                "lim{" + inner + "}",
                "\\lim_{x\\to " + atom() + "}" + inner,
                "\\lim_{x\\rightarrow " + atom() + "} " + inner,
                "lim_x " + inner,
                "{" + inner + "\\to " + other + "}",
                "{" + inner + "\u2192" + other + "}",
                "{" + inner + pick(relations) + other + "}",
                "\\left[" + inner + "\\right]",
                "\\sqrt\\left[" + pick(["3", "n"]) + "\\right]{" + inner + "}",
                "\\text{" + pick(["a", "ab", "x y", "", "m/s", "1"]) + "}" + inner,
                pick(["x", "y", "f", "t"]) + "(" + inner + ")",
                inner + "\\" + pick(["%", "$", ",", ";", ":", "!", "#", "&", "_", "^", "{", "}", "(", ")", "[", "]", "|", " ", "\\", "1", "."]) + other,
                inner + "\\"
            ]);
        }
        return pick(["(" + next() + ")", "\\left(" + next() + "\\right)", "[" + next() + "]", "{" + next() + "}"]);
    };

    var alphabet = "()[]{}|^_+-*/=<>.,!\\ 0123456789xyzabe·×÷−√$#@&%:;'\"~`?πθ∞\n\t";

    var mutate = function(text) {
        var edits = 1 + Math.floor(random() * 2);
        for (var i = 0; i < edits; i++) {
            var position = Math.floor(random() * (text.length + 1));
            var roll = random();
            if (roll < 0.3 && text.length > 0) {
                text = text.slice(0, position) + text.slice(position + 1);
            } else if (roll < 0.6) {
                text = text.slice(0, position) + alphabet[Math.floor(random() * alphabet.length)] + text.slice(position);
            } else if (roll < 0.75 && position > 0) {
                text = text.slice(0, position) + text[position - 1] + text.slice(position);
            } else if (roll < 0.9 && position > 0 && position < text.length) {
                text = text.slice(0, position - 1) + text[position] + text[position - 1] + text.slice(position + 1);
            } else {
                text = text.slice(0, position);
            }
        }
        return text;
    };

    return {
        expression: function() {
            used = {};
            var text = expr(1 + Math.floor(random() * 3));
            if (chance(0.25)) {
                text = text + pick(relations) + expr(1 + Math.floor(random() * 2));
            }
            var spec = { i: text };
            var functions = Object.keys(used);
            if (functions.length) {
                spec.f = chance(0.85) ? ["f", "g", "h"] : functions;
            }
            return spec;
        },
        mutate: mutate,
        pick: pick,
        chance: chance,
        random: random
    };
}

var corpus = JSON.parse(fs.readFileSync(path.resolve(__dirname, "..", "..", "testdata", "kas_test_inputs.json"), "utf8"));
var fuzzer = makeFuzzer(mulberry32(seed));

var specs = [];
var seen = {};
function addSpec(spec) {
    var key = JSON.stringify(spec);
    if (seen[key] || spec.i.length > 400) {
        return;
    }
    seen[key] = true;
    specs.push(spec);
}

corpus.forEach(function(input) {
    addSpec({ i: input });
    if (/[fgh]\s*\(/.test(input)) {
        addSpec({ i: input, f: ["f", "g", "h"] });
    }
    if (input.indexOf(",") !== -1) {
        addSpec({ i: input, d: "," });
    }
});

["1,5x+2,25", "3,14", "x,y", "1.5,2", "2,5^2", "0,5 + 0,25", "1,000.5"].forEach(function(input) {
    addSpec({ i: input, d: "," });
});
["f(x)", "i", "i(x)", "f(g(x))", "fx", "f x", "f^2(x)", "sin(f(x))", "e(x)", "x(y)"].forEach(function(input) {
    addSpec({ i: input, f: ["f", "g", "i", "e", "x"] });
});

[
    "0.0000001", "0.00000012345", "0.000001", "123456789012345678901234567890", "99999999999999999999999",
    "1000000000000000000000", "999999999999999999999", "9007199254740993", "9007199254740992+1", "0.1+0.2",
    ".0000000000000000001", "100000000000000000000000*10", "2^1024", "2^1023*2", "2^-1074", "2^-1075", "10^400", "10^-400",
    "(-8)^(1/3)", "(-8)^(2/3)", "(-8)^(1/2)", "(-8)^0.5", "0^0", "0^-1", "0^(-1/2)", "1/0", "0/0", "-0", "(-0)^-1", "1/(-0)",
    "0.1^-1", "9.8^-1*9.8", "0.9999999999999999^-1", "1.0000000000000002^4503599627370496", "3^0.5*3^0.5", "2^0.5^2",
    "10^15", "10^21", "10^22", "1/3", "2/6", "-2/-6", "6/-4", "0/5", "5/1", "1.50", "1.0", "01.10", "00012", "1/3+1/6",
    "1/3*3", "0.1*3", "1e3", "1E3", "2e", "e2", "3.", ".3", "3..4", "1.2.3", "1,5", "1 000", "12 34", "1/2/3", "2^3^2",
    "2^-3^2", "-2^2", "(-2)^2", "-2^-2", "2^(1/2)^2", "4^(1/2)", "4^(3/2)", "8^(1/3)", "27^(2/3)", "16^(1/4)", "16^0.25",
    "32^0.2", "sqrt(16)", "sqrt(2)^2", "sqrt(-4)", "sqrt[3]{-8}", "sqrt[3]{27}", "ln(e)", "ln(1)", "ln(0)", "ln(-1)", "log(100)",
    "log_2(8)", "log_2(0.125)", "log_10(1000)", "log_b(b)", "log_1(5)", "log_0(5)", "sin(pi)", "cos(pi)", "tan(pi/2)", "sin(pi/6)",
    "arcsin(2)", "arccos(-1)", "arctan(1)", "sinh(1)", "cosh(0)", "tanh(100)", "csch(0)", "sech(1000)", "coth(0)", "arcsec(0.5)",
    "e^(i pi)", "pi^e", "e^pi", "e^1", "e^0", "e^-1", "e^(1/2)", "|−3|", "|-3|", "abs(-3)", "|x|^2", "||x||", "|x|y|z|",
    "1000000*1000000", "123456789*987654321", "0.1*0.1", "1.1^2", "1.1^10", "2.5^2", "(1/3)^2", "(2/3)^-2", "(1/2)^0.5",
    "x^0", "x^1", "0^x", "1^x", "(x^2)^3", "(x^2)^(1/2)", "(x^(1/2))^2", "x^(-1)^2", "x^a^b", "(xy)^2", "(x/y)^2", "(x+y)^2",
    "(x+y)^3", "(x+y)^10", "(x+y+z)^4", "(x-1)(x+1)", "(x-1)^2(x+1)^2", "(2x+4)/2", "(x^2-1)/(x-1)", "x/x", "x-x", "x+x", "x*x",
    "xx", "x^2x", "2x2", "x2", "2 2", "2(3)", "(2)(3)", "(2)3", "2x^2y^3z", "-x^2", "(-x)^2", "-(-x)", "--x", "---x", "+x", "+-x",
    "x--y", "x+-y", "x-+y", "x*-y", "x/-y", "x^-y", "-x/-y", "1/x/y", "1/(x/y)", "x/(y/z)", "(x/y)/z", "x/y*z", "x*y/z", "x/yz",
    "1/2x", "1/2*x", "(1/2)x", "x1/2", "3 1/2", "3(1/2)", "3+1/2", "a/b/c/d", "a-b-c-d", "a-(b-c)-d", "a-(b-(c-d))"
].forEach(function(input) {
    addSpec({ i: input });
});

if (process.env.KAS_EXTRA_INPUTS) {
    fs.readFileSync(process.env.KAS_EXTRA_INPUTS, "utf8").split("\n").forEach(function(line) {
        if (line) {
            addSpec({ i: JSON.parse(line) });
        }
    });
}

for (var index = 0; index < fuzzCount; index++) {
    addSpec(fuzzer.expression());
}
var baseCount = specs.length;
for (var index2 = 0; index2 < fuzzCount; index2++) {
    var source = specs[Math.floor(fuzzer.random() * baseCount)];
    var mutated = { i: fuzzer.mutate(source.i) };
    if (source.f) {
        mutated.f = source.f;
    }
    if (source.d) {
        mutated.d = source.d;
    }
    addSpec(mutated);
}

var lines = [];
lines.push(JSON.stringify({ k: "h", dialect: flavor === "custom" ? "custom" : "kas", arch: process.arch }));
var dropped = 0;
var droppedLog = [];
var parsedSpecs = [];
var opNames = Object.keys(context.__ops);
var eqOpNames = Object.keys(context.__eqOps);
var pairOpNames = Object.keys(context.__pairOps);
var unitOpNames = Object.keys(context.__unitOps);

specs.forEach(function(spec, specIndex) {
    var recordSeed = (seed * 7919 + specIndex * 104729) | 0;
    var record = { k: "e", i: spec.i, r: recordSeed };
    if (spec.f) {
        record.f = spec.f;
    }
    if (spec.d) {
        record.d = spec.d;
    }
    var result = parseSpec(spec);
    record.p = !!result.parsed;
    if (!result.parsed) {
        record.err = String(result.error);
        lines.push(JSON.stringify(record));
        return;
    }
    var options = context.__parseOptions(spec);
    var ops = {};
    var timedOut = false;
    var names = result.expr instanceof KAS.Eq ? opNames.concat(eqOpNames) : opNames;
    for (var i = 0; i < names.length && !timedOut; i++) {
        var name = names[i];
        var op = context.__ops[name] || context.__eqOps[name];
        var value = run(function() { return op(parseSpec(spec).expr, options); }, recordSeed, name);
        if (value === null) {
            timedOut = true;
        }
        ops[name] = value;
    }
    if (timedOut) {
        dropped++;
        droppedLog.push(JSON.stringify({ spec: spec, op: names[i - 1] }));
        return;
    }
    record.eq = result.expr instanceof KAS.Eq;
    record.ops = ops;
    lines.push(JSON.stringify(record));
    parsedSpecs.push(spec);
});

var pairRandom = mulberry32(seed + 99);
var pairs = [];
for (var p = 0; p + 1 < parsedSpecs.length; p++) {
    if (p < 1400 || pairRandom() < 0.35) {
        pairs.push([parsedSpecs[p], parsedSpecs[p + 1]]);
    }
    if (pairRandom() < 0.25) {
        pairs.push([parsedSpecs[p], parsedSpecs[Math.floor(pairRandom() * parsedSpecs.length)]]);
    }
    if (pairRandom() < 0.1) {
        pairs.push([parsedSpecs[p + 1], parsedSpecs[p]]);
    }
}

var pairCount = 0;
pairs.forEach(function(pair, pairIndex) {
    var recordSeed = (seed * 31337 + pairIndex * 7907) | 0;
    var ops = {};
    var timedOut = false;
    for (var i = 0; i < pairOpNames.length && !timedOut; i++) {
        var name = pairOpNames[i];
        var op = context.__pairOps[name];
        var value = run(function() { return op(parseSpec(pair[0]).expr, parseSpec(pair[1]).expr); }, recordSeed, name);
        if (value === null) {
            timedOut = true;
        }
        ops[name] = value;
    }
    if (timedOut) {
        dropped++;
        droppedLog.push(JSON.stringify({ pair: pair, op: pairOpNames[i - 1] }));
        return;
    }
    pairCount++;
    lines.push(JSON.stringify({ k: "p", a: pair[0], b: pair[1], r: recordSeed, ops: ops }));
});

var unitInputs = [
    "", " ", "5", "kg", "5 kg", "5kg", "5 kg m / s^2", "kg m / s^2", "m kg / s^2", "9.8 N", "9.8 kg m / s^2",
    "5 mBTU", "5 BTU", "5 kBTU", "1 mi", "1 mi/h", "60 mi / h", "5 x 10^3 m", "5.3x10^5 kg m / s^2", "5.3 * 10^-5 kg",
    "5 × 10^3 m", "5 · 10^3 m", "5 ∙ 10^2 s", "5 ⋅ 10^2 s", "-5 m", "- 5 m", "-5.5 m/s", "5 m^-2", "5 m^2 s^-1",
    "5 m^2 / s^2 kg", "5 / s", "1 / s", "/ s", "5 m /", "5 m / s / s", "5 (m)", "(3 * 10) (kg m) / s^2", "5 mmHg", "760 mmHg",
    "1 atm", "5 °C", "5 ° C", "5 °F", "5 °c", "5 ℃", "5 ℉", "5 Å", "5 µm", "5 um", "5 fl oz",
    "5 fl. oz.", "5 fl oz.", "5 tbsp", "5 tsp", "2 c", "3 gal", "4 qt", "5 pt", "1 L", "1 mL", "1 ml", "1 l", "5 Hz", "5 kHz",
    "5 MHz", "5 GHz", "5 W", "5 kW", "5 J", "5 kJ", "5 cal", "5 kcal", "5 Cal", "5 eV", "5 Pa", "5 kPa", "5 V", "5 mV", "5 ohm",
    "5 A", "5 mA", "5 C", "5 F", "5 K", "5 mol", "5 cd", "5 rad", "5 deg", "5 sr", "5 lm", "5 lx", "5 Bq", "5 Gy", "5 Sv",
    "5 kat", "5 T", "5 H", "5 Wb", "5 S", "5 g", "5 mg", "5 ug", "5 lb", "5 oz", "5 ton", "5 t", "5 in", "5 ft", "5 yd",
    "5 nmi", "5 ly", "5 au", "5 pc", "5 min", "5 h", "5 hr", "5 d", "5 day", "5 wk", "5 y", "5 yr", "5 s", "5 ms", "5 ns",
    "5 das", "5 hs", "5 hellam", "5 dam", "5 hm", "5 Mm", "5 Gm", "5 Tm", "5 Pm", "5 Em", "5 am", "5 fm", "5 pm", "5 nm",
    "5 cm", "5 dm", "5 km", "5 xyz", "5 kxyz", "xyz", "5 m s", "5 m*s", "5 m * s", "5 m^2", "5 m^2.5", "5 m^", "5 ^2", "5 m^^2",
    "5.5.5 m", "5. m", ".5 m", "5 m!", "5 m + 3 s", "5 m-s", "5 m - s", "five m", "5 M", "5 mM", "5 psi", "5 bar", "5 torr",
    "5 N m", "5 N/m^2", "5 kg m^2 / s^3", "5 kg^2", "5 s^-1", "5 1", "5 5 m", "5 m 5", "m 5", "m^2 / s^2", "m / s^2",
    "1 kg m / s^2", "10 x 10^2 kg", "5 x 10^ m", "5 x 10^-2", "5 x 10^2.5 m", "5.0 kg", "0.5 kg", "05 kg", "5 KG", "5 Kg",
    "100 cm", "1 m", "1000 g", "1 kg", "3600 s", "1 hr", "1 kWh", "1 kW h", "5 mph", "5 kph", "5 m/s^2", "5 ft lb", "5 dB",
    "5 kn", "5 ha", "5 acre", "5 L atm", "5 J / mol K", "5 J / (mol K)", "5 (J) / (mol K)", "5 m / (s", "5 m / s)", "()"
];

var unitRandom = makeFuzzer(mulberry32(seed + 7));
var unitNames = [];
vm.runInContext("__unitNames = [];", context);
var baseUnits = ["m", "g", "s", "A", "K", "mol", "cd", "N", "J", "W", "Pa", "Hz", "V", "C", "F", "L", "mi", "ft", "in", "lb", "h", "min", "BTU", "cal", "eV", "atm", "mmHg", "psi", "ohm", "T"];
var prefixes = ["", "", "", "k", "m", "c", "d", "da", "h", "M", "G", "u", "n", "p", "f", "a", "T", "P", "E", "hella", "µ"];
for (var u = 0; u < 400; u++) {
    var parts = [];
    var count = 1 + Math.floor(unitRandom.random() * 3);
    for (var c = 0; c < count; c++) {
        var name = unitRandom.pick(prefixes) + unitRandom.pick(baseUnits);
        if (unitRandom.chance(0.35)) {
            name += "^" + unitRandom.pick(["2", "3", "-1", "-2", "1", "0", "10"]);
        }
        parts.push(name);
    }
    var text = parts.join(unitRandom.pick([" ", " ", " * ", "*"]));
    if (unitRandom.chance(0.4)) {
        text += unitRandom.pick([" / ", "/"]) + unitRandom.pick(prefixes) + unitRandom.pick(baseUnits) + (unitRandom.chance(0.4) ? "^2" : "");
    }
    if (unitRandom.chance(0.8)) {
        text = unitRandom.pick(["5", "2.5", "-3", "0", "1", "100", "0.001", "6.02 x 10^23", "1.6 * 10^-19", "- 2.50"]) + unitRandom.pick([" ", " ", ""]) + text;
    }
    unitInputs.push(text);
    if (unitRandom.chance(0.3)) {
        unitInputs.push(unitRandom.mutate(text));
    }
}
corpus.slice(0, 250).forEach(function(input) { unitInputs.push(input); });

var unitSeen = {};
var unitCount = 0;
if (flavor === "custom") {
    unitInputs = [];
}
unitInputs.forEach(function(input, unitIndex) {
    if (unitSeen[input]) {
        return;
    }
    unitSeen[input] = true;
    var recordSeed = (seed * 271 + unitIndex * 613) | 0;
    var record = { k: "u", i: input, r: recordSeed };
    var result = KAS.unitParse(input);
    record.p = !!result.parsed;
    if (!result.parsed) {
        record.err = String(result.error);
        lines.push(JSON.stringify(record));
        unitCount++;
        return;
    }
    var ops = {};
    var timedOut = false;
    unitOpNames.forEach(function(name) {
        var op = context.__unitOps[name];
        var value = run(function() { return op(KAS.unitParse(input)); }, recordSeed, name);
        if (value === null) {
            timedOut = true;
        }
        ops[name] = value;
    });
    if (timedOut) {
        dropped++;
        return;
    }
    record.ops = ops;
    lines.push(JSON.stringify(record));
    unitCount++;
});

var payload = lines.join("\n") + "\n";
if (/\.gz$/.test(outFile)) {
    fs.writeFileSync(outFile, zlib.gzipSync(Buffer.from(payload, "utf8"), { level: 9 }));
} else {
    fs.writeFileSync(outFile, payload);
}
if (process.env.KAS_DROPPED_LOG) {
    fs.writeFileSync(process.env.KAS_DROPPED_LOG, droppedLog.join("\n") + "\n");
}
console.log("specs " + specs.length + ", parsed " + parsedSpecs.length + ", pairs " + pairCount + ", units " + unitCount + ", dropped " + dropped + ", bytes " + payload.length + " -> " + fs.statSync(outFile).size);
