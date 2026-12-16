var __bits = (function() {
    var view = new DataView(new ArrayBuffer(8));
    var pad = function(value) {
        return ("00000000" + value.toString(16)).slice(-8);
    };
    return function(x) {
        if (x !== x) {
            return "nan";
        }
        view.setFloat64(0, x);
        return pad(view.getUint32(0)) + pad(view.getUint32(4));
    };
})();

var __enc = function(value) {
    if (typeof value === "number") {
        return "n:" + __bits(value);
    }
    if (typeof value === "string") {
        return "s:" + value;
    }
    if (typeof value === "boolean") {
        return "b:" + value;
    }
    if (value === undefined) {
        return "u";
    }
    if (value === null) {
        return "null";
    }
    if (Array.isArray(value)) {
        return "a:[" + value.map(__enc).join(",") + "]";
    }
    return "o:object";
};

var __values = [1.5, -2.25, 0, 3, 0.7, 10, -1, 2];

var __definitions = {
    f: ["x^2+1", function(x) { return x * x + 1; }],
    g: ["2x-3", function(x) { return 2 * x - 3; }],
    h: ["x/2", function(x) { return x / 2; }]
};

var __vars = function(expr, shift, functions, compiled) {
    var vars = {};
    expr.getVars().forEach(function(name, index) {
        vars[name] = __values[(index + shift) % __values.length];
    });
    (functions || []).forEach(function(name) {
        var definition = __definitions[name] || ["x", function(x) { return x; }];
        vars[name] = definition[compiled ? 1 : 0];
    });
    return vars;
};

var __triple = function(expr) {
    return [expr.repr(), expr.print(), expr.tex()];
};

var __units = function(expr) {
    return expr.getUnits().map(function(entry) {
        return [entry.unit, entry.pow];
    });
};

var __comparison = function(result) {
    return [
        !!result.equal,
        result.message == null ? "" : result.message,
        !!result.wrongVariableCase,
        !!result.wrongVariableNames
    ];
};

var __ops = {
    print: function(e) { return e.print(); },
    repr: function(e) { return e.repr(); },
    tex: function(e) { return e.tex(); },
    asTex: function(e) { return e.asTex(); },
    asTex_plain: function(e) { return e.asTex({display: false, dynamic: false, times: false}); },
    asTex_times: function(e) { return e.asTex({display: false, dynamic: true, times: true}); },
    asTex_display: function(e) { return e.asTex({display: true, dynamic: false, times: true}); },
    normalize: function(e) { return __triple(e.normalize()); },
    strip: function(e) { return __triple(e.strip()); },
    strip_normalize: function(e) { return e.strip().normalize().print(); },
    expand: function(e) { return __triple(e.expand()); },
    factor: function(e) { return __triple(e.factor()); },
    factor_keepNegative: function(e) { return __triple(e.factor({keepNegative: true})); },
    collect: function(e) { return __triple(e.collect()); },
    collect_precise: function(e) { return __triple(e.collect({preciseFloats: true})); },
    expand_collect: function(e) { return __triple(e.expand().collect()); },
    factor_collect: function(e) { return __triple(e.factor().collect()); },
    simplify: function(e) { return __triple(e.simplify()); },
    simplify_once: function(e) { return __triple(e.simplify({once: true})); },
    simplify_precise: function(e) { return __triple(e.simplify({preciseFloats: true})); },
    isSimplified: function(e) { return e.isSimplified(); },
    getVars: function(e) { return e.getVars(); },
    getVars_excludeFunc: function(e) { return e.getVars(true); },
    getConsts: function(e) { return e.getConsts(); },
    getUnits: function(e) { return __units(e); },
    getDenominator: function(e) { return __triple(e.getDenominator()); },
    isPositive: function(e) { return e.isPositive(); },
    isNegative: function(e) { return e.isNegative(); },
    isSubtract: function(e) { return e.isSubtract(); },
    isDivide: function(e) { return e.isDivide(); },
    isRoot: function(e) { return e.isRoot(); },
    needsExplicitMul: function(e) { return e.needsExplicitMul(); },
    asPositiveFactor: function(e) { return __triple(e.asPositiveFactor()); },
    negate: function(e) { return __triple(e.negate()); },
    asMul: function(e) { return __triple(e.asMul()); },
    abs: function(e) { return __triple(e.abs()); },
    eval_0: function(e, o) { return e.eval(__vars(e, 0, o.functions, false), o); },
    eval_1: function(e, o) { return e.eval(__vars(e, 1, o.functions, false), o); },
    eval_2: function(e, o) { return e.eval(__vars(e, 2, o.functions, false), o); },
    eval_3: function(e, o) { return e.eval(__vars(e, 3, o.functions, false), o); },
    eval_empty: function(e, o) { return e.eval({}, o); },
    eval_none: function(e) { return e.eval(); },
    codegen: function(e) { return e.codegen(); },
    compile_0: function(e, o) { return e.compile()(__vars(e, 0, o.functions, true)); },
    compile_1: function(e, o) { return e.compile()(__vars(e, 1, o.functions, true)); },
    compile_3: function(e, o) { return e.compile()(__vars(e, 3, o.functions, true)); },
    self_compare: function(e) { return __comparison(KAS.compare(e, e)); },
    self_compare_form: function(e) { return __comparison(KAS.compare(e, e, {form: true})); },
    self_compare_simplify: function(e) { return __comparison(KAS.compare(e, e, {simplify: true})); },
    compare_simplified: function(e) { return __comparison(KAS.compare(e, e.simplify(), {form: true, simplify: true})); },
    compare_expanded: function(e) { return __comparison(KAS.compare(e, e.expand(), {form: true})); },
    compare_factored: function(e) { return __comparison(KAS.compare(e.factor(), e)); },
    compare_negated: function(e) { return __comparison(KAS.compare(e, e.negate())); },
    findGCD_self: function(e) { return __triple(e.findGCD(e)); },
    findGCD_two: function(e) { return __triple(e.findGCD(new KAS.Int(2))); },
    findGCD_x: function(e) { return __triple(e.findGCD(new KAS.Var("x"))); }
};

