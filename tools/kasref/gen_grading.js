var fs = require("fs");
var path = require("path");

var oldKasDir = process.env.OLDKAS_DIR;
if (!oldKasDir) {
    console.error("set OLDKAS_DIR to the folder holding kas.js and its node_modules");
    process.exit(1);
}
var kas = require(path.join(oldKasDir, "kas.js"));
var correctPow = require("./crpow");
var outFile = process.argv[2] || path.resolve(__dirname, "..", "..", "grading", "testdata", "cases.jsonl");

var nativeRandom = Math.random;
var nativePow = Math.pow;

function mulberry32(state) {
    return function() {
        state |= 0;
        state = (state + 0x6D2B79F5) | 0;
        var t = Math.imul(state ^ (state >>> 15), 1 | state);
        t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
        return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
    };
}

function encode(value) {
    if (value === undefined) {
        return { $u: 1 };
    }
    if (value === null || typeof value !== "object") {
        if (typeof value === "number" && !isFinite(value)) {
            throw new Error("non-finite number in a case");
        }
        return value;
    }
    if (Array.isArray(value)) {
        return value.map(encode);
    }
    var result = {};
    Object.keys(value).forEach(function(key) {
        result[key] = encode(value[key]);
    });
    return result;
}

var cases = [];

function equation(responseValue, correctAnswer, matcher, unsupported) {
    cases.push({ kind: "equation", args: [responseValue, correctAnswer, matcher], unsupported: !!unsupported });
}

function graphing(responseAnswer, answer, structure, unsupported) {
    cases.push({ kind: "graphing", args: [responseAnswer, answer, structure], unsupported: !!unsupported });
}

function key(latex, meta) {
    var math = { latex: [latex] };
    if (meta !== undefined) {
        math.meta = meta;
    }
    return { math: math };
}

function answered(value, meta) {
    var result = { value: value };
    if (meta !== undefined) {
        result.meta = meta;
    }
    return result;
}

