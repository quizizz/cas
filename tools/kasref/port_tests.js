var fs = require("fs");
var path = require("path");
var vm = require("vm");
var loadKAS = require("./loadkas.js");

var repoRoot = path.resolve(__dirname, "..", "..");
var kasDir = process.env.KAS_DIR || path.join(repoRoot, "original-kas");
var sandbox = loadKAS.createContext();
var underscore = sandbox._;

var html = fs.readFileSync(path.join(kasDir, "test.html"), "utf8");
var scriptStart = html.indexOf("<script type=\"text/javascript\">") + "<script type=\"text/javascript\">".length;
var scriptEnd = html.indexOf("</script>", scriptStart);
var lines = html.slice(scriptStart, scriptEnd).split("\n");

var manualHelpers = ["unitEq", "unitNeq", "parseEq", "parseNeq", "solveUnitVariable", "formEq", "parseMagnitude"];
var wrapping = false;
lines = lines.map(function(line) {
    var start = line.match(/^    var ([a-zA-Z]+) = function\(/);
    if (start && start[1] !== "parse") {
        wrapping = true;
        return line.replace(/= function\(/, "= __wrap(\"" + start[1] + "\", function(");
    }
    if (wrapping && line === "    };") {
        wrapping = false;
        return "    });";
    }
    return line;
});

var records = [];
var currentModule = "";
var currentTest = null;
var depth = 0;
var activeCall = null;

function note(passed) {
    if (activeCall) {
        activeCall.assertions++;
        if (!passed) {
            activeCall.passed = false;
        }
    } else if (currentTest) {
        currentTest.directAssertions++;
        if (!passed) {
            currentTest.directFailures++;
        }
    }
}

var assert = {
    close: function(actual, expected, maxDifference) {
        var diff = (actual === expected) ? 0 : Math.abs(actual - expected);
        note(diff <= maxDifference);
    },
    strictEqual: function(actual, expected) { note(actual === expected); },
    equal: function(actual, expected) { note(actual == expected); },
    ok: function(value) { note(!!value); },
    deepEqual: function(actual, expected) { note(underscore.isEqual(actual, expected)); },
    throws: function() { note(true); }
};

var additions = {
    QUnit: {
        module: function(name) { currentModule = name; },
        test: function(name, body) {
            currentTest = { module: currentModule, name: name, calls: [], directAssertions: 0, directFailures: 0 };
            records.push(currentTest);
            body(assert);
            currentTest = null;
        }
    },
    __wrap: function(name, fn) {
        return function() {
            var args = Array.prototype.slice.call(arguments);
            if (depth > 0 || !currentTest) {
                return fn.apply(this, args);
            }
            var call = { helper: name, args: args.slice(args[0] === assert ? 1 : 0), assertions: 0, passed: true, threw: null };
            currentTest.calls.push(call);
            activeCall = call;
            depth++;
            try {
                return fn.apply(this, args);
            } catch (e) {
                call.threw = String(e && e.message);
                call.passed = false;
            } finally {
                depth--;
                activeCall = null;
            }
        };
    }
};
Object.keys(additions).forEach(function(key) { sandbox[key] = additions[key]; });

vm.runInContext(lines.join("\n"), sandbox, { filename: "test.html" });

function goString(str) {
    var out = "\"";
    for (var i = 0; i < str.length; i++) {
        var code = str.codePointAt(i);
        if (code > 0xffff) {
            i++;
        }
        var ch = String.fromCodePoint(code);
        if (ch === "\\") {
            out += "\\\\";
        } else if (ch === "\"") {
            out += "\\\"";
        } else if (ch === "\n") {
            out += "\\n";
        } else if (ch === "\t") {
            out += "\\t";
        } else if (code >= 0x20 && code < 0x7f) {
            out += ch;
        } else if (code > 0xffff) {
            out += "\\U" + ("00000000" + code.toString(16)).slice(-8);
        } else {
            out += "\\u" + ("0000" + code.toString(16)).slice(-4);
        }
    }
    return out + "\"";
}

function goFloat(value) {
    if (typeof value !== "number") {
        throw new Error("expected number, got " + JSON.stringify(value));
    }
    if (value !== value) {
        return "math.NaN()";
    }
    if (value === Infinity) {
        return "math.Inf(1)";
    }
    if (value === -Infinity) {
        return "math.Inf(-1)";
    }
    return String(value);
}

function goStringList(list) {
    if (list === undefined || list === null) {
        return "nil";
    }
    return "[]string{" + list.map(goString).join(", ") + "}";
}

function goParseOptions(options) {
    if (options === undefined || options === null) {
        return "nil";
    }
    var fields = [];
    Object.keys(options).forEach(function(key) {
        if (key === "functions") {
            fields.push("Functions: " + goStringList(options.functions));
        } else if (key === "decimal_separator") {
            fields.push("DecimalSeparator: " + goString(options.decimal_separator));
        } else {
            throw new Error("unknown parse option " + key);
        }
    });
    return "&ParseOptions{" + fields.join(", ") + "}";
}

var functionPorts = {
    "function(x) { return 2 * x; }": "func(x float64) float64 { return 2 * x }",
    "function(x) { return 4 * x; }": "func(x float64) float64 { return 4 * x }",
    "function(x) { return Math.pow(x, 3); }": "func(x float64) float64 { return math.Pow(x, 3) }"
};

function goVars(vars) {
    if (vars === undefined || vars === null) {
        return "nil";
    }
    var fields = Object.keys(vars).map(function(key) {
        var value = vars[key];
        var rendered;
        if (typeof value === "number") {
            rendered = "float64(" + goFloat(value) + ")";
        } else if (typeof value === "string") {
            rendered = goString(value);
        } else if (typeof value === "function") {
            rendered = functionPorts[value.toString()];
            if (!rendered) {
                throw new Error("unknown function " + value.toString());
            }
        } else {
            throw new Error("unknown var value " + value);
        }
        return goString(key) + ": " + rendered;
    });
    return "Vars{" + fields.join(", ") + "}";
}

function goCompareOptions(options) {
    if (options === undefined || options === null) {
        return "nil";
    }
    var fields = [];
    Object.keys(options).forEach(function(key) {
        if (key === "form") {
            fields.push("Form: " + !!options.form);
        } else if (key === "simplify") {
            fields.push("Simplify: " + !!options.simplify);
        } else {
            throw new Error("unknown compare option " + key);
        }
    });
    return "&CompareOptions{" + fields.join(", ") + "}";
}

function boolOrTrue(value) {
    return value === undefined ? "true" : String(!!value);
}

var twoStrings = function(name) {
    return function(a) { return name + "(t, " + goString(a[0]) + ", " + goString(a[1]) + ")"; };
};
var parseCheck = function(name) {
    return function(a) { return name + "(t, " + goString(a[0]) + ", " + goString(a[1]) + ", " + goParseOptions(a[2]) + ")"; };
};

var emitters = {
    print: parseCheck("checkPrint"),
    repr: parseCheck("checkRepr"),
    tex: parseCheck("checkTex"),
    texopt: function(a) {
        return "checkTexOpt(t, " + a.map(goString).join(", ") + ")";
    },
    val: function(a) {
        return "checkVal(t, " + goString(a[0]) + ", " + goFloat(a[1]) + ", " + goVars(a[2]) + ", " + goStringList(a[3]) + ")";
    },
    compile: function(a) {
        return "checkCompile(t, " + goString(a[0]) + ", " + goFloat(a[1]) + ", " + goVars(a[2]) + ", " + goStringList(a[3]) + ")";
    },
    norm: twoStrings("checkNorm"),
    stripnorm: twoStrings("checkStripNorm"),
    asExpr: twoStrings("checkAsExpr"),
    compare: function(a) {
        return "checkCompare(t, " + goCompareOptions(a[0]) + ", " + goString(a[1]) + ", " + goString(a[2]) + ", " + boolOrTrue(a[3]) + ")";
    },
    findGCD: function(a) {
        return "checkFindGCD(t, " + goString(a[0]) + ", " + goString(a[1]) + ", " + goString(a[2]) + ")";
    },
    factor: twoStrings("checkFactor"),
    expand: twoStrings("checkExpand"),
    expandrepr: twoStrings("checkExpandRepr"),
    expandtex: twoStrings("checkExpandTex"),
    collect: twoStrings("checkCollect"),
    collectrepr: twoStrings("checkCollectRepr"),
    collecttex: twoStrings("checkCollectTex"),
    simplify: twoStrings("checkSimplify"),
    isSimplified: function(a) {
        return "checkIsSimplified(t, " + goString(a[0]) + ", " + boolOrTrue(a[1]) + ", " + goParseOptions(a[2]) + ")";
    },
    hasConsts: function(a) {
        return "checkHasConsts(t, " + goString(a[0]) + ", " + goStringList(a[1]) + ", " + goParseOptions(a[2]) + ")";
    }
};

function testName(record, used) {
    var words = (record.module + " " + (record.name || "unnamed")).split(/[^A-Za-z0-9]+/).filter(Boolean);
    var name = "TestKAS" + words.map(function(word) {
        return word[0].toUpperCase() + word.slice(1);
    }).join("");
    var candidate = name;
    var suffix = 2;
    while (used[candidate]) {
        candidate = name + suffix;
        suffix++;
    }
    used[candidate] = true;
    return candidate;
}

var output = ["package cas", "", "import (", "\t\"math\"", "\t\"testing\"", ")", "", "var _ = math.Pi", ""];
var used = {};
var total = 0;
var failing = [];
var manual = [];
var corpus = {};

records.forEach(function(record) {
    var body = [];
    record.calls.forEach(function(call) {
        call.args.forEach(function(arg) {
            if (typeof arg === "string") {
                corpus[arg] = true;
            }
        });
        if (manualHelpers.indexOf(call.helper) !== -1) {
            if (!call.passed) {
                failing.push({ module: record.module, test: record.name, helper: call.helper, threw: call.threw, message: String(call.args[call.args.length - 1]) });
            }
            return;
        }
        var emitter = emitters[call.helper];
        if (!emitter) {
            throw new Error("no emitter for helper " + call.helper);
        }
        if (!call.passed) {
            failing.push({ module: record.module, test: record.name, helper: call.helper, args: call.args, threw: call.threw });
        }
        if (!call.passed) {
            if (call.helper !== "compare" || call.threw) {
                throw new Error("unsupported reference failure: " + JSON.stringify(call));
            }
            var upstream = call.args[3] === undefined ? true : !!call.args[3];
            body.push("\tcheckCompareReference(t, " + goCompareOptions(call.args[0]) + ", " + goString(call.args[1]) + ", " + goString(call.args[2]) + ", " + upstream + ", " + !upstream + ")");
        } else {
            body.push("\t" + emitter(call.args));
        }
        total++;
    });
    if (record.directFailures > 0) {
        failing.push({ module: record.module, test: record.name, directFailures: record.directFailures });
    }
    if (record.directAssertions > 0 || body.length === 0) {
        manual.push(record.module + " / " + record.name + " (" + record.directAssertions + " direct assertions)");
    }
    if (body.length === 0) {
        return;
    }
    output.push("func " + testName(record, used) + "(t *testing.T) {");
    output = output.concat(body);
    output.push("}");
    output.push("");
});

fs.writeFileSync(path.join(repoRoot, "kas_ported_test.go"), output.join("\n"));
fs.mkdirSync(path.join(repoRoot, "testdata"), { recursive: true });
fs.writeFileSync(path.join(repoRoot, "testdata", "kas_test_inputs.json"), JSON.stringify(Object.keys(corpus).sort(), null, 1) + "\n");
console.log("ported " + total + " helper assertions across " + records.length + " tests");
console.log("failing in reference KAS: " + JSON.stringify(failing, null, 1));
console.log("tests needing manual port: " + JSON.stringify(manual, null, 1));
