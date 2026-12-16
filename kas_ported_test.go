package cas

import (
	"math"
	"testing"
)

var _ = math.Pi

func TestKASParsingEmpty(t *testing.T) {
	checkPrint(t, "", "", nil)
}

func TestKASParsingPositiveAndNegativePrimitives(t *testing.T) {
	checkPrint(t, "0", "0", nil)
	checkPrint(t, "1.", "1", nil)
	checkPrint(t, "3.14", "3.14", nil)
	checkPrint(t, ".14", "0.14", nil)
	checkPrint(t, "pi", "pi", nil)
	checkPrint(t, "e", "e", nil)
	checkPrint(t, "x", "x", nil)
	checkPrint(t, "theta", "theta", nil)
	checkPrint(t, "-0", "-1*0", nil)
	checkPrint(t, "-1.", "-1", nil)
	checkPrint(t, "-3.14", "-3.14", nil)
	checkPrint(t, "-.14", "-0.14", nil)
	checkPrint(t, "-pi", "-1*pi", nil)
	checkPrint(t, "-e", "-1*e", nil)
	checkPrint(t, "-theta", "-1*theta", nil)
}

func TestKASParsingLaTeXConstants(t *testing.T) {
	checkPrint(t, "\\theta", "theta", nil)
	checkPrint(t, "\\pi", "pi", nil)
	checkPrint(t, "\\phi", "phi", nil)
}

func TestKASParsingIgnoreTeXSpaces(t *testing.T) {
	checkPrint(t, "a\\space b", "a*b", nil)
	checkPrint(t, "a\\ b", "a*b", nil)
}

func TestKASParsingPositiveAndNegativeRationals(t *testing.T) {
	checkPrint(t, "1/2", "1/2", nil)
	checkPrint(t, "-1/2", "-1/2", nil)
	checkPrint(t, "1/-2", "-1/2", nil)
	checkPrint(t, "-1/-2", "-1*-1/2", nil)
	checkPrint(t, "42/42", "42/42", nil)
	checkPrint(t, "42/1", "42/1", nil)
	checkPrint(t, "0/42", "0/42", nil)
	checkPrint(t, "2 (1/2)", "2*1/2", nil)
	checkPrint(t, "1/2 1/2", "1/2*1/2", nil)
	checkPrint(t, "-1/2", "-1/2", nil)
	checkPrint(t, "1/2 2", "1/2*2", nil)
}

func TestKASParsingRationalsUsingFrac(t *testing.T) {
	checkPrint(t, "\\frac{1}{2}", "1/2", nil)
	checkPrint(t, "\\frac{-1}{2}", "-1/2", nil)
	checkPrint(t, "\\frac{1}{-2}", "-1/2", nil)
	checkPrint(t, "\\frac{-1}{-2}", "-1*-1/2", nil)
	checkPrint(t, "\\frac{42}{42}", "42/42", nil)
	checkPrint(t, "\\frac{42}{1}", "42/1", nil)
	checkPrint(t, "\\frac{0}{42}", "0/42", nil)
	checkPrint(t, "2\\frac{1}{2}", "2*1/2", nil)
	checkPrint(t, "\\frac{1}{2}\\frac{1}{2}", "1/2*1/2", nil)
	checkPrint(t, "-\\frac{1}{2}", "-1/2", nil)
	checkPrint(t, "\\frac{1}{2}2", "1/2*2", nil)
}

func TestKASParsingRationalsUsingDfrac(t *testing.T) {
	checkPrint(t, "\\dfrac{1}{2}", "1/2", nil)
	checkPrint(t, "\\dfrac{-1}{2}", "-1/2", nil)
	checkPrint(t, "\\dfrac{1}{-2}", "-1/2", nil)
	checkPrint(t, "\\dfrac{-1}{-2}", "-1*-1/2", nil)
	checkPrint(t, "\\dfrac{42}{42}", "42/42", nil)
	checkPrint(t, "\\dfrac{42}{1}", "42/1", nil)
	checkPrint(t, "\\dfrac{0}{42}", "0/42", nil)
	checkPrint(t, "2\\dfrac{1}{2}", "2*1/2", nil)
	checkPrint(t, "\\dfrac{1}{2}\\dfrac{1}{2}", "1/2*1/2", nil)
	checkPrint(t, "-\\dfrac{1}{2}", "-1/2", nil)
	checkPrint(t, "\\dfrac{1}{2}2", "1/2*2", nil)
}

func TestKASParsingParens(t *testing.T) {
	checkPrint(t, "(0)", "0", nil)
	checkPrint(t, "(ab)", "a*b", nil)
	checkPrint(t, "(a/b)", "a*b^(-1)", nil)
	checkPrint(t, "(a^b)", "a^(b)", nil)
	checkPrint(t, "(ab)c", "a*b*c", nil)
	checkPrint(t, "a(bc)", "a*b*c", nil)
	checkPrint(t, "a+(b+c)", "a+b+c", nil)
	checkPrint(t, "(a+b)+c", "a+b+c", nil)
	checkPrint(t, "a(b+c)", "a*(b+c)", nil)
	checkPrint(t, "(a+b)^c", "(a+b)^(c)", nil)
	checkPrint(t, "(ab)^c", "(a*b)^(c)", nil)
}

func TestKASParsingSubscripts(t *testing.T) {
	checkPrint(t, "a", "a", nil)
	checkPrint(t, "a_0", "a_(0)", nil)
	checkPrint(t, "a_i", "a_(i)", nil)
	checkPrint(t, "a_n", "a_(n)", nil)
	checkPrint(t, "a_n+1", "a_(n)+1", nil)
	checkPrint(t, "a_(n+1)", "a_(n+1)", nil)
	checkPrint(t, "a_{n+1}", "a_(n+1)", nil)
}

func TestKASParsingNegation(t *testing.T) {
	checkPrint(t, "-x", "-1*x", nil)
	checkPrint(t, "--x", "-1*-1*x", nil)
	checkPrint(t, "---x", "-1*-1*-1*x", nil)
	checkPrint(t, "-1", "-1", nil)
	checkPrint(t, "--1", "-1*-1", nil)
	checkPrint(t, "---1", "-1*-1*-1", nil)
	checkPrint(t, "-3x", "-3*x", nil)
	checkPrint(t, "--3x", "-1*-3*x", nil)
	checkPrint(t, "-x*3", "x*-3", nil)
	checkPrint(t, "--x*3", "-1*x*-3", nil)
	checkPrint(t, "\u2212x", "-1*x", nil)
}

func TestKASParsingAdditionAndSubtraction(t *testing.T) {
	checkPrint(t, "a+b", "a+b", nil)
	checkPrint(t, "a-b", "a+-1*b", nil)
	checkPrint(t, "a--b", "a+-1*-1*b", nil)
	checkPrint(t, "a---b", "a+-1*-1*-1*b", nil)
	checkPrint(t, "2-4", "2+-4", nil)
	checkPrint(t, "2--4", "2+-1*-4", nil)
	checkPrint(t, "2---4", "2+-1*-1*-4", nil)
	checkPrint(t, "2-x*4", "2+x*-4", nil)
	checkPrint(t, "1-2+a-b+pi-e", "1+-2+a+-1*b+pi+-1*e", nil)
	checkPrint(t, "x+1", "x+1", nil)
	checkPrint(t, "x-1", "x+-1", nil)
	checkPrint(t, "(x-1)", "x+-1", nil)
	checkPrint(t, "a(x-1)", "a*(x+-1)", nil)
	checkPrint(t, "a\u2212b", "a+-1*b", nil)
}

func TestKASParsingMultiplication(t *testing.T) {
	checkPrint(t, "a*b", "a*b", nil)
	checkPrint(t, "-a*b", "-1*a*b", nil)
	checkPrint(t, "a*-b", "a*-1*b", nil)
	checkPrint(t, "-ab", "-1*a*b", nil)
	checkPrint(t, "-a*b", "-1*a*b", nil)
	checkPrint(t, "-(ab)", "-1*a*b", nil)
	checkPrint(t, "a\u00b7b", "a*b", nil)
	checkPrint(t, "a\u00d7b", "a*b", nil)
	checkPrint(t, "a\\cdotb", "a*b", nil)
	checkPrint(t, "a\\timesb", "a*b", nil)
	checkPrint(t, "a\\astb", "a*b", nil)
}

func TestKASParsingDivision(t *testing.T) {
	checkPrint(t, "a/b", "a*b^(-1)", nil)
	checkPrint(t, "a/bc", "a*b^(-1)*c", nil)
	checkPrint(t, "(ab)/c", "a*b*c^(-1)", nil)
	checkPrint(t, "ab/c", "a*b*c^(-1)", nil)
	checkPrint(t, "ab/cd", "a*b*c^(-1)*d", nil)
	checkPrint(t, "a\\divb", "a*b^(-1)", nil)
	checkPrint(t, "a\u00f7b", "a*b^(-1)", nil)
}

func TestKASParsingExponentiation(t *testing.T) {
	checkPrint(t, "x^y", "x^(y)", nil)
	checkPrint(t, "x^y^z", "x^(y^(z))", nil)
	checkPrint(t, "x^yz", "x^(y)*z", nil)
	checkPrint(t, "-x^2", "-1*x^(2)", nil)
	checkPrint(t, "-(x^2)", "-1*x^(2)", nil)
	checkPrint(t, "0-x^2", "0+-1*x^(2)", nil)
	checkPrint(t, "x^-y", "x^(-1*y)", nil)
	checkPrint(t, "x^(-y)", "x^(-1*y)", nil)
	checkPrint(t, "x^-(y)", "x^(-1*y)", nil)
	checkPrint(t, "x^-(-y)", "x^(-1*-1*y)", nil)
	checkPrint(t, "x^--y", "x^(-1*-1*y)", nil)
	checkPrint(t, "x^-yz", "x^(-1*y)*z", nil)
	checkPrint(t, "x^-y^z", "x^(-1*y^(z))", nil)
	checkPrint(t, "x**y", "x^(y)", nil)
	checkPrint(t, "x^{a}", "x^(a)", nil)
	checkPrint(t, "x^{ab}", "x^(a*b)", nil)
}

func TestKASParsingSquareRoot(t *testing.T) {
	checkPrint(t, "sqrt(x)", "x^(1/2)", nil)
	checkPrint(t, "sqrt(x)y", "x^(1/2)*y", nil)
	checkPrint(t, "1/sqrt(x)", "x^(-1/2)", nil)
	checkPrint(t, "1/sqrt(x)y", "x^(-1/2)*y", nil)
	checkPrint(t, "sqrt(2)/2", "2^(1/2)*1/2", nil)
	checkPrint(t, "sqrt(2)^2", "(2^(1/2))^(2)", nil)
	checkPrint(t, "\\sqrt(x)", "x^(1/2)", nil)
	checkPrint(t, "\\sqrt(x)y", "x^(1/2)*y", nil)
	checkPrint(t, "1/\\sqrt(x)", "x^(-1/2)", nil)
	checkPrint(t, "1/\\sqrt(x)y", "x^(-1/2)*y", nil)
	checkPrint(t, "\\sqrt(2)/2", "2^(1/2)*1/2", nil)
	checkPrint(t, "\\sqrt(2)^2", "(2^(1/2))^(2)", nil)
	checkPrint(t, "\\sqrt{2}", "2^(1/2)", nil)
	checkPrint(t, "\\sqrt{2+2}", "(2+2)^(1/2)", nil)
}

