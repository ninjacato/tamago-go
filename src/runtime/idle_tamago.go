// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build tamago

package runtime

import (
	"runtime/goos"
)

// beforeIdle gets called by the scheduler if no goroutine is awake.
//
//go:yeswritebarrierrec
func beforeIdle(now, pollUntil int64) (gp *g, otherReady bool) {
	if gp = sigReady(); gp != nil {
		return gp, false
	}

	if goos.Idle != nil {
		goos.Idle(pollUntil)
	}

	if now > 0 {
		sched.idleTime.Add(nanotime() - now)
	}

	// always return otherReady to ensure that no M is ever dropped
	return nil, true
}

// wakeIdle tells the application that a CPU waiting in goos.Idle may have
// something to do. Without it such a CPU only notices when goos.Idle returns
// on its own.
//
// urgent is set when the CPU has to act: the world is being stopped, a
// function must run on every P, or the collector wants a worker there. It is
// clear when a goroutine became runnable or a timer changed, which the CPU
// that caused it will otherwise handle itself.
//
// It can run on any stack, with or without a P, and with scheduler locks
// held, so goos.WakeIdle must not allocate, block or grow the stack.
func wakeIdle(urgent bool) {
	if goos.WakeIdle != nil {
		goos.WakeIdle(urgent)
	}
}

func checkTimeouts() {}
