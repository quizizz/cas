var fs = require("fs");
var path = require("path");
var readline = require("readline");

var oldKasDir = process.env.OLDKAS_DIR;
if (!oldKasDir) {
    console.error("set OLDKAS_DIR to the folder holding kas.js and its node_modules");
    process.exit(1);
}
var mongodb = require(path.join(oldKasDir, "node_modules", "mongodb"));
var kas = require(path.join(oldKasDir, "kas.js"));
var correctPow = require("./crpow");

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

function inferGraphType(value) {
    if (Array.isArray(value) && value.length > 0 && value[0] && typeof value[0] === "object" && "plots" in value[0]) {
        return kas.responseAnswerV2Types.GRAPHICAL_OBJECT;
    }
    return kas.responseAnswerV2Types.PLOT_OBJECT;
}

function evaluate(question, response) {
    kas.trace.errors = [];
    var hasAnswer = (response.answerCount || 0) > 0;
    try {
        if (question.type === "EQUATION") {
            var correctAnswer = question.answerOption || {};
            var matcher = correctAnswer.matcher ?? "equivalence";
            var responseValue = hasAnswer ? { value: response.answer, meta: response.answerMeta } : undefined;
            var result = kas.evaluateEquationResponse(responseValue, correctAnswer, matcher);
            return { r: result, e: kas.trace.errors[0] || null };
        }
        var responseAnswer = hasAnswer ? [{ type: inferGraphType(response.answer), value: response.answer }] : [];
        var structure = { graphs: question.graphs, settings: { graphData: question.graphData } };
        var isCorrect = kas.evaluateGraphingQuestion(responseAnswer, question.answer || [], structure);
        return { r: isCorrect ? kas.Result.CORRECT : kas.Result.INCORRECT, e: kas.trace.errors[0] || null };
    } catch (err) {
        return { r: "THROW", e: String(err && err.message ? err.message : err).slice(0, 200) };
    }
}

function seeded(question, response, seed) {
    Math.random = mulberry32(seed);
    Math.pow = process.env.RECHECK_NATIVE_POW === "1" ? nativePow : correctPow;
    try {
        return evaluate(question, response);
    } finally {
        Math.random = nativeRandom;
        Math.pow = nativePow;
    }
}

function same(a, b) {
    return a.r === b.r && (a.e || null) === (b.e || null);
}

async function main() {
    var mode = process.argv[2];
    var runs = parseInt(process.env.RUNS || "15", 10);
    var files = process.argv.slice(3);
    var client = await mongodb.MongoClient.connect(process.env.MONGO_URI || "mongodb://127.0.0.1:27017");
    var db = client.db("kas_parity");
    var questions = db.collection("questions");
    var responses = db.collection("responses");
    var questionCache = new Map();
    var totals = { records: 0, exact: 0, different: 0, resultDifferent: 0 };
    var classes = {};
    var examples = {};
    var out = process.env.RECHECK_OUT ? fs.createWriteStream(process.env.RECHECK_OUT) : null;

    for (var f = 0; f < files.length; f++) {
        var lines = readline.createInterface({ input: fs.createReadStream(files[f]) });
        for await (var line of lines) {
            if (!line) {
                continue;
            }
            var record = JSON.parse(line);
            var question = questionCache.get(record.q);
            if (!question) {
                question = await questions.findOne({ _id: record.q });
                if (questionCache.size > 2000) {
                    questionCache.clear();
                }
                questionCache.set(record.q, question);
            }
            var response = await responses.findOne({ _id: new mongodb.ObjectId(record.sample) }, { projection: { answer: 1, answerMeta: 1, answerCount: 1 } });
            totals.records++;
            var reference = seeded(question, response, record.seed);
            var exact = same(reference, record.go);
            if (exact) {
                totals.exact++;
            } else {
                totals.different++;
                if (reference.r !== record.go.r) {
                    totals.resultDifferent++;
                }
            }
            var label = exact ? "go matches seeded reference" : "go differs from seeded reference";
            if (mode === "flaky") {
                var seen = {};
                for (var i = 0; i < runs; i++) {
                    var attempt = evaluate(question, response);
                    var key = attempt.r + " [" + (attempt.e || "-") + "]";
                    seen[key] = (seen[key] || 0) + 1;
                }
                var keys = Object.keys(seen);
                var storedKey = record.stored.r + " [" + (record.stored.e || "-") + "]";
                var goKey = record.go.r + " [" + (record.go.e || "-") + "]";
                if (keys.length > 1) {
                    label = "reference is random here; " + label;
                } else if (keys[0] === goKey) {
                    label = "reference now agrees with go; " + label;
                } else if (keys[0] === storedKey) {
                    label = "reference stable on stored value; " + label;
                } else {
                    label = "reference stable on a third value; " + label;
                }
                record.runs = seen;
            }
            record.reference = reference;
            classes[label] = classes[label] || { records: 0, responses: 0 };
            classes[label].records++;
            classes[label].responses += record.n || 0;
            examples[label] = examples[label] || [];
            if (examples[label].length < 12) {
                examples[label].push(record);
            }
            if (out && (!exact || mode === "flaky")) {
                record.label = label;
                out.write(JSON.stringify(record) + "\n");
            }
        }
    }
    console.log(JSON.stringify(totals));
    Object.keys(classes).sort().forEach(function(label) {
        console.log(label + ": " + classes[label].records + " records, " + classes[label].responses + " responses");
        if (process.env.SHOW_EXAMPLES) {
            examples[label].forEach(function(example) {
                console.log("    " + JSON.stringify(example).slice(0, 700));
            });
        }
    });
    if (out) {
        out.end();
    }
    await client.close();
}

main().catch(function(err) {
    console.error(err);
    process.exit(1);
});