var pairs = [
    ["x+1", "1+x"], ["2x", "x+x"], ["x^2-1", "(x-1)(x+1)"], ["x^2-1", "(x-1)(x+2)"], ["\\frac{1}{2}", "0.5"],
    ["1\\frac{1}{2}", "1.5"], ["2\\frac{3}{4}", "\\frac{11}{4}"], ["1\\dfrac{1}{2}", "\\frac{3}{2}"], ["12\\frac{1}{2}x", "12.5x"],
    ["3\\frac{x+1}{2}", "3+\\frac{x+1}{2}"], ["3\\frac{x^{2}}{2}", "3+\\frac{x^2}{2}"], ["x=2", "2=x"], ["x=2", "x=3"],
    ["y=2x+1", "2x-y=-1"], ["y=2x+1", "y=2x-1"], ["y<2x", "2x>y"], ["y<2x", "y>2x"], ["x\\le 3", "3\\ge x"], ["x\\leq3", "x<3"],
    ["\\sqrt{x^2}", "x"], ["\\sqrt{x^2}", "|x|"], ["\\sin^2 x+\\cos^2 x", "1"], ["\\ln e", "1"], ["e^{\\ln x}", "x"],
    ["\\pi", "3.14"], ["\\pi", "3.141592653589793"], ["x", "X"], ["x", "y"], ["", ""], ["x", ""], ["", "x"], ["x+", "x"],
    ["x", "x+"], ["\\frac{x}{0}", "\\frac{x}{0}"], ["2^{10}", "1024"], ["\\sqrt[3]{27}", "3"], ["\\pm 2", "2"], ["\\pm2", "\\pm 2"],
    ["x\\cdot y", "xy"], ["x\\times y", "yx"], ["\\text{cm}", "\\text{cm}"], ["5\\text{ apples}", "5"], ["5\\%", "0.05"],
    ["\\infty", "\\infty"], ["-\\infty", "\\infty"], ["\\frac{4x+8}{x^2-4x-12}", "\\frac{4}{x-6}"], ["a_1+a_2", "a_2+a_1"],
    ["\\log_2 8", "3"], ["\\log 100", "2"], ["10^{-3}", "0.001"], ["1,000", "1000"], ["3.0", "3"], ["-(-x)", "x"],
    ["\\left(x+1\\right)^2", "x^2+2x+1"], ["\\frac{\\frac{1}{2}}{\\frac{3}{4}}", "\\frac{2}{3}"], ["\\$5", "5"],
    ["\\theta", "\\theta"], ["\\alpha+\\beta", "\\beta+\\alpha"], ["sin(30)", "0.5"], ["x^{2}y^{2}\\sqrt[4]{y}", "x^2y^2y^{0.25}"],
    ["(x+1)^{50}", "(1+x)^{50}"], ["2^{x}", "2^x"], ["e^x", "\\exp(x)"], ["|x-1|", "|1-x|"], ["\\left|x\\right|", "x"],
    ["0.1+0.2", "0.3"], ["\\frac{1}{3}", "0.333333333"], ["\\frac{1}{3}", "0.3333333333333"], ["1e3", "1000"], ["x!", "x"],
    ["\\int x dx", "\\frac{x^2}{2}"], ["\\sum_{i=1}^{3} i", "6"], ["\\lim_{x\\to 0} x", "0"], ["\\sqrt{-1}", "i"],
    ["\\sqrt{x-5}+7", "-\\sqrt{x-5}+7"], ["x^{\\frac{1}{2}}", "\\sqrt{x}"], ["\\frac{x^2-4}{x-2}", "x+2"], ["2(x+3)", "2x+6"],
    ["2\\left(x+3\\right)", "2x+5"], ["\\frac{a}{b}+\\frac{c}{d}", "\\frac{ad+bc}{bd}"], ["x>=2", "x\\ge2"], ["x≥2", "x\\ge 2"],
    ["7\\div 2", "3.5"], ["7:2", "3.5"], ["\\sqrt{2}\\cdot\\sqrt{2}", "2"], ["\\tan x", "\\frac{\\sin x}{\\cos x}"],
    ["\\sec x", "\\frac{1}{\\cos x}"], ["\\arcsin(1)", "\\frac{\\pi}{2}"], ["\\sin^{-1}(1)", "\\frac{\\pi}{2}"],
    ["  x + 1  ", "x+1"], ["x\\ +\\ 1", "x+1"], ["\\frac12", "0.5"], ["\\frac{1}2", "\\frac{1}{2}"], ["\\left\\{x\\right\\}", "x"],
    ["\\mathrm{x}", "x"], ["\\operatorname{sin}(x)", "\\sin(x)"], ["\\frac{}{}", "1"], ["{}", "0"], ["\\", "x"], ["\\\\", "x"],
    ["日本語", "x"], ["x²", "x^2"], ["½", "0.5"], ["x−1", "x-1"], ["2·3", "6"], ["2×3", "6"], ["6÷3", "2"], ["\\sqrt{}", "0"],
    ["1/0", "1/0"], ["0/0", "0/0"], ["9999999999999999", "10000000000000000"], ["0.000000000000001", "0"], ["-0", "0"]
];

pairs.forEach(function(pair) {
    equation(answered(pair[0]), key(pair[1]), "equivalence");
});
pairs.slice(0, 40).forEach(function(pair) {
    equation(answered(pair[0]), key(pair[1]), "exact");
    equation(answered(pair[1]), key(pair[1]), "exact");
});

var trigPairs = [
    ["\\sin(30)", "0.5"], ["\\cos(60)", "\\frac{1}{2}"], ["\\tan(45)", "1"], ["sin 90", "1"], ["\\sin(1/2)", "0.00872653549837"],
    ["\\cos(180/3)", "0.5"], ["\\sin\\left(30\\right)", "0.5"], ["\\sin(-30)", "-0.5"], ["\\sin(30.5)", "\\sin(30.5)"],
    ["\\sin(30,5)", "\\sin(30,5)"], ["\\cos(360/2/3)", "0.5"], ["\\arctan(1)", "45"], ["\\sin(x)", "\\sin(x)"],
    ["2\\sin(30)\\cos(30)", "\\sin(60)"], ["\\sec(60)", "2"], ["\\csc(30)+\\cot(45)", "3"], ["\\sin((30))", "0.5"],
    ["\\sin 30^{\\circ}", "0.5"], ["\\sin(1/0)", "1"], ["\\cos(0)", "1"], ["\\sin(180)", "0"], ["\\tan(90)", "\\tan(90)"]
];
var metas = [
    [undefined, undefined], [{ angleMode: "degree" }, { angleMode: "degree" }], [{ angleMode: "degree" }, { angleMode: "radian" }],
    [{ angleMode: "radian" }, { angleMode: "degree" }], [{ angleMode: "radian" }, { angleMode: "radian" }], [{}, { angleMode: "degree" }],
    [{ angleMode: "degree" }, {}], [{ angleMode: "degree" }, undefined], [null, { angleMode: "degree" }],
    [{ angleMode: "DEGREE" }, { angleMode: "degree" }], [{ other: 1 }, { angleMode: "degree" }]
];
trigPairs.forEach(function(pair) {
    metas.forEach(function(meta) {
        equation(answered(pair[0], meta[0]), key(pair[1], meta[1]), "equivalence");
    });
});