func TestKASParsingNthRoot(t *testing.T) {
	checkPrint(t, "sqrt[3]{x}", "x^(1/3)", nil)
	checkPrint(t, "sqrt[4]{x}y", "x^(1/4)*y", nil)
	checkPrint(t, "1/sqrt[5]{x}", "x^(-1/5)", nil)
	checkPrint(t, "1/sqrt[7]{x}y", "x^(-1/7)*y", nil)
	checkPrint(t, "sqrt[3]{2}/2", "2^(1/3)*1/2", nil)
	checkPrint(t, "sqrt[3]{2}^2", "(2^(1/3))^(2)", nil)
	checkPrint(t, "\\sqrt[4]{x}", "x^(1/4)", nil)
	checkPrint(t, "\\sqrt[4]{x}y", "x^(1/4)*y", nil)
	checkPrint(t, "1/\\sqrt[4]{x}", "x^(-1/4)", nil)
	checkPrint(t, "1/\\sqrt[4]{x}y", "x^(-1/4)*y", nil)
	checkPrint(t, "\\sqrt[5]{2}/2", "2^(1/5)*1/2", nil)
	checkPrint(t, "\\sqrt[5]{2}^2", "(2^(1/5))^(2)", nil)
	checkPrint(t, "\\sqrt[6]{2}", "2^(1/6)", nil)
	checkPrint(t, "\\sqrt[6]{2+2}", "(2+2)^(1/6)", nil)
	checkPrint(t, "\\sqrt[2]{2}", "2^(1/2)", nil)
	checkPrint(t, "\\sqrt[2]{2+2}", "(2+2)^(1/2)", nil)
}

func TestKASParsingAbsoluteValue(t *testing.T) {
	checkPrint(t, "abs(x)", "abs(x)", nil)
	checkPrint(t, "abs(abs(x))", "abs(abs(x))", nil)
	checkPrint(t, "abs(x)abs(y)", "abs(x)*abs(y)", nil)
	checkPrint(t, "|x|", "abs(x)", nil)
	checkPrint(t, "||x||", "abs(abs(x))", nil)
	checkPrint(t, "|x|*|y|", "abs(x)*abs(y)", nil)
	checkPrint(t, "\\abs(x)", "abs(x)", nil)
	checkPrint(t, "\\abs(\\abs(x))", "abs(abs(x))", nil)
	checkPrint(t, "\\abs(x)\\abs(y)", "abs(x)*abs(y)", nil)
	checkPrint(t, "\\left|x\\right|", "abs(x)", nil)
	checkPrint(t, "\\left|\\left|x\\right|\\right|", "abs(abs(x))", nil)
	checkPrint(t, "\\left|x\\right|\\left|y\\right|", "abs(x)*abs(y)", nil)
}

func TestKASParsingLogarithms(t *testing.T) {
	checkPrint(t, "lnx", "ln(x)", nil)
	checkPrint(t, "ln x", "ln(x)", nil)
	checkPrint(t, "ln x^y", "ln(x^(y))", nil)
	checkPrint(t, "ln xy", "ln(x*y)", nil)
	checkPrint(t, "ln x/y", "ln(x*y^(-1))", nil)
	checkPrint(t, "ln x+y", "ln(x)+y", nil)
	checkPrint(t, "ln x-y", "ln(x)+-1*y", nil)
	checkPrint(t, "ln xyz", "ln(x*y*z)", nil)
	checkPrint(t, "ln xy/z", "ln(x*y*z^(-1))", nil)
	checkPrint(t, "ln xy/z+1", "ln(x*y*z^(-1))+1", nil)
	checkPrint(t, "ln x(y)", "ln(x)*y", nil)
	checkPrint(t, "logx", "log_(10) (x)", nil)
	checkPrint(t, "log x", "log_(10) (x)", nil)
	checkPrint(t, "log_2x", "log_(2) (x)", nil)
	checkPrint(t, "log _ 2 x", "log_(2) (x)", nil)
	checkPrint(t, "log_bx_0", "log_(b) (x_(0))", nil)
	checkPrint(t, "log_x_0b", "log_(x_(0)) (b)", nil)
	checkPrint(t, "log_2.5x", "log_(2.5) (x)", nil)
	checkPrint(t, "ln ln x", "ln(ln(x))", nil)
	checkPrint(t, "ln x ln y", "ln(x)*ln(y)", nil)
	checkPrint(t, "ln x/ln y", "ln(x)*ln(y)^(-1)", nil)
	checkPrint(t, "\\lnx", "ln(x)", nil)
	checkPrint(t, "\\ln x", "ln(x)", nil)
	checkPrint(t, "\\ln x^y", "ln(x^(y))", nil)
	checkPrint(t, "\\ln xy", "ln(x*y)", nil)
	checkPrint(t, "\\ln x/y", "ln(x*y^(-1))", nil)
	checkPrint(t, "\\ln x+y", "ln(x)+y", nil)
	checkPrint(t, "\\ln x-y", "ln(x)+-1*y", nil)
	checkPrint(t, "\\logx", "log_(10) (x)", nil)
	checkPrint(t, "\\log x", "log_(10) (x)", nil)
	checkPrint(t, "\\log_2x", "log_(2) (x)", nil)
	checkPrint(t, "\\log _ 2 x", "log_(2) (x)", nil)
	checkPrint(t, "\\log_bx_0", "log_(b) (x_(0))", nil)
	checkPrint(t, "\\log_x_0b", "log_(x_(0)) (b)", nil)
	checkPrint(t, "\\log_2.5x", "log_(2.5) (x)", nil)
	checkPrint(t, "\\frac{\\logx}{y}", "log_(10) (x)*y^(-1)", nil)
	checkPrint(t, "\\frac{\\log x}{y}", "log_(10) (x)*y^(-1)", nil)
}

func TestKASParsingTrigFunctions(t *testing.T) {
	checkPrint(t, "sinx", "sin(x)", nil)
	checkPrint(t, "\\sinx", "sin(x)", nil)
	checkPrint(t, "cosx", "cos(x)", nil)
	checkPrint(t, "\\cosx", "cos(x)", nil)
	checkPrint(t, "tanx", "tan(x)", nil)
	checkPrint(t, "\\tanx", "tan(x)", nil)
	checkPrint(t, "cscx", "csc(x)", nil)
	checkPrint(t, "\\cscx", "csc(x)", nil)
	checkPrint(t, "secx", "sec(x)", nil)
	checkPrint(t, "\\secx", "sec(x)", nil)
	checkPrint(t, "cotx", "cot(x)", nil)
	checkPrint(t, "\\cotx", "cot(x)", nil)
	checkPrint(t, "arcsinx", "arcsin(x)", nil)
	checkPrint(t, "\\arcsinx", "arcsin(x)", nil)
	checkPrint(t, "arccosx", "arccos(x)", nil)
	checkPrint(t, "\\arccosx", "arccos(x)", nil)
	checkPrint(t, "arctanx", "arctan(x)", nil)
	checkPrint(t, "\\arctanx", "arctan(x)", nil)
	checkPrint(t, "arccscx", "arccsc(x)", nil)
	checkPrint(t, "\\arccscx", "arccsc(x)", nil)
	checkPrint(t, "arcsecx", "arcsec(x)", nil)
	checkPrint(t, "\\arcsecx", "arcsec(x)", nil)
	checkPrint(t, "arccotx", "arccot(x)", nil)
	checkPrint(t, "\\arccotx", "arccot(x)", nil)
	checkPrint(t, "sin^-1 x", "arcsin(x)", nil)
	checkPrint(t, "\\sin^-1 x", "arcsin(x)", nil)
	checkPrint(t, "(sinx)^2", "sin(x)^(2)", nil)
	checkPrint(t, "sin^2x", "sin(x)^(2)", nil)
	checkPrint(t, "sin^2(x)", "sin(x)^(2)", nil)
	checkPrint(t, "sin^2 x", "sin(x)^(2)", nil)
	checkPrint(t, "(sin^2x)", "sin(x)^(2)", nil)
	checkPrint(t, "sin xy", "sin(x*y)", nil)
	checkPrint(t, "sin x(y)", "sin(x)*y", nil)
	checkPrint(t, "sin x/y", "sin(x*y^(-1))", nil)
	checkPrint(t, "(sin x)/y", "sin(x)*y^(-1)", nil)
	checkPrint(t, "sin sin x", "sin(sin(x))", nil)
	checkPrint(t, "sin x sin y", "sin(x)*sin(y)", nil)
	checkPrint(t, "sin x/sin y", "sin(x)*sin(y)^(-1)", nil)
	checkPrint(t, "1/(sinx)^2", "sin(x)^(-2)", nil)
	checkPrint(t, "1/sin^2x", "sin(x)^(-2)", nil)
	checkPrint(t, "1/sin^2(x)", "sin(x)^(-2)", nil)
	checkPrint(t, "1/(sin^2x)", "sin(x)^(-2)", nil)
	checkPrint(t, "sin(theta)", "sin(theta)", nil)
	checkPrint(t, "\\sin(\\theta)", "sin(theta)", nil)
}

func TestKASParsingHyperbolicFunctions(t *testing.T) {
	checkPrint(t, "sinh xy", "sinh(x*y)", nil)
	checkPrint(t, "1/(sinhx)^2", "sinh(x)^(-2)", nil)
	checkPrint(t, "\\sinh(\\theta)", "sinh(theta)", nil)
}

func TestKASParsingFormulas(t *testing.T) {
	checkPrint(t, "mx+b", "m*x+b", nil)
	checkPrint(t, "v^2/r", "v^(2)*r^(-1)", nil)
	checkPrint(t, "4/3pir^3", "4/3*pi*r^(3)", nil)
	checkPrint(t, "4/3\u03c0r^3", "4/3*pi*r^(3)", nil)
	checkPrint(t, "sin^2 x + cos^2 x = 1", "sin(x)^(2)+cos(x)^(2)=1", nil)
}

func TestKASParsingFactors(t *testing.T) {
	checkPrint(t, "(6x+1)(x-1)", "(6*x+1)*(x+-1)", nil)
}

func TestKASParsingWhitespace(t *testing.T) {
	checkPrint(t, "12/3", "12/3", nil)
	checkPrint(t, "12 /3", "12/3", nil)
	checkPrint(t, "12/ 3", "12/3", nil)
	checkPrint(t, "xy", "x*y", nil)
	checkPrint(t, "x y", "x*y", nil)
}

func TestKASParsingEquations(t *testing.T) {
	checkPrint(t, "y=x", "y=x", nil)
	checkPrint(t, "y=x^2", "y=x^(2)", nil)
	checkPrint(t, "1<2", "1<2", nil)
	checkPrint(t, "1<=2", "1<=2", nil)
	checkPrint(t, "1\\le2", "1<=2", nil)
	checkPrint(t, "2>1", "2>1", nil)
	checkPrint(t, "2>=1", "2>=1", nil)
	checkPrint(t, "2\\ge1", "2>=1", nil)
	checkPrint(t, "1<>2", "1<>2", nil)
	checkPrint(t, "1=/=2", "1<>2", nil)
	checkPrint(t, "1\\ne2", "1<>2", nil)
	checkPrint(t, "1\\neq2", "1<>2", nil)
	checkPrint(t, "a\u2260b", "a<>b", nil)
	checkPrint(t, "a\u2264b", "a<=b", nil)
	checkPrint(t, "a\u2265b", "a>=b", nil)
}

