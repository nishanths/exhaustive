package iotavalue

import "test/analysis/enum/typ"
import "test/analysis/enum/iotavalue/sub"

type t int // want t:"^permittedtype$" t:"^enumerated$" t:"^elements:x0 = 0, x1 = 1$"

const (
	x0 t = iota // want x0:"^enumerated$" x0:"^elementof:t$" x0:"^constantvalue:-i$"
	x1          // want x1:"^enumerated$" x1:"^elementof:t$" x1:"^constantvalue:-i$"
)

type q int // want q:"^permittedtype$"

const (
	y1 q = 1 // want y1:"^constantvalue:--$"
	y2 q = 2 // want y2:"^constantvalue:--$"
)

func f1() {
	const (
		x0 = 0 + 0    // want x0:"^constantvalue:--$"
		x1 = 0 + iota // want x1:"^constantvalue:-i$"
	)

	const (
		z0 = x0        // want z0:"^constantvalue:--$"
		z1 = x0 + iota // want z1:"^constantvalue:-i$"
		z2 = x1        // want z2:"^constantvalue:-i$"
		z3 = 0 + x1    // want z3:"^constantvalue:-i$"
	)

	type w int // want w:"^permittedtype$" w:"^enumerated$" w:"^elements:w1 = 1, w2 = 1$"
	const (
		w0 w = w(z0) + 0    // want w0:"^constantvalue:--$"
		w1 w = w(z0) + iota // want w1:"^enumerated$" w1:"^elementof:w" w1:"^constantvalue:-i$"
		w2 w = 0 + w(z3)    // want w2:"^enumerated$" w2:"^elementof:w"  w2:"^constantvalue:-i$"
	)

	type h int // want h:"^permittedtype$" h:"^enumerated$" h:"^elements:h1 = 1, h2 = 1, h3 = 1$"
	const (
		h0 = h(sub.H0)        // want h0:"^constantvalue:--$"
		h1 = h(sub.H0) + iota // want h1:"^enumerated$" h1:"^elementof:h"  h1:"^constantvalue:-i$"
		h2 = h(sub.H1)        // want h2:"^enumerated$" h2:"^elementof:h"  h2:"^constantvalue:-i$"
		h3 = 0 + h(sub.H1)    // want h3:"^enumerated$" h3:"^elementof:h"  h3:"^constantvalue:-i$"
	)
}

func f2() {
	type s int // want s:"^permittedtype$" s:"^enumerated$" s:"^elements:m0 = 0, m1 = 1$"
	const (
		m0 s = iota // want m0:"^enumerated$" m0:"^elementof:s$" m0:"^constantvalue:-i$"
		m1          // want m1:"^enumerated$" m1:"^elementof:s$" m1:"^constantvalue:-i$"
	)

	type u int // want u:"^permittedtype$" u:"^enumerated$" u:"^elements:l0 = 0, l2 = 6, l6 = 18$"
	const (
		l0 u = iota * 3 // want l0:"^enumerated$" l0:"^elementof:u$" l0:"^constantvalue:-i$"
		_               // want _:"^constantvalue:-i$"
		l2              // want l2:"^enumerated$" l2:"^elementof:u$" l2:"^constantvalue:-i$"
		k0 u = 0        // want k0:"^constantvalue:--$"
		k1 u = 1        // want k1:"^constantvalue:--$"
		k2 u = 2        // want k2:"^constantvalue:--$"
		l6 u = iota * 3 // want l6:"^enumerated$" l6:"^elementof:u$" l6:"^constantvalue:-i$"
	)

	type q int // want q:"^permittedtype$" q:"^enumerated$" q:"^elements:q0 = 1, q1 = 2, q2 = 4, q3 = 6$"
	const (
		q0 q = q(typ.V0) + 1    // want q0:"^enumerated$" q0:"^elementof:q$" q0:"^constantvalue:-i$"
		q1 q = 1 + q(typ.V1)    // want q1:"^enumerated$" q1:"^elementof:q$" q1:"^constantvalue:-i$"
		q2 q = q(typ.V2) + iota // want q2:"^enumerated$" q2:"^elementof:q$" q2:"^constantvalue:-i$"
		q3 q = iota + q(typ.V3) // want q3:"^enumerated$" q3:"^elementof:q$" q3:"^constantvalue:-i$"
	)
}

func f3() {
	// shadows predeclared identifier
	const iota = 9999 // want iota:"^constantvalue:--$"

	type s int // want s:"^permittedtype$"
	const (
		m0 s = iota // want m0:"^constantvalue:--$"
		m1          // want m1:"^constantvalue:--$"
	)
}