var __eqOps = {
    isEquality: function(e) { return e.isEquality(); },
    asExpr: function(e) { return __triple(e.asExpr()); },
    asExpr_unfactored: function(e) { return __triple(e.asExpr(true)); },
    solve_x: function(e) { return __triple(e.solveLinearEquationForVariable(new KAS.Var("x"))); },
    solve_y: function(e) { return __triple(e.solveLinearEquationForVariable(new KAS.Var("y"))); }
};

var __pairOps = {
    kas_compare: function(a, b) { return __comparison(KAS.compare(a, b)); },
    kas_compare_form: function(a, b) { return __comparison(KAS.compare(a, b, {form: true})); },
    kas_compare_simplify: function(a, b) { return __comparison(KAS.compare(a, b, {simplify: true})); },
    kas_compare_both: function(a, b) { return __comparison(KAS.compare(a, b, {form: true, simplify: true})); },
    compare: function(a, b) { return a.compare(b); },
    sameForm: function(a, b) { return a.sameForm(b); },
    equals: function(a, b) { return a.equals(b); },
    sameVars: function(a, b) {
        var result = a.sameVars(b);
        return [result.equal, result.equalIgnoringCase];
    },
    findGCD: function(a, b) { return __triple(a.findGCD(b)); },
    add: function(a, b) { return __triple(new KAS.Add(a, b).simplify()); },
    mul: function(a, b) { return __triple(new KAS.Mul(a, b).simplify()); },
    pow: function(a, b) { return __triple(new KAS.Pow(a, b).simplify()); }
};

var __unitOps = {
    unit: function(r) { return __triple(r.unit); },
    unit_simplify: function(r) { return __triple(r.unit.simplify()); },
    unit_collect: function(r) { return __triple(r.unit.collect()); },
    unit_getUnits: function(r) { return __units(r.unit); },
    type: function(r) { return r.type; },
    coefficient: function(r) { return r.coefficient; },
    expr: function(r) { return r.expr === undefined ? undefined : __triple(r.expr); },
    expr_simplify: function(r) { return r.expr === undefined ? undefined : __triple(r.expr.simplify()); },
    expr_collect: function(r) { return r.expr === undefined ? undefined : __triple(r.expr.collect()); },
    expr_getUnits: function(r) { return r.expr === undefined ? undefined : __units(r.expr); },
    expr_eval: function(r) { return r.expr === undefined ? undefined : r.expr.eval({}); }
};

var __parseOptions = function(spec) {
    var options = {};
    if (spec.f) {
        options.functions = spec.f;
    }
    if (spec.d) {
        options.decimal_separator = spec.d;
    }
    return options;
};

var __state = {};

var __invoke = function() {
    try {
        return __enc(__state.action());
    } catch (error) {
        if (error && error.name === "Error") {
            return "E:Error:" + error.message;
        }
        return "E:" + (error && error.name ? error.name : "Unknown");
    }
};