func TestKASParsingFunctionVariables(t *testing.T) {
	checkPrint(t, "f(x)", "f*x", nil)
	checkPrint(t, "f(x)", "f(x)", &ParseOptions{Functions: []string{"f"}})
	checkPrint(t, "f(x+y)", "f(x+y)", &ParseOptions{Functions: []string{"f"}})
	checkPrint(t, "f(x)g(x)", "f(x)*g(x)", &ParseOptions{Functions: []string{"f", "g"}})
	checkPrint(t, "f(g(h(x)))", "f(g(h(x)))", &ParseOptions{Functions: []string{"f", "g", "h"}})
	checkPrint(t, "f\\left(x\\right)", "f*x", nil)
	checkPrint(t, "f\\left(x\\right)", "f(x)", &ParseOptions{Functions: []string{"f"}})
	checkPrint(t, "f\\left(x+y\\right)", "f(x+y)", &ParseOptions{Functions: []string{"f"}})
	checkPrint(t, "f\\left(x\\right)g\\left(x\\right)", "f(x)*g(x)", &ParseOptions{Functions: []string{"f", "g"}})
	checkPrint(t, "f\\left(g\\left(h\\left(x\\right)\\right)\\right)", "f(g(h(x)))", &ParseOptions{Functions: []string{"f", "g", "h"}})
}

func TestKASParsingStructure(t *testing.T) {
	checkRepr(t, "", "Add()", nil)
	checkRepr(t, "1.", "1", nil)
	checkRepr(t, "1/2", "1/2", nil)
	checkRepr(t, "1/-2", "-1/2", nil)
	checkRepr(t, "x/-2", "Mul(Var(x),-1/2)", nil)
	checkRepr(t, "a+b", "Add(Var(a),Var(b))", nil)
	checkRepr(t, "a+b+c", "Add(Var(a),Var(b),Var(c))", nil)
	checkRepr(t, "a-b", "Add(Var(a),Mul(-1,Var(b)))", nil)
	checkRepr(t, "a-b+c", "Add(Var(a),Mul(-1,Var(b)),Var(c))", nil)
	checkRepr(t, "abc", "Mul(Var(a),Var(b),Var(c))", nil)
	checkRepr(t, "a/bc", "Mul(Var(a),Pow(Var(b),-1),Var(c))", nil)
	checkRepr(t, "a*(b+c)", "Mul(Var(a),Add(Var(b),Var(c)))", nil)
	checkRepr(t, "x--y", "Add(Var(x),Mul(-1,-1,Var(y)))", nil)
	checkRepr(t, "--y", "Mul(-1,-1,Var(y))", nil)
	checkRepr(t, "e", "Const(e)", nil)
	checkRepr(t, "2e", "Mul(2,Const(e))", nil)
	checkRepr(t, "2e^x", "Mul(2,Pow(Const(e),Var(x)))", nil)
	checkRepr(t, "cdef", "Mul(Var(c),Var(d),Const(e),Var(f))", nil)
	checkRepr(t, "pi", "Const(pi)", nil)
	checkRepr(t, "pi^2", "Pow(Const(pi),2)", nil)
	checkRepr(t, "pir", "Mul(Const(pi),Var(r))", nil)
	checkRepr(t, "pir^2", "Mul(Const(pi),Pow(Var(r),2))", nil)
	checkRepr(t, "y=x^2", "Eq(Var(y),=,Pow(Var(x),2))", nil)
	checkRepr(t, "log_2x", "Log(2,Var(x))", nil)
	checkRepr(t, "f(x+y)", "Mul(Var(f),Add(Var(x),Var(y)))", nil)
	checkRepr(t, "f(x+y)", "Func(f,Add(Var(x),Var(y)))", &ParseOptions{Functions: []string{"f"}})
	checkRepr(t, "sin(theta)", "Trig(sin,Var(theta))", nil)
	checkRepr(t, "tanh(theta)", "Trig(tanh,Var(theta))", nil)
	checkRepr(t, "-x*3", "Mul(Var(x),-3)", nil)
	checkRepr(t, "sin -x*3", "Trig(sin,Mul(Var(x),-3))", nil)
}

func TestKASRenderingPositiveAndNegativePrimitives(t *testing.T) {
	checkTex(t, "0", "0", nil)
	checkTex(t, "-1", "-1", nil)
	checkTex(t, "--1", "--1", nil)
	checkTex(t, "-2", "-2", nil)
	checkTex(t, "--2", "--2", nil)
	checkTex(t, "x", "x", nil)
	checkTex(t, "theta", "\\theta", nil)
	checkTex(t, "1/2", "\\frac{1}{2}", nil)
	checkTex(t, "-1/2", "-\\frac{1}{2}", nil)
	checkTex(t, "1/-2", "-\\frac{1}{2}", nil)
	checkTex(t, "-1/-2", "--\\frac{1}{2}", nil)
}

func TestKASRenderingAddition(t *testing.T) {
	checkTex(t, "1-2", "1-2", nil)
	checkTex(t, "a+b", "a+b", nil)
	checkTex(t, "a-b", "a-b", nil)
	checkTex(t, "a-1b", "a-1b", nil)
	checkTex(t, "a+-b", "a+-b", nil)
	checkTex(t, "a+-1b", "a+-1b", nil)
}

func TestKASRenderingMultiplication(t *testing.T) {
	checkTex(t, "ab", "ab", nil)
	checkTex(t, "a*b", "ab", nil)
	checkTex(t, "a/b", "\\frac{a}{b}", nil)
	checkTex(t, "a/bc/d", "\\frac{ac}{bd}", nil)
	checkTex(t, "1/(x+y)", "\\frac{1}{x+y}", nil)
	checkTex(t, "2/(x+y)", "\\frac{2}{x+y}", nil)
	checkTex(t, "(z+2)/(x+y)", "\\frac{z+2}{x+y}", nil)
	checkTex(t, "(z+2)/4", "\\frac{z+2}{4}", nil)
}

func TestKASRenderingRationalExpressions(t *testing.T) {
	checkTex(t, "x+1/2", "x+\\frac{1}{2}", nil)
	checkTex(t, "x-1/2", "x-\\frac{1}{2}", nil)
	checkTex(t, "1/2x", "\\frac{1}{2}x", nil)
	checkTex(t, "1/2x/y", "\\frac{1}{2}\\frac{x}{y}", nil)
	checkTex(t, "5*1/2x/y", "\\frac{1}{2}\\frac{5x}{y}", nil)
	checkTex(t, "1/2*4*x/y", "\\frac{1}{2}\\frac{4x}{y}", nil)
	checkTex(t, "-1/2x", "-\\frac{1}{2}x", nil)
	checkTex(t, "a-1/2x", "a-\\frac{1}{2}x", nil)
	checkTex(t, "1/(2x)", "\\frac{1}{2x}", nil)
	checkTex(t, "8/(7p^4)", "\\frac{8}{7p^{4}}", nil)
	checkTex(t, "x/2", "\\frac{x}{2}", nil)
	checkTex(t, "1x/2", "\\frac{1x}{2}", nil)
	checkTex(t, "-x/2", "-\\frac{x}{2}", nil)
	checkTex(t, "x/-2", "-\\frac{x}{2}", nil)
	checkTex(t, "x/-2/-3", "--\\frac{x}{2 \\cdot 3}", nil)
	checkTex(t, "--x/2/3", "--\\frac{x}{2 \\cdot 3}", nil)
	checkTex(t, "a-x/2", "a-\\frac{x}{2}", nil)
	checkTex(t, "1*-2", "1 \\cdot -2", nil)
	checkTex(t, "1*-2*3", "1 \\cdot -2 \\cdot 3", nil)
	checkTex(t, "1*-2*3/4", "1 \\cdot -2 \\cdot \\frac{3}{4}", nil)
	checkTex(t, "1*-2*3/4/5", "1 \\cdot -2 \\cdot \\frac{3}{4} \\cdot \\frac{1}{5}", nil)
	checkTex(t, "1/2*1/2", "\\frac{1}{2} \\cdot \\frac{1}{2}", nil)
}

func TestKASRenderingExponentiation(t *testing.T) {
	checkTex(t, "x^y", "x^{y}", nil)
	checkTex(t, "xy^z", "xy^{z}", nil)
	checkTex(t, "(xy)^z", "(xy)^{z}", nil)
	checkTex(t, "(x+y)^z", "(x+y)^{z}", nil)
	checkTex(t, "x^(yz)", "x^{yz}", nil)
	checkTex(t, "x^-(yz)", "x^{-yz}", nil)
	checkTex(t, "x^(y+z)", "x^{y+z}", nil)
	checkTex(t, "x^-(y+z)", "x^{-(y+z)}", nil)
	checkTex(t, "(x^y)^z", "(x^{y})^{z}", nil)
	checkTex(t, "pir^2", "\\pi r^{2}", nil)
}

func TestKASRenderingSquareRoot(t *testing.T) {
	checkTex(t, "sqrt(x)", "\\sqrt{x}", nil)
	checkTex(t, "sqrt(x)y", "\\sqrt{x}y", nil)
	checkTex(t, "1/sqrt(x)", "\\frac{1}{\\sqrt{x}}", nil)
	checkTex(t, "1/sqrt(x)y", "\\frac{y}{\\sqrt{x}}", nil)
	checkTex(t, "sqrt(2)/2", "\\frac{\\sqrt{2}}{2}", nil)
	checkTex(t, "sqrt(2)^2", "(\\sqrt{2})^{2}", nil)
}

func TestKASRenderingNthRoot(t *testing.T) {
	checkTex(t, "sqrt[z]{x}", "x^{\\frac{1}{z}}", nil)
	checkTex(t, "sqrt[3]{x}", "\\sqrt[3]{x}", nil)
	checkTex(t, "sqrt[3]{x}z", "\\sqrt[3]{x}z", nil)
	checkTex(t, "1/sqrt[4]{x}", "\\frac{1}{\\sqrt[4]{x}}", nil)
	checkTex(t, "1/sqrt[4]{x}y", "\\frac{y}{\\sqrt[4]{x}}", nil)
	checkTex(t, "sqrt[9]{2}/2", "\\frac{\\sqrt[9]{2}}{2}", nil)
	checkTex(t, "sqrt[9]{2}^2", "(\\sqrt[9]{2})^{2}", nil)
}

func TestKASRenderingAbsoluteValue(t *testing.T) {
	checkTex(t, "|x|", "\\left|x\\right|", nil)
	checkTex(t, "|x|y", "\\left|x\\right|y", nil)
}

func TestKASRenderingLogarithms(t *testing.T) {
	checkTex(t, "lnx", "\\ln(x)", nil)
	checkTex(t, "logx", "\\log_{10}(x)", nil)
	checkTex(t, "lnx^y", "\\ln(x^{y})", nil)
	checkTex(t, "logx^y", "\\log_{10}(x^{y})", nil)
	checkTex(t, "(lnx)^y", "[\\ln(x)]^{y}", nil)
	checkTex(t, "(logx)^y", "[\\log_{10}(x)]^{y}", nil)
}

