package cas

type compiledExpr func(vars Vars) jsValue

func (n *node) compileJS() compiledExpr {
	throwAbstract(n.self)
	return nil
}

func (n *node) Compile() func(vars Vars) float64 {
	n.self.Codegen()
	compiled := n.self.compileJS()
	return func(vars Vars) float64 {
		return compiled(vars).toNumber()
	}
}

func compileAll(terms []Expr) []compiledExpr {
	compiled := make([]compiledExpr, len(terms))
	for i, term := range terms {
		compiled[i] = term.compileJS()
	}
	return compiled
}

func (a *Add) compileJS() compiledExpr {
	terms := compileAll(a.terms)
	return func(vars Vars) jsValue {
		if len(terms) == 0 {
			return jsNum(0)
		}
		memo := terms[0](vars)
		for _, term := range terms[1:] {
			memo = jsAdd(memo, term(vars))
		}
		return memo
	}
}

func (m *Mul) compileJS() compiledExpr {
	terms := compileAll(m.terms)
	return func(vars Vars) jsValue {
		if len(terms) == 0 {
			return jsNum(0)
		}
		memo := terms[0](vars)
		for _, term := range terms[1:] {
			memo = jsNum(memo.toNumber() * term(vars).toNumber())
		}
		return memo
	}
}

func (p *Pow) compileJS() compiledExpr {
	base := p.base.compileJS()
	exp := p.exp.compileJS()
	return func(vars Vars) jsValue {
		baseValue := base(vars).toNumber()
		expValue := exp(vars).toNumber()
		return jsNum(jsPow(baseValue, expValue))
	}
}

func (l *Log) compileJS() compiledExpr {
	base := l.base.compileJS()
	power := l.power.compileJS()
	return func(vars Vars) jsValue {
		powerValue := power(vars).toNumber()
		baseValue := base(vars).toNumber()
		return jsNum(jsLog(powerValue) / jsLog(baseValue))
	}
}

func (t *Trig) compileJS() compiledExpr {
	function := t.function().eval
	arg := t.arg.compileJS()
	return func(vars Vars) jsValue {
		return jsNum(function(arg(vars).toNumber()))
	}
}

func (a *Abs) compileJS() compiledExpr {
	arg := a.arg.compileJS()
	return func(vars Vars) jsValue {
		return jsNum(jsAbs(arg(vars).toNumber()))
	}
}

func compiledLookup(vars Vars, name string) interface{} {
	if vars == nil {
		throwTypeError("Cannot read properties of undefined (reading '" + name + "')")
	}
	return vars[name]
}

func (f *Func) compileJS() compiledExpr {
	arg := f.arg.compileJS()
	name := f.name
	return func(vars Vars) jsValue {
		value := compiledLookup(vars, name)
		argument := arg(vars)
		switch function := value.(type) {
		case func(float64) float64:
			return jsNum(function(argument.toNumber()))
		case func(interface{}) interface{}:
			return toJSValue(function(argument.toNumber()))
		}
		throwTypeError("vars." + name + " is not a function")
		return jsUndefined
	}
}

func (v *Var) compileJS() compiledExpr {
	name := v.prettyPrint()
	return func(vars Vars) jsValue {
		return toJSValue(compiledLookup(vars, name))
	}
}

func (c *Const) compileJS() compiledExpr {
	value := c.evalJS(nil, nil)
	return func(vars Vars) jsValue {
		return value
	}
}

func (u *Unit) compileJS() compiledExpr {
	return func(vars Vars) jsValue {
		return jsNum(1)
	}
}

func (r *Rational) compileJS() compiledExpr {
	value := jsNum(r.n.toNumber() / r.d.toNumber())
	return func(vars Vars) jsValue {
		return value
	}
}

func (f *Float) compileJS() compiledExpr {
	value := jsNum(f.n.toNumber())
	return func(vars Vars) jsValue {
		return value
	}
}
