var fs = require("fs");
var path = require("path");
var vm = require("vm");

var kasDir = process.env.KAS_DIR || path.resolve(__dirname, "..", "..", "original-kas");
var underscorePath = require.resolve("underscore");

var legacySortSource = [
    "(function() {",
    "    var defaultCompare = function(x, y) {",
    "        if (x === y) { return 0; }",
    "        x = String(x); y = String(y);",
    "        if (x === y) { return 0; }",
    "        return x < y ? -1 : 1;",
    "    };",
    "    Object.defineProperty(Array.prototype, 'sort', {",
    "        value: function(comparefn) {",
    "            if (typeof comparefn !== 'function') { comparefn = defaultCompare; }",
    "            var a = this;",
    "            for (var i = 1; i < a.length; i++) {",
    "                var element = a[i];",
    "                for (var j = i - 1; j >= 0; j--) {",
    "                    var tmp = a[j];",
    "                    var order = comparefn(tmp, element);",
    "                    if (order > 0) { a[j + 1] = tmp; } else { break; }",
    "                }",
    "                a[j + 1] = element;",
    "            }",
    "            return a;",
    "        },",
    "        writable: true,",
    "        configurable: true",
    "    });",
    "})();"
].join("\n");

function createContext(options) {
    options = options || {};
    var sandbox = { console: console };
    vm.createContext(sandbox);
    if (options.legacySort !== false) {
        vm.runInContext(legacySortSource, sandbox, { filename: "legacy-sort.js" });
    }
    if (options.correctPow) {
        sandbox.__pow = require("./crpow");
        vm.runInContext("Math.pow = function(x, y) { return __pow(x, y); };", sandbox);
    }
    if (options.random) {
        sandbox.__random = options.random;
        vm.runInContext("Math.random = function() { return __random(); };", sandbox);
    }
    vm.runInContext(fs.readFileSync(underscorePath, "utf8"), sandbox, { filename: "underscore.js" });
    vm.runInContext("var window = { _: _ };", sandbox);
    ["src/parser.js", "src/unitparser.js", "src/nodes.js", "src/compare.js"].forEach(function(file) {
        vm.runInContext(fs.readFileSync(path.join(kasDir, file), "utf8"), sandbox, { filename: file });
    });
    vm.runInContext("var KAS = window.KAS;", sandbox);
    return sandbox;
}

module.exports = function loadKAS(options) {
    return createContext(options).window.KAS;
};
module.exports.createContext = createContext;