func TestKASRenderingTrigFunctions(t *testing.T) {
	checkTex(t, "sinx", "\\sin(x)", nil)
	checkTex(t, "arcsin x", "\\arcsin(x)", nil)
	checkTex(t, "sin^-1 x", "\\arcsin(x)", nil)
	checkTex(t, "(sinx)^2", "\\sin^{2}(x)", nil)
	checkTex(t, "sin^2 x", "\\sin^{2}(x)", nil)
	checkTex(t, "1/(sinx)^2", "\\frac{1}{\\sin^{2}(x)}", nil)
	checkTex(t, "1/sin^2x", "\\frac{1}{\\sin^{2}(x)}", nil)
	checkTex(t, "sin^2 x + cos^2 x = 1", "\\sin^{2}(x)+\\cos^{2}(x) = 1", nil)
}

func TestKASRenderingHyperbolicFunctions(t *testing.T) {
	checkTex(t, "sinhx", "\\sinh(x)", nil)
	checkTex(t, "sinh^2 x", "\\sinh^{2}(x)", nil)
}

func TestKASRenderingMultiplicationWithNumbers(t *testing.T) {
	checkTex(t, "4*10", "4 \\cdot 10", nil)
	checkTex(t, "10^5", "10^{5}", nil)
	checkTex(t, "4*10^5", "4 \\cdot 10^{5}", nil)
	checkTex(t, "10^5x", "10^{5}x", nil)
	checkTex(t, "4*10^5x", "4 \\cdot 10^{5}x", nil)
	checkTex(t, "x*(10+4)^5", "x(10+4)^{5}", nil)
	checkTex(t, "-1*2", "-1 \\cdot 2", nil)
	checkTex(t, "1*-2", "1 \\cdot -2", nil)
	checkTex(t, "-1*-2", "-1 \\cdot -2", nil)
	checkTex(t, "-1*2*3", "-1 \\cdot 2 \\cdot 3", nil)
}

func TestKASRenderingInversesAndDivision(t *testing.T) {
	checkTex(t, "x^-1", "x^{-1}", nil)
	checkTex(t, "2x^-1", "2x^{-1}", nil)
	checkTex(t, "1/x", "\\frac{1}{x}", nil)
	checkTex(t, "-1/x", "\\frac{-1}{x}", nil)
	checkTex(t, "2/x", "\\frac{2}{x}", nil)
	checkTex(t, "1/x^2", "\\frac{1}{x^{2}}", nil)
	checkTex(t, "2/x^2", "\\frac{2}{x^{2}}", nil)
	checkTex(t, "1/1/x", "\\frac{1}{x}", nil)
	checkTex(t, "1/(1/x)", "\\frac{1}{\\frac{1}{x}}", nil)
	checkTex(t, "1/x/x", "\\frac{1}{xx}", nil)
	checkTex(t, "1/(x/x)", "\\frac{1}{\\frac{x}{x}}", nil)
	checkTex(t, "-1/1/x", "\\frac{-1}{x}", nil)
	checkTex(t, "-1/(1/x)", "\\frac{-1}{\\frac{1}{x}}", nil)
	checkTex(t, "-1/x/x", "\\frac{-1}{xx}", nil)
	checkTex(t, "-1/(x/x)", "\\frac{-1}{\\frac{x}{x}}", nil)
}

func TestKASRenderingDistributiveProperty(t *testing.T) {
	checkTex(t, "ab+c", "ab+c", nil)
	checkTex(t, "ab+ac", "ab+ac", nil)
	checkTex(t, "a(b+c)", "a(b+c)", nil)
}

func TestKASRenderingNumericalExponents(t *testing.T) {
	checkTex(t, "9^4", "9^{4}", nil)
	checkTex(t, "-9^4", "-9^{4}", nil)
	checkTex(t, "1-9^4", "1-9^{4}", nil)
}

func TestKASRenderingNegatingAMul(t *testing.T) {
	checkTex(t, "-3x", "-3x", nil)
	checkTex(t, "--3x", "--3x", nil)
	checkTex(t, "-x*3", "-3x", nil)
	checkTex(t, "--x*3", "--3x", nil)
}

func TestKASRenderingEquations(t *testing.T) {
	checkTex(t, "y=x", "y = x", nil)
	checkTex(t, "y<x", "y < x", nil)
	checkTex(t, "y>x", "y > x", nil)
	checkTex(t, "y<>x", "y \\ne x", nil)
	checkTex(t, "y=/=x", "y \\ne x", nil)
	checkTex(t, "y<=x", "y \\le x", nil)
	checkTex(t, "y>=x", "y \\ge x", nil)
	checkPrint(t, "y \\le x", "y<=x", nil)
	checkPrint(t, "y \\leq x", "y<=x", nil)
	checkPrint(t, "y \\ge x", "y>=x", nil)
	checkPrint(t, "y \\geq x", "y>=x", nil)
}

func TestKASRenderingFunctionVariables(t *testing.T) {
	checkTex(t, "f(x)", "fx", nil)
	checkTex(t, "f(x)", "f(x)", &ParseOptions{Functions: []string{"f"}})
	checkTex(t, "f(sin x)", "f(\\sin(x))", &ParseOptions{Functions: []string{"f"}})
	checkTex(t, "sin f(x)", "\\sin(f(x))", &ParseOptions{Functions: []string{"f"}})
}

func TestKASRenderingOptions(t *testing.T) {
	checkTexOpt(t, "x", "x")
	checkTexOpt(t, "x", "\\displaystyle x", "display")
	checkTexOpt(t, "a(b+c(d+e))", "a(b+c(d+e))")
	checkTexOpt(t, "a(b+c(d+e))", "a\\left(b+c\\left(d+e\\right)\\right)", "dynamic")
	checkTexOpt(t, "2*2", "2 \\cdot 2")
	checkTexOpt(t, "2*2", "2 \\times 2", "times")
	checkTexOpt(t, "1*2(3+4)", "\\displaystyle 1 \\times 2\\left(3+4\\right)", "display", "dynamic", "times")
}

func TestKASEvaluatingEmpty(t *testing.T) {
	checkVal(t, "", 0, nil, nil)
}

func TestKASEvaluatingSimpleExpressions(t *testing.T) {
	checkVal(t, "1+2+3+4", 10, nil, nil)
	checkVal(t, "1+2-3+4", 4, nil, nil)
	checkVal(t, "1*2*3*4", 24, nil, nil)
	checkVal(t, "1*2/3*4", 2.6666666666666665, nil, nil)
	checkVal(t, "4^3^2^1", 262144, nil, nil)
	checkVal(t, "-1", -1, nil, nil)
	checkVal(t, "--1", 1, nil, nil)
	checkVal(t, "---1", -1, nil, nil)
	checkVal(t, "2^-2", 0.25, nil, nil)
	checkVal(t, "8^(1/3)", 2, nil, nil)
	checkVal(t, "0^0", 1, nil, nil)
	checkVal(t, ".25*4", 1, nil, nil)
	checkVal(t, "ln e", 1, nil, nil)
	checkVal(t, "log 10", 1, nil, nil)
	checkVal(t, "log_2 2", 1, nil, nil)
}

func TestKASEvaluatingHyperbolicExpressions(t *testing.T) {
	checkVal(t, "cosh(0.2)", 1.020066755619076, nil, nil)
	checkVal(t, "coth(0.2)", 5.066489563439473, nil, nil)
	checkVal(t, "csch(3 * 2)", 0.00495753481347936, nil, nil)
}

func TestKASEvaluatingVariableExpressions(t *testing.T) {
	checkVal(t, "x", 3, Vars{"x": float64(3)}, nil)
	checkVal(t, "x^2", 9, Vars{"x": float64(3)}, nil)
	checkVal(t, "(x^2+y^2)^.5", 5, Vars{"x": float64(3), "y": float64(4)}, nil)
	checkVal(t, "log x_0", 1, Vars{"x_0": float64(10)}, nil)
	checkVal(t, "log x_0 + log x_1", 3, Vars{"x_0": float64(10), "x_1": float64(100)}, nil)
	checkVal(t, "log x_42", 1, Vars{"x_42": float64(10)}, nil)
	checkVal(t, "x_a + x_bc", 7, Vars{"x_a": float64(1), "x_b": float64(2), "c": float64(3)}, nil)
}

func TestKASEvaluatingFunctionExpressions(t *testing.T) {
	checkVal(t, "f(2)", 4, Vars{"f": "2x"}, []string{"f"})
	checkVal(t, "f(4+8)", 48, Vars{"f": "4x"}, []string{"f"})
	checkVal(t, "f(x-1)-f(x)", -7, Vars{"f": "x^3", "x": float64(2)}, []string{"f"})
	checkVal(t, "g(1)", -1, Vars{"f": "x", "g": "-f(x)"}, []string{"f", "g"})
}

func TestKASCompilationEmpty(t *testing.T) {
	checkCompile(t, "", 0, nil, nil)
}

func TestKASCompilationSimpleExpressions(t *testing.T) {
	checkCompile(t, "1+2+3+4", 10, nil, nil)
	checkCompile(t, "1+2-3+4", 4, nil, nil)
	checkCompile(t, "1*2*3*4", 24, nil, nil)
	checkCompile(t, "1*2/3*4", 2.6666666666666665, nil, nil)
	checkCompile(t, "4^3^2^1", 262144, nil, nil)
	checkCompile(t, "-1", -1, nil, nil)
	checkCompile(t, "--1", 1, nil, nil)
	checkCompile(t, "---1", -1, nil, nil)
	checkCompile(t, "2^-2", 0.25, nil, nil)
	checkCompile(t, "8^(1/3)", 2, nil, nil)
	checkCompile(t, "0^0", 1, nil, nil)
	checkCompile(t, ".25*4", 1, nil, nil)
	checkCompile(t, "ln e", 1, nil, nil)
	checkCompile(t, "log 10", 1, nil, nil)
	checkCompile(t, "log_2 2", 1, nil, nil)
}

func TestKASCompilationVariableExpressions(t *testing.T) {
	checkCompile(t, "x", 3, Vars{"x": float64(3)}, nil)
	checkCompile(t, "x^2", 9, Vars{"x": float64(3)}, nil)
	checkCompile(t, "(x^2+y^2)^.5", 5, Vars{"x": float64(3), "y": float64(4)}, nil)
	checkCompile(t, "log x_0", 1, Vars{"x_0": float64(10)}, nil)
	checkCompile(t, "log x_0 + log x_1", 3, Vars{"x_0": float64(10), "x_1": float64(100)}, nil)
	checkCompile(t, "log x_42", 1, Vars{"x_42": float64(10)}, nil)
	checkCompile(t, "x_a + x_bc", 7, Vars{"x_a": float64(1), "x_b": float64(2), "c": float64(3)}, nil)
}

func TestKASCompilationFunctionExpressions(t *testing.T) {
	checkCompile(t, "f(2)", 4, Vars{"f": func(x float64) float64 { return 2 * x }}, []string{"f"})
	checkCompile(t, "f(4+8)", 48, Vars{"f": func(x float64) float64 { return 4 * x }}, []string{"f"})
	checkCompile(t, "f(x-1)-f(x)", -7, Vars{"f": func(x float64) float64 { return math.Pow(x, 3) }, "x": float64(2)}, []string{"f"})
}

