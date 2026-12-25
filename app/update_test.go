package app

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestWaitForParentExit(t *testing.T) {
	calls := 0
	waitForParentExit([]string{"postacontrol", "--after-update=42"}, func() int {
		calls++
		if calls < 3 {
			return 42
		}
		return 1
	}, time.Minute)
	assert.Equal(t, 3, calls)

	// Si la vieja no termina, no espera para siempre.
	start := time.Now()
	waitForParentExit([]string{"--after-update=42"}, func() int { return 42 }, 100*time.Millisecond)
	assert.Less(t, time.Since(start), 5*time.Second)

	for _, args := range [][]string{nil, {"--hidden"}, {"--after-update=x"}} {
		waitForParentExit(args, func() int { t.Error("no debía esperar"); return 0 }, time.Minute)
	}
}

func TestQuitWithSinRedactores(t *testing.T) {
	h := newComposeHarness(time.Second)
	h.r.QuitWith(func() bool { return false }, func() { t.Error("no se bloqueó") })
	assert.Zero(t, h.quitCount(), "before puede frenar la salida")
	h.r.QuitWith(func() bool { return true }, func() { t.Error("no se bloqueó") })
	assert.Equal(t, 1, h.quitCount())
}

func TestQuitWithBorradorSinGuardar(t *testing.T) {
	h := newComposeHarness(time.Second)
	id, err := h.r.Open("{}", "")
	assert.NoError(t, err)
	blocked := make(chan struct{})
	h.r.QuitWith(func() bool { t.Error("no debía salir"); return true }, func() { close(blocked) })
	h.r.Flushed(id, false, "sin red")
	select {
	case <-blocked:
	case <-time.After(2 * time.Second):
		t.Fatal("no avisó que la salida se frenó")
	}
	assert.Zero(t, h.quitCount())

	// El reintento, ya guardado, ejecuta before antes de salir.
	ran := make(chan int, 1)
	h.r.QuitWith(func() bool { ran <- h.quitCount(); return true }, nil)
	h.r.Flushed(id, true, "")
	select {
	case n := <-ran:
		assert.Zero(t, n)
	case <-time.After(2 * time.Second):
		t.Fatal("no salió")
	}
	assert.Eventually(t, func() bool { return h.quitCount() == 1 }, 2*time.Second, 5*time.Millisecond)
}