[undefined, null, "other", "", "EQUIVALENCE", 5, true].forEach(function(matcher) {
    equation(answered("x+1"), key("1+x"), matcher);
    equation(answered("x+1"), key("x+1"), matcher);
});

var degree = { angleMode: "degree" };
[
    [undefined, key("x")], [null, key("x")], [{}, key("x")], [answered(5), key("5")], [answered(null), key("x")],
    [answered(["x"]), key("x")], [answered({ a: 1 }), key("x")], [answered(true), key("1")], [answered(0), key("0")],
    [answered("x"), {}], [answered("x"), null], [answered("x"), undefined], [answered("x"), { math: {} }],
    [answered("x"), { math: { latex: [] } }], [answered("x"), { math: { latex: [null] } }], [answered("x"), { math: { latex: [5] } }],
    [answered("x"), { math: { latex: ["x", "y"] } }], [answered("y"), { math: { latex: ["x", "y"] } }],
    [answered("x"), { math: { latex: { 0: "x" } } }], [answered("x"), { math: null }], [answered(""), { math: { latex: [""] } }],
    [answered(5, degree), key("5", degree)], [answered(null, degree), key("x", degree)], [answered("\\sin(30)", degree), { math: { latex: [5], meta: degree } }],
    [answered("x", "degree"), key("x", "degree")], [answered("x", ["degree"]), key("x", ["degree"])], [answered("x", 5), key("x", 5)],
    [undefined, undefined], [undefined, {}], [answered(undefined), key("")], [answered(""), key("")]
].forEach(function(item) {
    equation(item[0], item[1], "equivalence");
    equation(item[0], item[1], "exact");
});
equation(answered("x"), { math: { latex: "xyz" } }, "equivalence", true);
equation("x", key("x"), "equivalence");
equation(["x"], key("x"), "equivalence");
equation(answered("x".repeat(300) + "+", null), key("x"), "equivalence");

function line(type, equationText, plotId, lineStyle) {
    var plot = { type: type, equation: equationText };
    if (plotId !== undefined) {
        plot.plotId = plotId;
    }
    if (lineStyle !== undefined) {
        plot.config = { lineStyle: lineStyle };
    }
    return plot;
}

function points(list, plotId) {
    var plot = { type: "Points", data: { points: list.map(function(item) { return { loc: { x: item[0], y: item[1] } }; }) } };
    if (plotId !== undefined) {
        plot.plotId = plotId;
    }
    return plot;
}

function plotAnswer(plots) {
    return [{ type: "PlotObject", value: plots }];
}

function graphicalAnswer(plots, region) {
    var value = { plots: plots };
    if (region !== undefined) {
        value.inequalityRegionPoints = region.map(function(item) { return { loc: { x: item[0], y: item[1] } }; });
    }
    return [{ type: "GraphicalObject", value: [value] }];
}

function structureOf(graphs, hasInequality) {
    var structure = { graphs: graphs };
    if (hasInequality !== undefined) {
        structure.settings = { graphData: { hasInequality: hasInequality } };
    } else {
        structure.settings = {};
    }
    return structure;
}