func TestKASCompilationTrigExpressions(t *testing.T) {
	checkCompile(t, "-2sin(pi x) + 4", 4, Vars{"x": float64(32)}, nil)
	checkCompile(t, "sin(pi x)", 0, Vars{"x": float64(6)}, nil)
	checkCompile(t, "sin(x)", 1, Vars{"x": float64(1.5707963267948966)}, nil)
	checkCompile(t, "sin(pi x)", -1, Vars{"x": float64(1.5)}, nil)
	checkCompile(t, "cos(x)", 1, Vars{"x": float64(0)}, nil)
	checkCompile(t, "cos x", -1, Vars{"x": float64(3.141592653589793)}, nil)
	checkCompile(t, "tan(x)", 0, Vars{"x": float64(0)}, nil)
	checkCompile(t, "tan x", 1, Vars{"x": float64(0.7853981633974483)}, nil)
}

func TestKASCheckingFormNormalize(t *testing.T) {
	checkNorm(t, "ab", "ba")
	checkNorm(t, "(ab)c", "(cb)a")
	checkNorm(t, "(6x+1)(x-1)", "(6x+1)(x-1)")
	checkNorm(t, "(6x+1)(x-1)", "(1+6x)(x-1)")
	checkNorm(t, "(6x+1)(x-1)", "(6x+1)(-1+x)")
	checkNorm(t, "(6x+1)(x-1)", "(1+6x)(-1+x)")
	checkNorm(t, "(6x+1)(x-1)", "(x-1)(6x+1)")
	checkNorm(t, "(6x+1)(x-1)", "(x-1)(1+6x)")
	checkNorm(t, "(6x+1)(x-1)", "(-1+x)(6x+1)")
	checkNorm(t, "(6x+1)(x-1)", "(-1+x)(1+6x)")
}

func TestKASCheckingFormStripThenNormalize(t *testing.T) {
	checkStripNorm(t, "ab", "ba")
	checkStripNorm(t, "(ab)c", "(cb)a")
	checkStripNorm(t, "(6x+1)(x-1)", "(6x+1)(x-1)")
	checkStripNorm(t, "(6x+1)(x-1)", "(1+6x)(x-1)")
	checkStripNorm(t, "(6x+1)(x-1)", "(6x+1)(-1+x)")
	checkStripNorm(t, "(6x+1)(x-1)", "(1+6x)(-1+x)")
	checkStripNorm(t, "(6x+1)(x-1)", "(-6x-1)(-x+1)")
	checkStripNorm(t, "(6x+1)(x-1)", "(-1-6x)(-x+1)")
	checkStripNorm(t, "(6x+1)(x-1)", "(-6x-1)(1-x)")
	checkStripNorm(t, "(6x+1)(x-1)", "(-1-6x)(1-x)")
	checkStripNorm(t, "(6x+1)(x-1)", "(x-1)(6x+1)")
	checkStripNorm(t, "(6x+1)(x-1)", "(x-1)(1+6x)")
	checkStripNorm(t, "(6x+1)(x-1)", "(-1+x)(6x+1)")
	checkStripNorm(t, "(6x+1)(x-1)", "(-1+x)(1+6x)")
	checkStripNorm(t, "(6x+1)(x-1)", "(-x+1)(-6x-1)")
	checkStripNorm(t, "(6x+1)(x-1)", "(-x+1)(-1-6x)")
	checkStripNorm(t, "(6x+1)(x-1)", "(1-x)(-6x-1)")
	checkStripNorm(t, "(6x+1)(x-1)", "(1-x)(-1-6x)")
	checkStripNorm(t, "(6x+1)(x-1)", "-(6x+1)(1-x)")
	checkStripNorm(t, "(6x+1)(x-1)", "-(-6x-1)(x-1)")
}

func TestKASEquationToExpressionUnnamed(t *testing.T) {
	checkAsExpr(t, "y=2x-5", "y-2x+5")
	checkAsExpr(t, "-2x+5=-y", "y-2x+5")
	checkAsExpr(t, "2x-5<>y", "-y+2x-5")
	checkAsExpr(t, "2x-y<>5", "-y+2x-5")
	checkAsExpr(t, "(y+5)/2=x", "y-2x+5")
	checkAsExpr(t, "(y+5)/x=2", "y-2x+5")
	checkAsExpr(t, "1/2(y+5)=x", "y-2x+5")
	checkAsExpr(t, ".5(y+5)=x", "y-2x+5")
	checkAsExpr(t, "y-3=2(x-4)", "y-2x+5")
	checkAsExpr(t, "2y=4x-10", "y-2x+5")
	checkAsExpr(t, "yz=2xz-5z", "y-2x+5")
	checkAsExpr(t, "1/3p-3=114", "p-351")
	checkAsExpr(t, "1/3p=117", "p-351")
	checkAsExpr(t, "p=351", "p-351")
	checkAsExpr(t, "p-351=0", "p-351")
}

