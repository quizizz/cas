var fs = require("fs");

var count = Number(process.argv[2] || 2000);
var outFile = process.argv[3];
var seed = Number(process.argv[4] || 12345);

function mulberry32(a) {
    return function() {
        a |= 0;
        a = a + 0x6D2B79F5 | 0;
        var t = Math.imul(a ^ a >>> 15, 1 | a);
        t = t + Math.imul(t ^ t >>> 7, 61 | t) ^ t;
        return ((t ^ t >>> 14) >>> 0) / 4294967296;
    };
}

var random = mulberry32(seed);
var buffer = new DataView(new ArrayBuffer(8));

function bits(value) {
    buffer.setFloat64(0, value);
    return ("00000000" + buffer.getUint32(0).toString(16)).slice(-8) + ("00000000" + buffer.getUint32(4).toString(16)).slice(-8);
}

function randomBits() {
    buffer.setUint32(0, (random() * 4294967296) >>> 0);
    buffer.setUint32(4, (random() * 4294967296) >>> 0);
    return buffer.getFloat64(0);
}

var specials = [0, -0, 1, -1, 0.5, -0.5, 2, -2, 3, 10, 0.1, 1 / 3, Math.PI, Math.E, Math.PI / 2, Math.PI / 4, 3 * Math.PI / 4,
    Infinity, -Infinity, NaN, 1e-300, 1e300, 5e-324, 2.2250738585072014e-308, 1.7976931348623157e308, 709.782712893384,
    -745.1332191019411, 0.975, 0.6744, 0.4375, 0.6875, 1.1875, 2.4375, 1e22, 1e-10, 100, 1000, 1024, -1075, 0.9999999999999999,
    1.0000000000000002, 4503599627370496, 9007199254740992, 0.3, 7, 8, 9, 16, 27, 64, 0.25, 1.5, 2.5, -1.5, -2.5, -3, 23];

function scalar(kind) {
    var choice = random();
    if (choice < 0.03) {
        return specials[Math.floor(random() * specials.length)];
    }
    if (kind === "unit") {
        if (choice < 0.6) {
            return random() * 2 - 1;
        }
        if (choice < 0.8) {
            return (random() < 0.5 ? -1 : 1) * (1 - Math.pow(10, -16 * random()));
        }
        return (random() < 0.5 ? -1 : 1) * Math.pow(10, -20 * random());
    }
    if (choice < 0.3) {
        return random() * 20 - 10;
    }
    if (choice < 0.5) {
        return random() * 2000 - 1000;
    }
    if (choice < 0.6) {
        return random() * 4 - 2;
    }
    if (choice < 0.7) {
        return Math.round(random() * 200 - 100);
    }
    if (choice < 0.8) {
        return Math.round(random() * 2000 - 1000) / Math.pow(10, Math.floor(random() * 4));
    }
    if (choice < 0.9) {
        return (random() < 0.5 ? -1 : 1) * Math.pow(10, random() * 40 - 20);
    }
    if (choice < 0.95) {
        return (random() < 0.5 ? -1 : 1) * Math.pow(10, random() * 600 - 300);
    }
    return randomBits();
}

function positive() {
    var value = scalar("any");
    return random() < 0.9 ? Math.abs(value) : value;
}

var lines = [];
var unary = {
    exp: [Math.exp, function() { var v = scalar("any"); return random() < 0.7 ? v : v % 750; }],
    log: [Math.log, positive],
    sin: [Math.sin, function() { return scalar("any"); }],
    cos: [Math.cos, function() { return scalar("any"); }],
    tan: [Math.tan, function() { return scalar("any"); }],
    atan: [Math.atan, function() { return scalar("any"); }],
    asin: [Math.asin, function() { return scalar("unit"); }],
    acos: [Math.acos, function() { return scalar("unit"); }]
};

Object.keys(unary).forEach(function(name) {
    for (var i = 0; i < count; i++) {
        var x = unary[name][1]();
        lines.push(name + " " + bits(x) + " " + bits(unary[name][0](x)));
    }
});

for (var i = 0; i < count * 3; i++) {
    var choice = random();
    var x, y;
    if (choice < 0.4) {
        x = positive();
        y = scalar("any");
    } else if (choice < 0.6) {
        x = scalar("any");
        y = Math.round(random() * 40 - 20);
    } else if (choice < 0.75) {
        x = Math.abs(random() * 20);
        y = random() * 20 - 10;
    } else if (choice < 0.85) {
        x = Math.round(random() * 100);
        y = Math.round(random() * 20 - 10) / Math.round(1 + random() * 9);
    } else if (choice < 0.95) {
        x = Math.pow(10, random() * 6 - 3);
        y = random() * 300 - 150;
    } else {
        x = scalar("any");
        y = scalar("any");
    }
    lines.push("pow " + bits(x) + " " + bits(y) + " " + bits(Math.pow(x, y)));
}

fs.writeFileSync(outFile, lines.join("\n") + "\n");
console.log("wrote " + lines.length + " samples to " + outFile);