var linePairs = [
    ["Linear", "y=2x+1", "y=1+2x"], ["Linear", "y=2x+1", "y=2x-1"], ["Linear", "y=2x+1", "2x-y=-1"], ["Linear", "x=3", "x=3"],
    ["Linear", "y=\\frac{1}{2}x", "y=0.5x"], ["Linear", "y=2x+", "y=2x"], ["Linear", "y=2x", "y=2x+"], ["Linear", "", ""],
    ["Quadratic", "y=x^2-1", "y=(x-1)(x+1)"], ["Quadratic", "y=x^2", "y=x^2+1"], ["Quadratic", "y=-2(x-1)^2+3", "y=-2x^2+4x+1"],
    ["Exponential", "y=2^x", "y=2^{x}"], ["Exponential", "y=3\\cdot2^x", "y=2^x\\cdot3"], ["Exponential", "y=e^x", "y=2^x"],
    ["Linear", "y<2x", "y>2x"], ["Linear", "y<2x", "y<=2x"], ["Linear", "y≤2x", "y<=2x"], ["Linear", "y≥2x+1", "y>=1+2x"],
    ["Linear", "y>2x", "y=2x"], ["Linear", "y>=2x", "y=2x"], ["Linear", "2x+3y<6", "3y+2x<6"], ["Circle", "x^2+y^2=1", "x^2+y^2=1"],
    ["Linear", "y=2x", "Y=2X"], ["Linear", "y=mx+b", "y=b+mx"]
];
linePairs.forEach(function(item) {
    graphing(plotAnswer([line(item[0], item[1])]), ["p1"], structureOf([line(item[0], item[2], "p1")]));
    graphing(graphicalAnswer([line(item[0], item[1])], [[0, 0]]), ["p1"], structureOf([line(item[0], item[2], "p1")], false));
});

graphing(plotAnswer([line("Linear", "y=x"), line("Linear", "y=2x")]), ["a", "b"], structureOf([line("Linear", "y=2x", "a"), line("Linear", "y=x", "b")]));
graphing(plotAnswer([line("Linear", "y=x"), line("Linear", "y=x")]), ["a", "b"], structureOf([line("Linear", "y=x", "a"), line("Linear", "y=x", "b")]));
graphing(plotAnswer([line("Linear", "y=x"), line("Linear", "y=x")]), ["a", "b"], structureOf([line("Linear", "y=x", "a"), line("Linear", "y=2x", "b")]));
graphing(plotAnswer([line("Linear", "y=x")]), ["a", "b"], structureOf([line("Linear", "y=x", "a"), line("Linear", "y=2x", "b")]));
graphing(plotAnswer([line("Linear", "y=x")]), ["a"], structureOf([line("Linear", "y=x", "a"), line("Linear", "y=2x", "b")]));
graphing(plotAnswer([line("Linear", "y=x")]), ["b"], structureOf([line("Linear", "y=x", "a"), line("Linear", "y=2x", "b")]));
graphing(plotAnswer([line("Linear", "y=x")]), [], structureOf([line("Linear", "y=x", "a")]));
graphing(plotAnswer([]), [], structureOf([line("Linear", "y=x", "a")]));
graphing(plotAnswer([]), [], structureOf([]));
graphing(plotAnswer([]), [], {});
graphing(plotAnswer([]), [], { settings: { graphData: { hasInequality: true } } });
graphing(plotAnswer([line("Linear", "y=x")]), ["a"], structureOf([line("Quadratic", "y=x", "a")]));
graphing(plotAnswer([line("Linear", "y=x", undefined, "dashed")]), ["a"], structureOf([line("Linear", "y=x", "a")]));
graphing(plotAnswer([line("Linear", "y=x", undefined, "dashed")]), ["a"], structureOf([line("Linear", "y<x", "a")]));
graphing(plotAnswer([line("Linear", "y<x", undefined, "solid")]), ["a"], structureOf([line("Linear", "y<=x", "a")]));
graphing(plotAnswer([line("Linear", "y<x", undefined, "")]), ["a"], structureOf([line("Linear", "y<x", "a")]));
graphing([{ value: [line("Linear", "y=x")] }], ["a"], structureOf([line("Linear", "y=x", "a")]));
graphing([{ type: "", value: [line("Linear", "y=x")] }], ["a"], structureOf([line("Linear", "y=x", "a")]));
graphing([{ type: "Other", value: [line("Linear", "y=x")] }], ["a"], structureOf([line("Linear", "y=x", "a")]));
graphing([], ["a"], structureOf([line("Linear", "y=x", "a")]));
graphing([null], ["a"], structureOf([line("Linear", "y=x", "a")]));
graphing([{ type: "PlotObject" }], ["a"], structureOf([line("Linear", "y=x", "a")]));
graphing([{ type: "PlotObject", value: null }], ["a"], structureOf([line("Linear", "y=x", "a")]));
graphing([{ type: "GraphicalObject", value: [] }], ["a"], structureOf([line("Linear", "y=x", "a")]));
graphing([{ type: "GraphicalObject", value: null }], ["a"], structureOf([line("Linear", "y=x", "a")]));
graphing([{ type: "GraphicalObject", value: [{}] }], ["a"], structureOf([line("Linear", "y=x", "a")]));
graphing(plotAnswer([{ type: "Linear" }]), ["a"], structureOf([line("Linear", "y=x", "a")]));
graphing(plotAnswer([line("Linear", "y=x")]), ["a"], structureOf([{ type: "Linear", plotId: "a" }]));
graphing(plotAnswer([null]), ["a"], structureOf([line("Linear", "y=x", "a")]));
graphing(plotAnswer([line("Linear", "y=x")]), ["a"], structureOf([null]));
graphing(plotAnswer([line("Linear", "y=x")]), [1], structureOf([line("Linear", "y=x", 1)]));
graphing(plotAnswer([line("Linear", "y=x")]), ["1"], structureOf([line("Linear", "y=x", 1)]));
graphing(plotAnswer([line("Linear", "y=x")]), ["a"], undefined);
graphing(plotAnswer([]), ["a"], undefined);
graphing(plotAnswer([]), ["a"], null);
graphing(undefined, ["a"], structureOf([]));
graphing(plotAnswer([line("Linear", "y=x")]), "a", structureOf([line("Linear", "y=x", "a")]), true);