func TestKASComparingEvaluateOnly(t *testing.T) {
	checkCompare(t, &CompareOptions{Form: false}, "2+2", "4", true)
	checkCompare(t, &CompareOptions{Form: false}, "a(b+c)", "ab+ac", true)
	checkCompare(t, &CompareOptions{Form: false}, "a/b", "a*b^-1", true)
	checkCompare(t, &CompareOptions{Form: false}, "1.2^2", "1.44", true)
	checkCompare(t, &CompareOptions{Form: false}, "1.3^2", "1.69", true)
	checkCompare(t, &CompareOptions{Form: false}, "1.4^2", "1.96", true)
	checkCompare(t, &CompareOptions{Form: false}, "1.5^2", "2.25", true)
	checkCompare(t, &CompareOptions{Form: false}, "1.2345^2", "1.52399025", true)
	checkCompare(t, &CompareOptions{Form: false}, "1.2345*1.2345", "1.52399025", true)
	checkCompare(t, &CompareOptions{Form: false}, "(1+.2345)^2", "1.52399025", true)
	checkCompare(t, &CompareOptions{Form: false}, "(-5)^(1/3)", "-1.709975946", true)
	checkCompare(t, &CompareOptions{Form: false}, "(-5)^(2/6)", "-1.709975946", true)
	checkCompare(t, &CompareOptions{Form: false}, "(-5)^(4/3)", "8.549879733", true)
	checkCompare(t, &CompareOptions{Form: false}, "(-5)^(-1/3)", "-0.584803547", true)
	checkCompare(t, &CompareOptions{Form: false}, "(-5)^(1/5)", "-1.379729661", true)
	checkCompare(t, &CompareOptions{Form: false}, "(-5)^(0.2)", "-1.379729661", true)
	checkCompare(t, &CompareOptions{Form: false}, "x^(1/5)", "x^(0.2)", true)
	checkCompare(t, &CompareOptions{Form: false}, "x^(8/5)", "x^(1.6)", true)
	checkCompare(t, &CompareOptions{Form: false}, "(1-x)(-1-6x)", "(6x+1)(x-1)", true)
	checkCompare(t, &CompareOptions{Form: false}, "y=x", "x", false)
	checkCompare(t, &CompareOptions{Form: false}, "x", "y=x", false)
	checkCompare(t, &CompareOptions{Form: false}, "y=x", "y=x", true)
	checkCompare(t, &CompareOptions{Form: false}, "y=x", "x=y", true)
	checkCompare(t, &CompareOptions{Form: false}, "y=x", "-y=-x", true)
	checkCompare(t, &CompareOptions{Form: false}, "y=x", "-x=-y", true)
	checkCompare(t, &CompareOptions{Form: false}, "y=x", "y=-x", false)
	checkCompare(t, &CompareOptions{Form: false}, "y=x", "-y=x", false)
	checkCompare(t, &CompareOptions{Form: false}, "y=x", "y=/=x", false)
	checkCompare(t, &CompareOptions{Form: false}, "y<x", "x>y", true)
	checkCompare(t, &CompareOptions{Form: false}, "y<=x", "x>=y", true)
	checkCompare(t, &CompareOptions{Form: false}, "y>x", "x<y", true)
	checkCompare(t, &CompareOptions{Form: false}, "y>x", "x>y", false)
	checkCompare(t, &CompareOptions{Form: false}, "y>=x", "x<=y", true)
	checkCompare(t, &CompareOptions{Form: false}, "a+b<c-d", "a+b-c+d<0", true)
	checkCompare(t, &CompareOptions{Form: false}, "y=mx+b", "-b-mx=-y", true)
	checkCompare(t, &CompareOptions{Form: false}, "y=mx+b", "y-b=mx", true)
	checkCompare(t, &CompareOptions{Form: false}, "y=2x-5", "y=2x-5", true)
	checkCompare(t, &CompareOptions{Form: false}, "y=2x-5", "2x-5=y", true)
	checkCompare(t, &CompareOptions{Form: false}, "y=2x-5", "2x-y=5", true)
	checkCompare(t, &CompareOptions{Form: false}, "y=2x-5", "(y+5)/2=x", true)
	checkCompare(t, &CompareOptions{Form: false}, "y=2x-5", "(y+5)/x=2", true)
	checkCompare(t, &CompareOptions{Form: false}, "y=2x-5", "1/2(y+5)=x", true)
	checkCompare(t, &CompareOptions{Form: false}, "y=2x-5", ".5(y+5)=x", true)
	checkCompare(t, &CompareOptions{Form: false}, "y=2x-5", "y-3=2(x-4)", true)
	checkCompare(t, &CompareOptions{Form: false}, "y=2x-5", "2y=4x-10", true)
	checkCompare(t, &CompareOptions{Form: false}, "y=2x-5", "yz=2xz-5z", true)
	checkCompare(t, &CompareOptions{Form: false}, "3y=2x-15", "3/2(y+5)=x", true)
	checkCompare(t, &CompareOptions{Form: false}, "1/3p-3=114", "1/3p-3=114", true)
	checkCompare(t, &CompareOptions{Form: false}, "1/3p-3=114", "1/3p=117", true)
	checkCompare(t, &CompareOptions{Form: false}, "1/3p-3=114", "p=351", true)
	checkCompare(t, &CompareOptions{Form: false}, "1/3p-3=114", "p-351=0", true)
	checkCompare(t, &CompareOptions{Form: false}, "x", "xy/y", true)
	checkCompare(t, &CompareOptions{Form: false}, "e^x", "e^x", true)
	checkCompare(t, &CompareOptions{Form: false}, "e^x", "e^x + 1", false)
	checkCompare(t, &CompareOptions{Form: false}, "x+x+x+6=12", "x+x+x+6=12", true)
	checkCompare(t, &CompareOptions{Form: false}, "x+x+x+6=12", "x+2x+6=12", true)
	checkCompare(t, &CompareOptions{Form: false}, "x+x+x+6=12", "3x+6=12", true)
	checkCompare(t, &CompareOptions{Form: false}, "x+x+x+6=12", "x+2x=6", true)
	checkCompare(t, &CompareOptions{Form: false}, "x+x+x+6=12", "2x=6-x", true)
	checkCompare(t, &CompareOptions{Form: false}, "x+x+x+6=12", "3x=6", true)
	checkCompare(t, &CompareOptions{Form: false}, "x+x+x+6=12", "x=2", true)
	checkCompare(t, &CompareOptions{Form: false}, "100/55.6=t", "t=100/55.6", true)
	checkCompare(t, &CompareOptions{Form: false}, "100/1.6^2=t", "t=100/1.6^2", true)
	checkCompare(t, &CompareOptions{Form: false}, "7/3x+x=15", "(2+1/3)x+x=15", true)
	checkCompare(t, &CompareOptions{Form: false}, "7/3x+x=15", "(1+1/3)x+x=15", false)
	checkCompare(t, &CompareOptions{Form: false}, "x^2+y^2=r^2", "r^2=x^2+y^2", true)
	checkCompare(t, &CompareOptions{Form: false}, "23^1.5=110.304", "110.304=23^1.5", true)
	checkCompare(t, &CompareOptions{Form: false}, "6.12*10^-2", "6.12*10^-2", true)
	checkCompare(t, &CompareOptions{Form: false}, "6.12*10^-2", "6.12*10^-6", false)
	checkCompare(t, &CompareOptions{Form: false}, "3^-x", "(1/3)^x", true)
	checkCompare(t, &CompareOptions{Form: false}, "(1/3)^-x", "3^x", true)
	checkCompare(t, &CompareOptions{Form: false}, "(3)^-x", "3^x", false)
	checkCompare(t, &CompareOptions{Form: false}, "5.6=x+0.4+5.2", "5.6=x+0.4+5.2", true)
	checkCompare(t, &CompareOptions{Form: false}, "csc x", "1/sin x", true)
	checkCompare(t, &CompareOptions{Form: false}, "sec x", "1/cos x", true)
	checkCompare(t, &CompareOptions{Form: false}, "cot x", "1/tan x", true)
	checkCompare(t, &CompareOptions{Form: false}, "arccsc x", "arcsin (1/x)", true)
	checkCompare(t, &CompareOptions{Form: false}, "arcsec x", "arccos (1/x)", true)
	checkCompare(t, &CompareOptions{Form: false}, "arccot x", "arctan (1/x)", true)
	checkCompare(t, &CompareOptions{Form: false}, "csch x", "1/sinh x", true)
	checkCompare(t, &CompareOptions{Form: false}, "sech x", "1/cosh x", true)
	checkCompare(t, &CompareOptions{Form: false}, "coth x", "1/tanh x", true)
	checkCompare(t, &CompareOptions{Form: false}, "-2sin(pi x) + 4", "4", false)
	checkCompare(t, &CompareOptions{Form: false}, "2sin(pi x) + 4", "-2sin(pi x) + 4", false)
	checkCompare(t, &CompareOptions{Form: false}, "sin(pi x)", "0", false)
	checkCompare(t, &CompareOptions{Form: false}, "0", "sin(pi x)", false)
	checkCompare(t, &CompareOptions{Form: false}, "cos(pi x)", "cos(2 pi x)", false)
	checkCompare(t, &CompareOptions{Form: false}, "sin(pi x)", "sin(500pi x)", false)
	checkCompare(t, &CompareOptions{Form: false}, "sin(500pi x)", "sin(pi x)", false)
	checkCompare(t, &CompareOptions{Form: false}, "0", "sin(7pi)", true)
	checkCompare(t, &CompareOptions{Form: false}, "sin(7pi)", "0", true)
	checkCompare(t, &CompareOptions{Form: false}, "0", "sin(500pi)", true)
	checkCompare(t, &CompareOptions{Form: false}, "sin(500pi)", "0", true)
	checkCompare(t, &CompareOptions{Form: false}, "x=1.2^2", "x=1.44", true)
	checkCompare(t, &CompareOptions{Form: false}, "x=1.2^2", "x=36/25", true)
	checkCompare(t, &CompareOptions{Form: false}, "x=1.44", "x=36/25", true)
	checkCompare(t, &CompareOptions{Form: false}, "x=1.44", "x=35/25", false)
	checkCompare(t, &CompareOptions{Form: false}, "x=1.2^(2y)", "x=1.44^y", true)
	checkCompare(t, &CompareOptions{Form: false}, "x=1.2^(2y)", "x=(36/25)^y", true)
	checkCompare(t, &CompareOptions{Form: false}, "x=1.44^y", "x=(36/25)^y", true)
	checkCompare(t, &CompareOptions{Form: false}, "x=1.3^2", "x=1.69", true)
	checkCompare(t, &CompareOptions{Form: false}, "x=1.4^2", "x=1.96", true)
	checkCompare(t, &CompareOptions{Form: false}, "x=1.5^2", "x=2.25", true)
	checkCompare(t, &CompareOptions{Form: false}, "x=1.5^2", "x=2.25", true)
	checkCompare(t, &CompareOptions{Form: false}, "x=1.2345^2", "x=1.52399025", true)
	checkCompare(t, &CompareOptions{Form: false}, "x=1.2345*1.2345", "x=1.52399025", true)
	checkCompare(t, &CompareOptions{Form: false}, "x=(1+.2345)^2", "x=1.52399025", true)
	checkCompare(t, &CompareOptions{Form: false}, "x=(1+.2345)^2", "x=1.52399022", false)
	checkCompare(t, &CompareOptions{Form: false}, "1.1234567891235 * 10^200", "1.1234567891234 * 10^200", true)
	checkCompare(t, &CompareOptions{Form: false}, "1.1234567891235 * 10^200", "0.10", false)
	checkCompare(t, &CompareOptions{Form: false}, "0.10", "1.1234567891235 * 10^200", false)
	checkCompare(t, &CompareOptions{Form: false}, "0.50", "0.51", false)
	checkCompare(t, &CompareOptions{Form: false}, "0.51", "0.50", false)
	checkCompare(t, &CompareOptions{Form: false}, "1.00", "1.00", true)
	checkCompare(t, &CompareOptions{Form: false}, "0.9", "1.1", false)
	checkCompare(t, &CompareOptions{Form: false}, "1.1", "0.9", false)
	checkCompare(t, &CompareOptions{Form: false}, "12(1-r)^2+58(1-r)=10", "(1-r)(70-12r)=10", true)
	checkCompare(t, &CompareOptions{Form: false}, "720m+480(m-5)=42000", "720m+480m-2400=42000", true)
	checkCompare(t, &CompareOptions{Form: false}, "2w+50/w=25", "w(12.5-w)=25", true)
	checkCompare(t, &CompareOptions{Form: false}, "(n*(8+4n))/2>19206", "6n+2n(n-1)>19206", true)
	checkCompare(t, &CompareOptions{Form: false}, "( 2)^n", "( 2)^(n-1)", false)
	checkCompare(t, &CompareOptions{Form: false}, "( 2)^n", "( 2)^(n)", true)
	checkCompare(t, &CompareOptions{Form: false}, "( 2)^n", "( 2)^(n+1)", false)
	checkCompare(t, &CompareOptions{Form: false}, "(-2)^n", "(-2)^(n-1)", false)
	checkCompare(t, &CompareOptions{Form: false}, "(-2)^n", "(-2)^(n)", true)
	checkCompare(t, &CompareOptions{Form: false}, "(-2)^n", "(-2)^(n+1)", false)
	checkCompare(t, &CompareOptions{Form: false}, "(-2)^(a)", "(-2)^(ab)", false)
	checkCompare(t, &CompareOptions{Form: false}, "(-2)^(a)", "(-2)^(a^b)", false)
	checkCompare(t, &CompareOptions{Form: false}, "(-2)^(n+0.1)", "(-2)^(n+1.1)", true)
}

func TestKASComparingSimplifyCanTYetHandleThese(t *testing.T) {
	checkCompare(t, &CompareOptions{Form: false}, "sin(x + 2pi)", "sin(x)", true)
	checkCompare(t, &CompareOptions{Form: false}, "y = sin(x + 2pi)", "y = sin(x)", true)
	checkCompare(t, &CompareOptions{Form: false}, "sin^2(x)+cos^2(x)", "x/x", true)
	checkCompare(t, &CompareOptions{Form: false}, "y = sin^2(x)+cos^2(x)", "y = x/x", true)
}

func TestKASComparingPartiallyEvaluatingFunctions(t *testing.T) {
	checkCompare(t, &CompareOptions{Form: false}, "f(x)", "f(x)", true)
	checkCompare(t, &CompareOptions{Form: false}, "f(x)", "g(x)", false)
	checkCompare(t, &CompareOptions{Form: false}, "f(g(x))", "f(g(x))", true)
	checkCompare(t, &CompareOptions{Form: false}, "sin(f(3x-x))/cos(f(x+x))", "tan(f(2x))", true)
	checkCompare(t, &CompareOptions{Form: false}, "f(x) = sin(x + 2pi)", "f(x) = sin(x)", true)
	checkCompare(t, &CompareOptions{Form: false}, "f(x) = sin^2(x)+cos^2(x)", "f(x) = 1", true)
	checkCompare(t, &CompareOptions{Form: false}, "f(x) = ln|x|+c", "f(x)-ln|x|-c = 0", true)
}

func TestKASComparingEvaluatingAndComparingForm(t *testing.T) {
	checkCompare(t, &CompareOptions{Form: false}, "ab", "ba", true)
	checkCompare(t, &CompareOptions{Form: false}, "(ab)c", "(cb)a", true)
	checkCompare(t, &CompareOptions{Form: false}, "(6x+1)(x-1)", "(6x+1)(x-1)", true)
	checkCompare(t, &CompareOptions{Form: false}, "(6x+1)(x-1)", "(1+6x)(x-1)", true)
	checkCompare(t, &CompareOptions{Form: false}, "(6x+1)(x-1)", "(6x+1)(-1+x)", true)
	checkCompare(t, &CompareOptions{Form: false}, "(6x+1)(x-1)", "(1+6x)(-1+x)", true)
	checkCompare(t, &CompareOptions{Form: false}, "(6x+1)(x-1)", "(-6x-1)(-x+1)", true)
	checkCompare(t, &CompareOptions{Form: false}, "(6x+1)(x-1)", "(-1-6x)(-x+1)", true)
	checkCompare(t, &CompareOptions{Form: false}, "(6x+1)(x-1)", "(-6x-1)(1-x)", true)
	checkCompare(t, &CompareOptions{Form: false}, "(6x+1)(x-1)", "(-1-6x)(1-x)", true)
	checkCompare(t, &CompareOptions{Form: false}, "(6x+1)(x-1)", "(x-1)(6x+1)", true)
	checkCompare(t, &CompareOptions{Form: false}, "(6x+1)(x-1)", "(x-1)(1+6x)", true)
	checkCompare(t, &CompareOptions{Form: false}, "(6x+1)(x-1)", "(-1+x)(6x+1)", true)
	checkCompare(t, &CompareOptions{Form: false}, "(6x+1)(x-1)", "(-1+x)(1+6x)", true)
	checkCompare(t, &CompareOptions{Form: false}, "(6x+1)(x-1)", "(-x+1)(-6x-1)", true)
	checkCompare(t, &CompareOptions{Form: false}, "(6x+1)(x-1)", "(-x+1)(-1-6x)", true)
	checkCompare(t, &CompareOptions{Form: false}, "(6x+1)(x-1)", "(1-x)(-6x-1)", true)
	checkCompare(t, &CompareOptions{Form: false}, "(6x+1)(x-1)", "(1-x)(-1-6x)", true)
	checkCompare(t, &CompareOptions{Form: false}, "(6x+1)(x-1)", "-(6x+1)(1-x)", true)
	checkCompare(t, &CompareOptions{Form: false}, "(6x+1)(x-1)", "-(-6x-1)(x-1)", true)
	checkCompare(t, &CompareOptions{Form: false}, "(6x+1)(x+1)", "(6x+1)(x-1)", false)
	checkCompare(t, &CompareOptions{Form: false}, "a-b-c", "c+b+a", false)
	checkCompare(t, &CompareOptions{Form: false}, "(6x+1)(x+1)", "(6x+1)(x-1)", false)
	checkCompare(t, &CompareOptions{Form: false}, "a-b-c", "c+b+a", false)
	checkCompare(t, &CompareOptions{Form: false}, "mx+b", "b+mx", true)
	checkCompare(t, &CompareOptions{Form: false}, "y=mx+b", "-b-mx=-y", true)
	checkCompareReference(t, &CompareOptions{Form: false}, "y=mx+b", "y-b=mx", false, true)
	checkCompareReference(t, &CompareOptions{Form: false}, "y-3=2(x-4)", "y=2x-5", false, true)
	checkCompareReference(t, &CompareOptions{Form: false}, "y-3=2(x-4)", "2x-y=5", false, true)
	checkCompareReference(t, &CompareOptions{Form: false}, "y=2x-5", "2x-y=5", false, true)
}

