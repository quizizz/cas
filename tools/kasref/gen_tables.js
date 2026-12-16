var fs = require("fs");
var path = require("path");
var loadKAS = require("./loadkas.js");

var repoRoot = path.resolve(__dirname, "..", "..");
var kasDir = process.env.KAS_DIR || path.join(repoRoot, "original-kas");
var KAS = loadKAS();

function goString(str) {
    var out = "\"";
    for (var i = 0; i < str.length; i++) {
        var code = str.charCodeAt(i);
        var ch = str[i];
        if (ch === "\\") {
            out += "\\\\";
        } else if (ch === "\"") {
            out += "\\\"";
        } else if (code >= 0x20 && code < 0x7f) {
            out += ch;
        } else {
            out += "\\u" + ("0000" + code.toString(16)).slice(-4);
        }
    }
    return out + "\"";
}

function encodeTable(parser) {
    var symbolCount = 0;
    Object.keys(parser.symbols_).forEach(function(name) {
        symbolCount = Math.max(symbolCount, parser.symbols_[name] + 1);
    });
    var rows = parser.table.map(function(row, state) {
        var cells = [];
        for (var i = 0; i < symbolCount; i++) {
            cells.push(0);
        }
        Object.keys(row).forEach(function(key) {
            var entry = row[key];
            var symbol = Number(key);
            if (typeof entry === "number") {
                cells[symbol] = (4 << 16) | entry;
            } else if (Array.isArray(entry) && typeof entry[0] === "number") {
                cells[symbol] = (entry[0] << 16) | (entry.length > 1 ? entry[1] : 0);
            } else {
                throw new Error("unresolved conflict at state " + state + " symbol " + key);
            }
        });
        return cells;
    });
    return { symbolCount: symbolCount, rows: rows };
}

function emitParser(prefix, parser) {
    var encoded = encodeTable(parser);
    var lines = [];
    lines.push("");
    lines.push("var " + prefix + "Symbols = map[string]int{");
    Object.keys(parser.symbols_).forEach(function(name) {
        lines.push("\t" + goString(name) + ": " + parser.symbols_[name] + ",");
    });
    lines.push("}");
    lines.push("");
    lines.push("var " + prefix + "Terminals = map[int]string{");
    Object.keys(parser.terminals_).forEach(function(id) {
        lines.push("\t" + id + ": " + goString(parser.terminals_[id]) + ",");
    });
    lines.push("}");
    lines.push("");
    lines.push("var " + prefix + "Productions = [][2]int{");
    parser.productions_.forEach(function(production) {
        if (production === 0) {
            lines.push("\t{0, 0},");
        } else {
            lines.push("\t{" + production[0] + ", " + production[1] + "},");
        }
    });
    lines.push("}");
    lines.push("");
    lines.push("var " + prefix + "DefaultActions = map[int]int32{");
    Object.keys(parser.defaultActions).forEach(function(state) {
        var action = parser.defaultActions[state];
        lines.push("\t" + state + ": " + ((action[0] << 16) | action[1]) + ",");
    });
    lines.push("}");
    lines.push("");
    lines.push("var " + prefix + "Table = [][]int32{");
    encoded.rows.forEach(function(row) {
        lines.push("\t{" + row.join(", ") + "},");
    });
    lines.push("}");
    lines.push("");
    return lines.join("\n");
}