var pointSets = [
    [[[1, 2], [3, 4]], [[3, 4], [1, 2]]], [[[1, 2]], [[1, 2.05]]], [[[1, 2]], [[1, 2.1]]], [[[1, 2]], [[1, 2.1004]]],
    [[[1, 2]], [[1, 2.1005]]], [[[1, 2]], [[1, 2.2]]], [[[1, 2], [1, 1]], [[1, 1], [1, 2]]], [[[1, 2]], [[1, 2], [3, 4]]],
    [[], []], [[[0, 0]], [[0.07, 0.07]]], [[[0, 0]], [[0.08, 0.08]]], [[[1e21, 0]], [[0, 0]]], [[[-1, -1], [-1, -2], [0, 5]], [[0, 5], [-1, -2], [-1, -1]]],
    [[[1, 2]], [["1", "2"]]], [[[1, null]], [[1, 0]]], [[[0.1, 0.2]], [[0.30000000000000004 - 0.2, 0.2]]]
];
pointSets.forEach(function(item) {
    graphing(plotAnswer([points(item[0])]), ["p"], structureOf([points(item[1], "p")]));
});
graphing(plotAnswer([{ type: "Points", data: { points: [{ loc: { x: 1, y: 2 } }] } }]), ["p"], structureOf([{ type: "Points", plotId: "p", data: { points: [{}] } }]));
graphing(plotAnswer([{ type: "Points", data: {} }]), ["p"], structureOf([{ type: "Points", plotId: "p", data: {} }]));
graphing(plotAnswer([{ type: "Points" }]), ["p"], structureOf([points([[1, 2]], "p")]));
graphing(plotAnswer([{ type: "Points", data: { points: { b: { loc: { x: 2, y: 2 } }, a: { loc: { x: 1, y: 1 } } } } }]), ["p"], structureOf([points([[1, 1], [2, 2]], "p")]));
graphing(plotAnswer([points([[1, 2]]), line("Linear", "y=x")]), ["p", "q"], structureOf([line("Linear", "y=x", "q"), points([[1, 2]], "p")]));