func TestKASFindGCDFindGCDOnInts(t *testing.T) {
	checkFindGCD(t, "40", "30", "10")
	checkFindGCD(t, "14", "21", "7")
	checkFindGCD(t, "13", "26", "13")
}

func TestKASFindGCDFindGCDOnRationals(t *testing.T) {
	checkFindGCD(t, "40/3", "55/6", "5/6")
	checkFindGCD(t, "3/4", "1/2", "1/4")
	checkFindGCD(t, "3/7", "12/22", "3/77")
	checkFindGCD(t, "3/10", "4/15", "1/30")
	checkFindGCD(t, "2/3", "23/6", "1/6")
	checkFindGCD(t, "2/3", "22/6", "1/3")
	checkFindGCD(t, "2/3", "2", "2/3")
	checkFindGCD(t, "2/3", "3", "1/3")
	checkFindGCD(t, "1/2", "4", "1/2")
	checkFindGCD(t, "4", "3/4", "1/4")
	checkFindGCD(t, "3", "3/4", "3/4")
}

func TestKASFindGCDFindGCDOnFloats(t *testing.T) {
	checkFindGCD(t, "1.23", "1.42", "1")
	checkFindGCD(t, "1", "3.141592653589793", "1")
}

func TestKASTransformingFactoringAdds(t *testing.T) {
	checkFactor(t, "2+2", "2(1+1)")
	checkFactor(t, "-2-2", "-2(1+1)")
	checkFactor(t, "2x+2", "2(x+1)")
	checkFactor(t, "x^3+x^2", "x^2(x+1)")
	checkFactor(t, "2x+xy", "x(2+y)")
	checkFactor(t, "2xy+xy^2", "xy(2+y)")
	checkFactor(t, "2+2/3", "2/3(3+1)")
	checkFactor(t, "2x+1.1", "2x+1.1")
}

func TestKASTransformingFactoringMuls(t *testing.T) {
	checkFactor(t, "(2x+2)/(x+1)", "2 (x+1)/(x+1)")
	checkFactor(t, "(x+1)/(2x+2)", "1/2 (x+1)/(x+1)")
}

func TestKASTransformingFactoringPows(t *testing.T) {
	checkFactor(t, "x^y+x^(2y)", "x^y(1+x^y)")
	checkFactor(t, "x^y+x^z", "x^y+x^z")
}

func TestKASTransformingDistributeOverMultiplication(t *testing.T) {
	checkExpand(t, "a(b+c)", "ab+ac")
	checkExpandTex(t, "a(b+c)", "ab+ac")
	checkExpandRepr(t, "a(b+c)", "Add(Mul(Var(a),Var(b)),Mul(Var(a),Var(c)))")
	checkExpand(t, "a(b-c)", "ab-ac")
	checkExpandTex(t, "a(b-c)", "ab-ac")
	checkExpandRepr(t, "a(b-c)", "Add(Mul(Var(a),Var(b)),Mul(Var(a),-1,Var(c)))")
	checkExpand(t, "a(b+c)d", "abd+acd")
	checkExpandRepr(t, "a(b+c)d", "Add(Mul(Var(a),Var(d),Var(b)),Mul(Var(a),Var(d),Var(c)))")
	checkExpand(t, "(a+b)(c+d)", "ac+ad+bc+bd")
	checkExpand(t, "(a+b)(c+d)ef", "acef+adef+bcef+bdef")
	checkExpand(t, "(a+b)c^d", "ac^d+bc^d")
	checkExpand(t, "ab(c+d)e^f", "abce^f+abde^f")
	checkExpand(t, "(a+b(c+d))e", "ae+bce+bde")
	checkExpandRepr(t, "(a+b(c+d))e", "Add(Mul(Const(e),Var(a)),Mul(Const(e),Var(b),Var(c)),Mul(Const(e),Var(b),Var(d)))")
}

func TestKASTransformingDistributeOverRationalExpressions(t *testing.T) {
	checkExpand(t, "(a+b)/(c+d)", "(a+b)/(c+d)")
	checkExpand(t, "(a+b)/(c+d)*a", "(aa+ab)/(c+d)")
	checkExpand(t, "(a+b)/(c+d)*1/e", "(a+b)/(ce+de)")
	checkExpand(t, "(a+b)/(c+d)*a/e", "(aa+ab)/(ce+de)")
}

func TestKASTransformingExpandExponentiation(t *testing.T) {
	checkExpand(t, "(ab)^2", "a^2 b^2")
	checkExpand(t, "2*(ab)^2", "2 a^2 b^2")
	checkExpand(t, "(a+b)^2", "a^2+2ab+b^2")
	checkExpand(t, "(ab)^-2", "a^-2 b^-2")
	checkExpand(t, "2*(ab)^-2", "2 a^-2 b^-2")
	checkExpand(t, "(a+b)^-2", "(a^2+2ab+b^2)^-1")
}

func TestKASTransformingExpandAbsoluteValue(t *testing.T) {
	checkExpand(t, "|a+b|", "|a+b|")
	checkExpand(t, "|ab|", "|a|*|b|")
}

func TestKASTransformingExpandLogarithms(t *testing.T) {
	checkExpand(t, "ln(xy)", "lnx+lny")
	checkExpand(t, "log_b(x)", "lnx/lnb")
	checkExpand(t, "log_b(xy)", "lnx/lnb+lny/lnb")
	checkExpand(t, "ln(xy/z)", "lnx+lny-lnz")
	checkExpand(t, "ln(x^y)", "ylnx")
	checkExpand(t, "log_b(x^y)", "ylnx/lnb")
	checkExpand(t, "ln(x^y^z)", "y^zlnx")
	checkExpand(t, "ln(x^y/z)", "ylnx-lnz")
	checkExpand(t, "ln((xy)^z)", "zlnx+zlny")
	checkExpand(t, "log_b(x)log_x(y)", "ln(x)/ln(b)*ln(y)/ln(x)")
	checkExpand(t, "log_b(x)log_x(y)log_y(z)", "ln(x)/ln(b)*ln(y)/ln(x)*ln(z)/ln(y)")
}

func TestKASTransformingExpandTrigFunctions(t *testing.T) {
	checkExpand(t, "sin(x)", "sin(x)")
	checkExpand(t, "cos(x)", "cos(x)")
	checkExpand(t, "tan(x)", "sin(x)/cos(x)")
	checkExpand(t, "csc(x)", "1/sin(x)")
	checkExpand(t, "sec(x)", "1/cos(x)")
	checkExpand(t, "cot(x)", "cos(x)/sin(x)")
}

func TestKASTransformingExpandHyperbolicFunctions(t *testing.T) {
	checkExpand(t, "sinh(x)", "sinh(x)")
	checkExpand(t, "cosh(x)", "cosh(x)")
	checkExpand(t, "tanh(x)", "sinh(x)/cosh(x)")
	checkExpand(t, "csch(x)", "1/sinh(x)")
	checkExpand(t, "sech(x)", "1/cosh(x)")
	checkExpand(t, "coth(x)", "cosh(x)/sinh(x)")
}

func TestKASTransformingCollectOverAddition(t *testing.T) {
	checkCollect(t, "", "0")
	checkCollect(t, "0", "0")
	checkCollect(t, "1+3", "4")
	checkCollect(t, "x+3", "3+x")
	checkCollect(t, "x+3x", "4x")
	checkCollectRepr(t, "x+3x", "Mul(4,Var(x))")
	checkCollect(t, "a+a+a", "3a")
	checkCollectRepr(t, "a+a+a", "Mul(3,Var(a))")
	checkCollect(t, "a+b+b+c", "a+2b+c")
	checkCollectRepr(t, "a+b+b+c", "Add(Var(a),Mul(2,Var(b)),Var(c))")
	checkCollect(t, "4x^2-x^2+8x+7-5x-4", "3+3x+3x^2")
}

func TestKASTransformingCollectOverMultiplication(t *testing.T) {
	checkCollect(t, "5*7", "35")
	checkCollect(t, "5*7x+20x", "55x")
	checkCollect(t, "3x*xy+2yx^2", "5x^2y")
	checkCollect(t, "4/6", "2/3")
	checkCollect(t, "1/1", "1")
	checkCollect(t, "1/2+1/3", "5/6")
	checkCollect(t, "1/2+1/3+1", "11/6")
	checkCollect(t, "1.2+1/2", "1.7")
	checkCollect(t, "1/2-1/2", "0")
	checkCollect(t, "1/2-.5", "0")
}

func TestKASTransformingCollectOverExponentiation(t *testing.T) {
	checkCollect(t, "x^0", "1")
	checkCollect(t, "x^1", "x")
	checkCollect(t, "x^(log_x y)", "y")
	checkCollect(t, "(x^y)^z", "x^(yz)")
	checkCollect(t, "0^0", "1")
	checkCollect(t, "4^1.5", "8")
	checkCollect(t, "(2/3)^2", "4/9")
	checkCollect(t, "(2/3)^-2", "9/4")
}

func TestKASTransformingCollectOverRoots(t *testing.T) {
	checkCollect(t, "sqrt(2)^2", "2")
	checkCollect(t, "sqrt[3]{3}^3", "3")
	checkCollect(t, "(2^(1/3))^3", "2")
}

func TestKASTransformingCollectOverAbsoluteValue(t *testing.T) {
	checkCollect(t, "|x|", "|x|")
	checkCollect(t, "|2|", "2")
	checkCollect(t, "|0|", "0")
	checkCollect(t, "|-2|", "2")
	checkCollect(t, "|pi|", "pi")
	checkCollect(t, "|2^x|", "2^x")
	checkCollect(t, "|x^2|", "x^2")
	checkCollect(t, "|-2pix^2y^3|", "2pix^2*|y^3|")
}

func TestKASTransformingCollectOverLogarithms(t *testing.T) {
	checkCollect(t, "log(1)", "0")
	checkCollect(t, "log_x(x)", "1")
	checkCollect(t, "log_b(b^x)", "x")
	checkCollect(t, "b^(2*y*log_b x)", "x^(2y)")
	checkCollect(t, "b^(log_b a) b^(-log_b c)", "a/c")
	checkCollect(t, "ln(x)/ln(b)", "log_b(x)")
	checkCollect(t, "ln(x)/ln(b)*ln(y)/ln(x)", "log_b(y)")
	checkCollect(t, "ln(x)/ln(b)*ln(y)/ln(x)*ln(z)/ln(y)", "log_b(z)")
}

