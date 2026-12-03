// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package p

// Big has more than 64 leaf fields so decomposeAddr does not scalarize it,
// ensuring the struct copy into the heap-escaping variadic slice emits
// runtime.wbMove and exercises mergelocals.
type Big struct {
	Key   string
	Data  [64]int64
	Extra *int
}

func MakeBig(k string, v int64, p *int) Big {
	return Big{Key: k, Extra: p, Data: [64]int64{0: v}}
}

var global []Big

//go:noinline
func Sink(bs ...Big) {
	global = bs
}

func F(cond bool, a, b int64, p *int) {
	if cond {
		Sink(MakeBig("a", a, p), MakeBig("b", b, p))
	} else {
		Sink(MakeBig("c", a, p), MakeBig("d", b, p))
	}
}
