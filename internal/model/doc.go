// Package model implements the concrete strength kernel of abrams-fc.
//
// Two 28-day strength laws are available. The Abrams law
//
//	f_c = A / B^(w/c)
//
// pins the constants A and B to the cement strength class. The Bolomey
// law
//
//	f_c = K (c/w - kappa)
//
// uses the same classes with the slope K and the intercept kappa. The
// age development follows the ACI-style curve
//
//	f(t) = f_28 * t / (a + b * t)
//
// whose constants are chosen so that the maturity factor equals exactly
// one at the 28-day reference age. The package is pure arithmetic: the
// validation of scenario files lives in the input package, argument
// handling lives in the cli package and presentation lives in the
// report package.
package model