func TestKASTransformingCollectTrigFunctions(t *testing.T) {
	checkCollect(t, "sin(x)cos(x)", "sin(x)cos(x)")
	checkCollect(t, "sin(x)/cos(x)", "tan(x)")
	checkCollect(t, "sin^2(x)/cos^2(x)", "tan^2(x)")
	checkCollect(t, "cos^2(x)/sin^2(x)", "cot^2(x)")
	checkCollect(t, "sin^-2(x)/cos^-2(x)", "cot^2(x)")
	checkCollect(t, "cos^-2(x)/sin^-2(x)", "tan^2(x)")
	checkCollect(t, "sin^--2(x)/cos^--2(x)", "tan^2(x)")
	checkCollect(t, "cos^--2(x)/sin^--2(x)", "cot^2(x)")
	checkCollect(t, "sin^2(x)/cos(x)", "sin^2(x)/cos(x)")
	checkCollect(t, "sin(x)/cos^2(x)", "sin(x)/cos^2(x)")
	checkCollect(t, "sin(-x)", "-sin(x)")
	checkCollect(t, "cos(-x)", "cos(x)")
	checkCollect(t, "tan(-x)", "-tan(x)")
	checkCollect(t, "csc(-x)", "-csc(x)")
	checkCollect(t, "sec(-x)", "sec(x)")
	checkCollect(t, "cot(-x)", "-cot(x)")
	checkCollect(t, "sin(--x)", "sin(x)")
	checkCollect(t, "arcsin(-x)", "arcsin(-x)")
	checkCollect(t, "sin(-x)cos(-x)", "-sin(x)cos(x)")
	checkCollect(t, "sin(-x)/cos(-x)", "-tan(x)")
}

func TestKASTransformingCollectThenOutputTex(t *testing.T) {
	checkCollect(t, "-x", "-1x")
	checkCollectTex(t, "-x", "-1x")
	checkCollect(t, "a-b", "a+-1b")
	checkCollectTex(t, "a-b", "a+-1b")
	checkCollect(t, "a/b", "ab^-1")
	checkCollectTex(t, "a/b", "ab^{-1}")
}

func TestKASTransformingCollectOverAnEquation(t *testing.T) {
	checkCollect(t, "y+1-1=x*x", "y=x^(2)")
	checkCollect(t, "1+y=1+x^2", "1+y=1+x^(2)")
}

func TestKASTransformingSimplify(t *testing.T) {
	checkSimplify(t, "(a+b)^2", "(a+b)^2")
	checkSimplify(t, "(a+b)(a+b)", "(a+b)^2")
	checkSimplify(t, "(ab)^2", "(ab)^2")
	checkSimplify(t, "(3x)^2", "9x^2")
	checkSimplify(t, "(2sqrt(2))^4", "64")
	checkSimplify(t, "(3sqrt[3]{3})^9", "531441")
	checkSimplify(t, "((nx^5)^5)", "n^5 x^25")
	checkSimplify(t, "((nx^5)^5)/2", "1/2 n^5 x^25")
	checkSimplify(t, "((nx^5)^5)/(n^-2x^2)^-3", "n^-1 x^31")
	checkSimplify(t, "1/(xya)+1/(xyb)", "1/(xya)+1/(xyb)")
	checkSimplify(t, "2*(x+1/3)", "2*x+2/3")
	checkSimplify(t, "-1*(1/3+x)", "-1*x+-1/3")
}

func TestKASIsSimplifiedIsSimplifiedAdditionSubtraction(t *testing.T) {
	checkIsSimplified(t, "a+b+c", true, nil)
	checkIsSimplified(t, "a-b-c", true, nil)
	checkIsSimplified(t, "a+b+c+c", false, nil)
	checkIsSimplified(t, "a-b-c-d-d+d", false, nil)
	checkIsSimplified(t, "x", true, nil)
	checkIsSimplified(t, "x+0", false, nil)
}

func TestKASIsSimplifiedIsSimplifiedMultiplicationDivisionNegation(t *testing.T) {
	checkIsSimplified(t, "1/2", true, nil)
	checkIsSimplified(t, "2/1", false, nil)
	checkIsSimplified(t, "(2x)/(5x)", false, nil)
	checkIsSimplified(t, "-x", true, nil)
	checkIsSimplified(t, "-1*x", true, nil)
	checkIsSimplified(t, "--x", false, nil)
	checkIsSimplified(t, "x/1", false, nil)
	checkIsSimplified(t, "x/y", true, nil)
	checkIsSimplified(t, "xy/z", true, nil)
	checkIsSimplified(t, "-3x", true, nil)
	checkIsSimplified(t, "-x*3", true, nil)
	checkIsSimplified(t, "-x*3*y", true, nil)
	checkIsSimplified(t, "(x+1)/(2(x+1))", false, nil)
}

func TestKASIsSimplifiedIsSimplifiedExponentiation(t *testing.T) {
	checkIsSimplified(t, "x^-1", true, nil)
	checkIsSimplified(t, "1/x", true, nil)
	checkIsSimplified(t, "1/x^-1", false, nil)
}

func TestKASIsSimplifiedIsSimplifiedLogarithms(t *testing.T) {
	checkIsSimplified(t, "ln(x)", true, nil)
	checkIsSimplified(t, "ln(x+y)", true, nil)
	checkIsSimplified(t, "ln(x/y)", true, nil)
	checkIsSimplified(t, "ln(x/y)+ln(y)", false, nil)
}

func TestKASIsSimplifiedIsSimplifiedEquations(t *testing.T) {
	checkIsSimplified(t, "x=10", true, nil)
	checkIsSimplified(t, "x=-10", true, nil)
	checkIsSimplified(t, "x=10y", true, nil)
	checkIsSimplified(t, "x=-10y", true, nil)
	checkIsSimplified(t, "x=10+y", true, nil)
	checkIsSimplified(t, "x=-10+y", true, nil)
	checkIsSimplified(t, "f(2x) = 10", true, &ParseOptions{Functions: []string{"f"}})
	checkIsSimplified(t, "f(x+x) = 10", false, &ParseOptions{Functions: []string{"f"}})
}

func TestKASIsSimplifiedIsSimplifiedEqualities(t *testing.T) {
	checkIsSimplified(t, "y=x", true, nil)
	checkIsSimplified(t, "y=x^2", true, nil)
	checkIsSimplified(t, "y=x*x", false, nil)
	checkIsSimplified(t, "y=x^2+1", true, nil)
	checkIsSimplified(t, "xy=x^2+1", true, nil)
	checkIsSimplified(t, "y+1=x^2+1", false, nil)
	checkIsSimplified(t, "xy=x^2", false, nil)
	checkIsSimplified(t, "x^2y=x^3", false, nil)
	checkIsSimplified(t, "alnx=blnx+clnx", false, nil)
	checkIsSimplified(t, "xy=0", true, nil)
	checkIsSimplified(t, "2xy=0", false, nil)
	checkIsSimplified(t, "xy/z=0", true, nil)
}

func TestKASIsSimplifiedIsSimplifiedInequalities(t *testing.T) {
	checkIsSimplified(t, "y<x", true, nil)
	checkIsSimplified(t, "y<x^2", true, nil)
	checkIsSimplified(t, "y<x*x", false, nil)
	checkIsSimplified(t, "y<x^2+1", true, nil)
	checkIsSimplified(t, "xy<x^2+1", true, nil)
	checkIsSimplified(t, "y+1<x^2+1", false, nil)
	checkIsSimplified(t, "xy<x^2", true, nil)
	checkIsSimplified(t, "x^2y<x^3", false, nil)
	checkIsSimplified(t, "alnx<blnx+clnx", true, nil)
	checkIsSimplified(t, "xy<0", true, nil)
	checkIsSimplified(t, "2xy<0", false, nil)
	checkIsSimplified(t, "xy/z<0", true, nil)
}

func TestKASIsSimplifiedIsSimplifiedRationalExpressions(t *testing.T) {
	checkIsSimplified(t, "3/4 x", true, nil)
	checkIsSimplified(t, "3/(4x)", true, nil)
	checkIsSimplified(t, "3/4 1/x", true, nil)
	checkIsSimplified(t, "(x+1)/(x+2)", true, nil)
	checkIsSimplified(t, "(x+1)/(2x+2)", false, nil)
	checkIsSimplified(t, "(2x+2)/(x+1)", false, nil)
	checkIsSimplified(t, "xy+2y=x+1", true, nil)
	checkIsSimplified(t, "y=(x+1)/(x+2)", true, nil)
	checkIsSimplified(t, "y/(x+1)=1/(x+2)", true, nil)
	checkIsSimplified(t, "y=(x+1)/(2x+2)", false, nil)
	checkIsSimplified(t, "y=1/2", true, nil)
	checkIsSimplified(t, "y=(2x+2)/(x+1)", false, nil)
	checkIsSimplified(t, "y=2", true, nil)
	checkIsSimplified(t, "(15np-25mp)/(15p^2-5p)+(20mp+10p^2)/(15p^2-5p)", false, nil)
	checkIsSimplified(t, "(3n-m+2p)/(3p-1)", true, nil)
	checkIsSimplified(t, "5yx/(2x^2+4yx)-(2x^2-6yx)/(2x^2+4yx)", false, nil)
	checkIsSimplified(t, "(11y-2x)/(2x+4y)", true, nil)
	checkIsSimplified(t, "(25m^2-20pm)/(5pm+5m)-20m^2/(5pm+5m)", false, nil)
	checkIsSimplified(t, "(m-4p)/(p+1)", true, nil)
	checkIsSimplified(t, "  (a + b)/(2c+2d)", true, nil)
	checkIsSimplified(t, "  (3a+3b)/(2c+2d)", true, nil)
	checkIsSimplified(t, "  (2a+2b)/( c+ d)", true, nil)
	checkIsSimplified(t, "  (2a+2b)/(3c+3d)", true, nil)
	checkIsSimplified(t, "  (2a+2b)/(4c+4d)", false, nil)
	checkIsSimplified(t, "  (4a+4b)/(2c+2d)", false, nil)
	checkIsSimplified(t, "y=(a + b)/(2c+2d)", true, nil)
	checkIsSimplified(t, "y=(3a+3b)/(2c+2d)", true, nil)
	checkIsSimplified(t, "y=(2a+2b)/( c+ d)", true, nil)
	checkIsSimplified(t, "y=(2a+2b)/(3c+3d)", true, nil)
	checkIsSimplified(t, "y=(2a+2b)/(4c+4d)", false, nil)
	checkIsSimplified(t, "y=(4a+4b)/(2c+2d)", false, nil)
}

func TestKASIsSimplifiedGetConsts(t *testing.T) {
	checkHasConsts(t, "4", []string{}, nil)
	checkHasConsts(t, "4x", []string{}, nil)
	checkHasConsts(t, "4pi", []string{"pi"}, nil)
	checkHasConsts(t, "4e", []string{"e"}, nil)
	checkHasConsts(t, "4pi+e", []string{"e", "pi"}, nil)
	checkHasConsts(t, "4pi+pi", []string{"pi"}, nil)
	checkHasConsts(t, "4cos(pi)", []string{"pi"}, nil)
	checkHasConsts(t, "4cos(xpi)", []string{"pi"}, nil)
	checkHasConsts(t, "(4x)/(2pi)", []string{"pi"}, nil)
	checkHasConsts(t, "4sec(x)", []string{}, nil)
}
