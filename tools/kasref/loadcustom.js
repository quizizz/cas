var fs = require("fs");
var path = require("path");
var vm = require("vm");

var customDir = process.env.KAS_CUSTOM_DIR || path.resolve(__dirname, "..", "..", "original-perseus-custom");

function createContext(options) {
    options = options || {};
    var sandbox = { console: console };
    vm.createContext(sandbox);
    if (options.correctPow) {
        sandbox.__pow = require("./crpow");
        vm.runInContext("Math.pow = function(x, y) { return __pow(x, y); };", sandbox);
    }
    if (options.random) {
        sandbox.__random = options.random;
        vm.runInContext("Math.random = function() { return __random(); };", sandbox);
    }
    var source = fs.readFileSync(path.join(customDir, "dist", "index.js"), "utf8");
    var wrapped = "var window = {}; var KAS = (function() { var module = { exports: {} }; var exports = module.exports;\n" +
        source +
        "\n;exports.parser = parser; exports.unitParser = unitParser; return exports; })();\nwindow.KAS = KAS;\n" +
        "var _ = (function() { var probe = null; return probe; })();";
    vm.runInContext(wrapped, sandbox, { filename: "perseus-custom.js" });
    return sandbox;
}

module.exports = function loadCustom(options) {
    return createContext(options).window.KAS;
};
module.exports.createContext = createContext;
