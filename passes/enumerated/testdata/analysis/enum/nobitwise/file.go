package nobitwise

import "test/analysis/enum/nobitwise/sub"

type t int // want t:"^permittedtype$" t:"^enumerated$" t:"^elements:x0 = 0, x1 = 1$"

const (
	x0 t = 0 // want x0:"^enumerated$" x0:"^elementof:t$" x0:"^constantvalue:--$"
	x1 t = 1 // want x1:"^enumerated$" x1:"^elementof:t$" x1:"^constantvalue:--$"
)

type q int // want q:"^permittedtype$"

const (
	y1 q = ^0 // want y1:"^constantvalue:b-$"
	y2 q = ^1 // want y2:"^constantvalue:b-$"
)

func f1() {
	const (
		x0 = 0 + 0  // want x0:"^constantvalue:--$"
		x1 = 0 + ^0 // want x1:"^constantvalue:b-$"
	)

	const (
		z0 = x0      // want z0:"^constantvalue:--$"
		z1 = x0 + ^0 // want z1:"^constantvalue:b-$"
		z2 = x1      // want z2:"^constantvalue:b-$"
		z3 = 0 + x1  // want z3:"^constantvalue:b-$"
	)

	type w int // want w:"^permittedtype$" w:"^enumerated$" w:"^elements:w0 = 0$"
	const (
		w0 w = w(z0) + 0  // want w0:"^enumerated$" w0:"^elementof:w" w0:"^constantvalue:--$"
		w1 w = w(z0) + ^0 // want w1:"^constantvalue:b-$"
		w2 w = 0 + w(z3)  // want w2:"^constantvalue:b-$"
	)

	type h int // want h:"^permittedtype$" h:"^enumerated$" h:"^elements:h0 = 0$"
	const (
		h0 = h(sub.H0)      // want h0:"^enumerated$" h0:"^elementof:h" h0:"^constantvalue:--$"
		h1 = h(sub.H0) + ^0 // want h1:"^constantvalue:b-$"
		h2 = h(sub.H1)      // want h2:"^constantvalue:b-$"
		h3 = 0 + h(sub.H1)  // want h3:"^constantvalue:b-$"
	)
}