var regions = [
    ["y<2x+1", [[0, 0]]], ["y<2x+1", [[0, 5]]], ["y<2x+1", [[0, 0], [0, 5]]], ["y<2x+1", []], ["y<2x+1", undefined],
    ["y>x^2", [[0, 1]]], ["y>x^2", [[2, 1]]], ["2x+3y<=6", [[0, 2]]], ["2x+3y<=6", [[0, 2.5]]], ["y≥-x", [[1, -1]]],
    ["y≤-x", [[1, 1]]], ["y>=2x", [[1, 2]]], ["y>2x", [[1, 2]]], ["y<\\frac{1}{2}x", [[2, 0]]], ["y<x/2", [[2, 0]]],
    ["y < 2 x - 1", [[3, 1]]], ["y<2(x-1)", [[3, 1]]], ["y<-x^2+4", [[0, 0]]], ["y<2^x", [[3, 7]]], ["y<2^x", [[3, 9]]],
    ["x>1", [[2, 0]]], ["x>1", [[0, 0]]], ["y<abs(x)", [[-3, 2]], true], ["y<sqrt(x)", [[4, 1]], true], ["y!=x", [[1, 2]]], ["y==x", [[1, 1]]],
    ["y<2x+", [[0, 0]]], ["", [[0, 0]]], ["y<1e2", [[0, 0]]], ["y<0.5x", [[4, 1]]], ["y<.5x", [[4, 1]]], ["y<x y", [[2, 3]]],
    ["-y<x", [[1, 1]]], ["y<3x%2", [[1, 0]]], ["y<x^2^2", [[2, 15]]], ["y<-x^2", [[2, -5]]], ["(y)<(x)", [[1, 0]]], ["y<x<3", [[2, 1]]]
];
regions.forEach(function(item) {
    var plots = [line("Linear", item[0])];
    graphing(graphicalAnswer(plots, item[1]), ["p"], structureOf([line("Linear", item[0], "p")], true), item[2]);
});
graphing(plotAnswer([line("Linear", "y<x")]), ["p"], structureOf([line("Linear", "y<x", "p")], true));
graphing(graphicalAnswer([line("Linear", "y<x"), line("Linear", "y>-x")], [[2, 0]]), ["p", "q"], structureOf([line("Linear", "y<x", "p"), line("Linear", "y>-x", "q")], true));
graphing(graphicalAnswer([line("Linear", "y<x"), line("Linear", "y>-x")], [[2, 0], [-2, 0]]), ["p", "q"], structureOf([line("Linear", "y<x", "p"), line("Linear", "y>-x", "q")], true));
graphing(graphicalAnswer([line("Linear", "y<x")], [[2, 0]]), ["p"], structureOf([line("Linear", "y<x", "p")], 1));
graphing(graphicalAnswer([line("Linear", "y<x")], [[2, 0]]), ["p"], structureOf([line("Linear", "y<x", "p")], 0));
graphing([{ type: "GraphicalObject", value: [{ plots: [line("Linear", "y<x")], inequalityRegionPoints: [{ loc: { x: "2", y: 0 } }] }] }], ["p"], structureOf([line("Linear", "y<x", "p")], true), true);
graphing([{ type: "GraphicalObject", value: [{ plots: [line("Linear", "y<x")], inequalityRegionPoints: [{}] }] }], ["p"], structureOf([line("Linear", "y<x", "p")], true));
graphing([{ type: "GraphicalObject", value: [{ plots: [points([[1, 1]])], inequalityRegionPoints: [{ loc: { x: 1, y: 1 } }] }] }], ["p"], structureOf([points([[1, 1]], "p")], true));

var lines = cases.map(function(item, index) {
    var seed = (index * 2654435761) >>> 0;
    kas.trace.errors = [];
    Math.random = mulberry32(seed);
    Math.pow = correctPow;
    var record = { kind: item.kind, seed: seed, args: encode(item.args) };
    if (item.unsupported) {
        record.unsupported = true;
    }
    try {
        var outcome = item.kind === "equation"
            ? kas.evaluateEquationResponse(item.args[0], item.args[1], item.args[2])
            : kas.evaluateGraphingQuestion(item.args[0], item.args[1], item.args[2]);
        record.correct = outcome === true || outcome === kas.Result.CORRECT;
    } catch (err) {
        record.thrown = String(err && err.message ? err.message : err);
    } finally {
        Math.random = nativeRandom;
        Math.pow = nativePow;
    }
    record.errors = kas.trace.errors.slice();
    return JSON.stringify(record);
});

fs.mkdirSync(path.dirname(outFile), { recursive: true });
fs.writeFileSync(outFile, lines.join("\n") + "\n");
var thrown = lines.filter(function(text) { return text.indexOf('"thrown"') !== -1; }).length;
var correct = lines.filter(function(text) { return text.indexOf('"correct":true') !== -1; }).length;
console.log("cases " + lines.length + ", correct " + correct + ", thrown " + thrown);