function emitLexerRules(prefix, parser) {
    var lines = [];
    lines.push("var " + prefix + "LexerRuleSources = []string{");
    parser.lexer.rules.forEach(function(rule) {
        lines.push("\t" + goString(rule.source) + ",");
    });
    lines.push("}");
    lines.push("");
    var tokens = [];
    var texts = [];
    var slices = [];
    parser.lexer.rules.forEach(function(rule, index) {
        var original = "\u0000original";
        var fake = { yytext: original };
        var scope = { symbolLexer: function() { return "@SYMBOL"; } };
        var token = parser.lexer.performAction.call(fake, scope, fake, index, "INITIAL");
        if (typeof token === "number") {
            token = parser.terminals_[token];
        }
        tokens.push(token === undefined ? "" : token);
        var probe = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789";
        var probed = { yytext: probe };
        parser.lexer.performAction.call(probed, scope, probed, index, "INITIAL");
        var offset = probe.indexOf(probed.yytext);
        if (probed.yytext !== probe && probed.yytext.length > 0 && probed.yytext.length < probe.length && offset >= 0 && fake.yytext !== probed.yytext) {
            slices.push([offset, probe.length - offset - probed.yytext.length]);
            texts.push("");
        } else {
            slices.push([0, 0]);
            texts.push(fake.yytext === original ? "" : fake.yytext);
        }
    });
    lines.push("var " + prefix + "LexerRuleTokens = []string{");
    tokens.forEach(function(token) {
        lines.push("\t" + goString(token) + ",");
    });
    lines.push("}");
    lines.push("");
    lines.push("var " + prefix + "LexerRuleTexts = []string{");
    texts.forEach(function(text) {
        lines.push("\t" + goString(text) + ",");
    });
    lines.push("}");
    lines.push("");
    lines.push("var " + prefix + "LexerRuleSlices = [][2]int{");
    slices.forEach(function(slice) {
        lines.push("\t{" + slice[0] + ", " + slice[1] + "},");
    });
    lines.push("}");
    lines.push("");
    lines.push("var " + prefix + "LexerFlex = " + (parser.lexer.options && parser.lexer.options.flex ? "true" : "false"));
    lines.push("");
    return lines.join("\n");
}

function emitDerivedUnits() {
    var source = fs.readFileSync(path.join(kasDir, "src", "nodes.js"), "utf8");
    var start = source.indexOf("var derivedUnits = {");
    var end = source.indexOf("\n};", start);
    var body = source.slice(start, end);
    var pattern = /^\s*(?:"([^"]+)"|([A-Za-z]+)):\s*makeAlias\("([^"]*)",\s*(hasPrefixes|hasntPrefixes)\),/gm;
    var lines = [];
    lines.push("var derivedUnitDefinitions = []derivedUnitDefinition{");
    var match;
    var count = 0;
    while ((match = pattern.exec(body)) !== null) {
        var name = match[1] !== undefined ? match[1] : match[2];
        lines.push("\t{" + goString(name) + ", " + goString(match[3]) + ", " + (match[4] === "hasPrefixes") + "},");
        count++;
    }
    var expected = (body.match(/^\s*[^\/\s][^\n]*makeAlias\(/gm) || []).length;
    if (count !== expected) {
        throw new Error("derived unit extraction mismatch: " + count + " vs " + expected);
    }
    lines.push("}");
    lines.push("");
    return lines.join("\n");
}

var output = [
    "package cas",
    "",
    emitParser("mathParser", KAS.parser),
    emitLexerRules("mathParser", KAS.parser),
    emitParser("unitParser", KAS.unitParser),
    emitLexerRules("unitParser", KAS.unitParser),
    emitDerivedUnits()
].join("\n");

fs.writeFileSync(path.join(repoRoot, "tables_generated.go"), output);
require("child_process").execFileSync("gofmt", ["-w", path.join(repoRoot, "tables_generated.go")]);
console.log("wrote tables_generated.go");

var customDir = process.env.KAS_CUSTOM_DIR || path.join(repoRoot, "original-perseus-custom");
if (fs.existsSync(path.join(customDir, "dist", "index.js"))) {
    var custom = require("./loadcustom.js")();
    var customOutput = [
        "package cas",
        "",
        emitParser("customParser", custom.parser),
        emitLexerRules("customParser", custom.parser)
    ].join("\n");
    fs.writeFileSync(path.join(repoRoot, "tables_custom_generated.go"), customOutput);
    require("child_process").execFileSync("gofmt", ["-w", path.join(repoRoot, "tables_custom_generated.go")]);
    console.log("wrote tables_custom_generated.go");
}
